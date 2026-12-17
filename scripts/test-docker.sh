#!/usr/bin/env bash
# Tests Docker de bout en bout de l'image Gognito (à lancer chez Nicolas
# ou en CI — voir ci/docker.yml). Scénarios :
#   1. taille de l'image mesurée et comparée au budget ;
#   2. démarrage seedé (cognito-seed.exemple.yaml) : /healthz + login
#      d'un utilisateur seedé (USER_PASSWORD_AUTH + SecretHash) ;
#   3. inscription + confirmation (code via /_dev/codes, activé pour le
#      test) d'un utilisateur NON seedé, sur volume nommé ;
#   4. arrêt propre SIGTERM (docker stop) : code de sortie 0, délai < 10 s ;
#   5. redémarrage sur le même volume : l'utilisateur inscrit peut toujours
#      se connecter (persistance SQLite, seed idempotent) ;
#   6. mode éphémère COGNITO_LOCAL_DB=:memory: : après redémarrage,
#      l'utilisateur inscrit a disparu, l'utilisateur seedé est revenu.
#
# Variables :
#   GOGNITO_IMAGE            image à tester (défaut : gognito:<VERSION>)
#   GOGNITO_SKIP_BUILD=1     ne pas reconstruire l'image (CI : déjà buildée)
#   GOGNITO_IMAGE_BUDGET_MB  budget taille en Mio (défaut : 40 — le binaire
#                            Go strippé pèse ~13 Mo, l'image scratch n'est
#                            que ce binaire ; 40 Mio laisse ~3x de marge)
#   GOGNITO_TEST_PORT        port hôte des conteneurs de test (défaut : 19229)
#   GOGNITO_KEEP=1           conserver conteneurs/volume après le test (debug)
#
# Prérequis : docker + python3 (stdlib uniquement).
# Codes de sortie : 0 tous les tests passent · 1 au moins un échec ·
# 2 prérequis manquant (python3) · 3 docker absent/injoignable, tests
# NON EXÉCUTÉS (jamais de faux succès).
set -uo pipefail
cd "$(dirname "$0")/.."

VERSION="$(cat VERSION)"
IMAGE="${GOGNITO_IMAGE:-gognito:$VERSION}"
BUDGET_MB="${GOGNITO_IMAGE_BUDGET_MB:-40}"
PORT="${GOGNITO_TEST_PORT:-19229}"
BASE="http://127.0.0.1:$PORT"
SEED="$PWD/cognito-seed.exemple.yaml"
SUFFIX="$$"
VOLUME="gognito-test-$SUFFIX"
CONTENEURS=()
ECHECS=0

ok()   { echo "[OK]    $*"; }
ko()   { echo "[ÉCHEC] $*"; ECHECS=$((ECHECS + 1)); }
info() { echo "        $*"; }

# --- Prérequis -----------------------------------------------------------
if ! command -v docker >/dev/null 2>&1; then
  echo "NON EXÉCUTÉ : docker est absent de cette machine, aucun test Docker n'a tourné." >&2
  echo "Lance ce script sur une machine avec Docker ou en CI (ci/docker.yml)." >&2
  exit 3
fi
if ! docker info >/dev/null 2>&1; then
  echo "NON EXÉCUTÉ : docker est installé mais le démon est injoignable." >&2
  echo "Démarre Docker Desktop / le service docker, puis relance ce script." >&2
  exit 3
fi
if ! command -v python3 >/dev/null 2>&1; then
  echo "ERREUR : python3 est requis (appels API du test, stdlib uniquement)." >&2
  exit 2
fi

nettoyer() {
  if [ "${GOGNITO_KEEP:-0}" = "1" ]; then
    info "GOGNITO_KEEP=1 : conteneurs/volume conservés (${CONTENEURS[*]:-} $VOLUME)"
    return
  fi
  for c in "${CONTENEURS[@]:-}"; do
    [ -n "$c" ] && docker rm -f "$c" >/dev/null 2>&1 || true
  done
  docker volume rm "$VOLUME" >/dev/null 2>&1 || true
}
trap nettoyer EXIT

# --- Identifiants de test lus dans le seed d'exemple ---------------------
# (secret client + mot de passe de marie@exemple.fr : valeurs de test
# manifestes du seed, jamais de vrais identifiants ; on les lit dans le
# fichier plutôt que de les dupliquer ici.)
CLIENT_ID="${GOGNITO_TEST_CLIENT_ID:-gognito-arduino-block-web}"
UTILISATEUR_SEEDE="${GOGNITO_TEST_USER:-marie@exemple.fr}"
read -r CLIENT_SECRET MDP_SEEDE <<EOF
$(python3 - "$SEED" "$UTILISATEUR_SEEDE" <<'PY'
import re, sys
texte = open(sys.argv[1], encoding="utf-8").read()
secret = re.search(r"^\s*secret:\s*(\S+)\s*$", texte, re.M).group(1)
bloc = texte.split(sys.argv[2], 1)[1]
mdp = re.search(r"^\s*password:\s*(\S+)\s*$", bloc, re.M).group(1)
print(secret, mdp)
PY
)
EOF
if [ -z "${CLIENT_SECRET:-}" ] || [ -z "${MDP_SEEDE:-}" ]; then
  echo "ERREUR : impossible de lire le secret client / mot de passe seedé dans $SEED" >&2
  exit 2
fi
UTILISATEUR_TEST="test-persistance@exemple.fr"
MDP_TEST='Persist!2026'

# --- Petit client API (AWS JSON 1.1) en python3 stdlib -------------------
# Sous-commandes : login <email> <mdp> · login-doit-echouer <email> <mdp>
#                  inscription <email> <mdp> (SignUp + code /_dev/codes + ConfirmSignUp)
api() {
  BASE="$BASE" CLIENT_ID="$CLIENT_ID" CLIENT_SECRET="$CLIENT_SECRET" \
    python3 - "$@" <<'PY'
import base64, hashlib, hmac, json, os, sys, urllib.error, urllib.request

BASE, CLIENT_ID, SECRET = os.environ["BASE"], os.environ["CLIENT_ID"], os.environ["CLIENT_SECRET"]

def secret_hash(username):
    mac = hmac.new(SECRET.encode(), (username + CLIENT_ID).encode(), hashlib.sha256)
    return base64.b64encode(mac.digest()).decode()

def appel(operation, corps):
    req = urllib.request.Request(
        BASE + "/", data=json.dumps(corps).encode(), method="POST",
        headers={"Content-Type": "application/x-amz-json-1.1",
                 "X-Amz-Target": "AWSCognitoIdentityProviderService." + operation})
    try:
        with urllib.request.urlopen(req, timeout=10) as r:
            return r.status, json.load(r)
    except urllib.error.HTTPError as e:
        return e.code, json.load(e)

def login(email, mdp):
    return appel("InitiateAuth", {
        "ClientId": CLIENT_ID, "AuthFlow": "USER_PASSWORD_AUTH",
        "AuthParameters": {"USERNAME": email, "PASSWORD": mdp,
                           "SECRET_HASH": secret_hash(email)}})

cmd, email, mdp = sys.argv[1], sys.argv[2], sys.argv[3]
if cmd == "login":
    statut, rep = login(email, mdp)
    jetons = rep.get("AuthenticationResult") or {}
    if statut == 200 and jetons.get("IdToken"):
        print("login OK (IdToken reçu, non affiché)")
    else:
        print(f"login refusé : HTTP {statut} {rep.get('__type', '')} {rep.get('message', '')}")
        sys.exit(1)
elif cmd == "login-doit-echouer":
    statut, rep = login(email, mdp)
    if (rep.get("AuthenticationResult") or {}).get("IdToken"):
        print("login accepté alors qu'il devait échouer")
        sys.exit(1)
    print(f"login refusé comme attendu : HTTP {statut} {rep.get('__type', '')}")
elif cmd == "inscription":
    statut, rep = appel("SignUp", {
        "ClientId": CLIENT_ID, "Username": email, "Password": mdp,
        "SecretHash": secret_hash(email),
        "UserAttributes": [{"Name": "email", "Value": email}]})
    if statut != 200:
        print(f"SignUp refusé : HTTP {statut} {rep.get('__type', '')} {rep.get('message', '')}")
        sys.exit(1)
    with urllib.request.urlopen(f"{BASE}/_dev/codes?username={email}", timeout=10) as r:
        codes = json.load(r)["codes"]
    if not codes:
        print("aucun code dans /_dev/codes (COGNITO_LOCAL_DEV_CODES=on ?)")
        sys.exit(1)
    statut, rep = appel("ConfirmSignUp", {
        "ClientId": CLIENT_ID, "Username": email,
        "ConfirmationCode": codes[-1]["code"], "SecretHash": secret_hash(email)})
    if statut != 200:
        print(f"ConfirmSignUp refusé : HTTP {statut} {rep.get('__type', '')} {rep.get('message', '')}")
        sys.exit(1)
    print("inscription + confirmation OK (code via /_dev/codes)")
else:
    print(f"sous-commande inconnue : {cmd}")
    sys.exit(2)
PY
}

# --- Helpers conteneur ---------------------------------------------------
attendre_healthz() { # nom-conteneur
  for _ in $(seq 1 60); do
    if python3 -c "
import sys, urllib.request
try:
    with urllib.request.urlopen('$BASE/healthz', timeout=2) as r:
        sys.exit(0 if r.status == 200 else 1)
except Exception:
    sys.exit(1)
" 2>/dev/null; then
      return 0
    fi
    if [ "$(docker inspect -f '{{.State.Running}}' "$1" 2>/dev/null)" != "true" ]; then
      echo "--- logs du conteneur $1 (arrêté prématurément) ---" >&2
      docker logs "$1" >&2 || true
      return 1
    fi
    sleep 0.5
  done
  echo "--- logs du conteneur $1 (healthz jamais vert) ---" >&2
  docker logs "$1" >&2 || true
  return 1
}

demarrer() { # nom db [volume]
  local nom="$1" db="$2" volume="${3:-}"
  CONTENEURS+=("$nom")
  local args=(run -d --name "$nom"
    -p "127.0.0.1:$PORT:9229"
    -e "COGNITO_LOCAL_DB=$db"
    -e "COGNITO_LOCAL_SEED=/seed/cognito-seed.yaml"
    -e "COGNITO_LOCAL_DEV_CODES=on"
    -v "$SEED:/seed/cognito-seed.yaml:ro")
  [ -n "$volume" ] && args+=(-v "$volume:/data")
  docker "${args[@]}" "$IMAGE" >/dev/null
}

arreter_proprement() { # nom — SIGTERM via docker stop, vérifie code + délai
  local nom="$1" debut fin code delai
  debut=$(date +%s)
  docker stop -t 10 "$nom" >/dev/null
  fin=$(date +%s)
  code=$(docker inspect -f '{{.State.ExitCode}}' "$nom")
  delai=$((fin - debut))
  if [ "$code" = "0" ] && [ "$delai" -lt 10 ]; then
    ok "arrêt SIGTERM propre ($nom) : code de sortie 0 en ${delai}s"
  else
    ko "arrêt SIGTERM ($nom) : code de sortie $code après ${delai}s (attendu 0 en < 10 s ; 137 = SIGKILL)"
  fi
}

# --- 1. Build + budget taille --------------------------------------------
echo "== Tests Docker Gognito $VERSION (image $IMAGE, port $PORT) =="
if [ "${GOGNITO_SKIP_BUILD:-0}" = "1" ]; then
  info "GOGNITO_SKIP_BUILD=1 : image supposée déjà construite"
else
  # Nom sans tag pour docker.sh (qui tague :<VERSION> et :latest) ;
  # ne retirer le tag que s'il est sur le dernier composant du nom.
  IMAGE_SANS_TAG="$IMAGE"
  case "${IMAGE##*/}" in *:*) IMAGE_SANS_TAG="${IMAGE%:*}" ;; esac
  if ! GOGNITO_IMAGE="$IMAGE_SANS_TAG" bash scripts/docker.sh; then
    ko "build de l'image (scripts/docker.sh)"
    echo "Résultat : ÉCHEC (build) — tests suivants non exécutés."
    exit 1
  fi
fi

TAILLE=$(docker image inspect -f '{{.Size}}' "$IMAGE" 2>/dev/null || echo "")
if [ -z "$TAILLE" ]; then
  ko "image $IMAGE introuvable (build sauté sans image préexistante ?)"
  echo "Résultat : ÉCHEC (image absente) — tests suivants non exécutés."
  exit 1
fi
BUDGET_OCTETS=$((BUDGET_MB * 1024 * 1024))
TAILLE_MIO=$(python3 -c "print(f'{$TAILLE / 1048576:.1f}')")
if [ "$TAILLE" -le "$BUDGET_OCTETS" ]; then
  ok "taille image : $TAILLE_MIO Mio ≤ budget $BUDGET_MB Mio (GOGNITO_IMAGE_BUDGET_MB)"
else
  ko "taille image : $TAILLE_MIO Mio > budget $BUDGET_MB Mio (GOGNITO_IMAGE_BUDGET_MB)"
fi

# --- 2. Démarrage seedé + login + inscription, sur volume ----------------
docker volume create "$VOLUME" >/dev/null
demarrer "gognito-test-persist-$SUFFIX" "/data/gognito.db" "$VOLUME"
if attendre_healthz "gognito-test-persist-$SUFFIX"; then
  ok "démarrage seedé : GET /healthz vert"
else
  ko "démarrage seedé : /healthz jamais vert"
  echo "Résultat : ÉCHEC (démarrage) — tests suivants non exécutés."
  exit 1
fi
if sortie=$(api login "$UTILISATEUR_SEEDE" "$MDP_SEEDE"); then
  ok "login utilisateur seedé ($UTILISATEUR_SEEDE) : $sortie"
else
  ko "login utilisateur seedé ($UTILISATEUR_SEEDE) : $sortie"
fi
if sortie=$(api inscription "$UTILISATEUR_TEST" "$MDP_TEST"); then
  ok "inscription utilisateur non seedé : $sortie"
else
  ko "inscription utilisateur non seedé : $sortie"
fi

# --- 3. SIGTERM, redémarrage même volume : persistance -------------------
arreter_proprement "gognito-test-persist-$SUFFIX"
docker rm "gognito-test-persist-$SUFFIX" >/dev/null
demarrer "gognito-test-persist2-$SUFFIX" "/data/gognito.db" "$VOLUME"
if attendre_healthz "gognito-test-persist2-$SUFFIX"; then
  ok "redémarrage sur le même volume : /healthz vert"
  if sortie=$(api login "$UTILISATEUR_TEST" "$MDP_TEST"); then
    ok "persistance volume : $UTILISATEUR_TEST se connecte après redémarrage"
  else
    ko "persistance volume : $UTILISATEUR_TEST ne se connecte plus ($sortie)"
  fi
else
  ko "redémarrage sur le même volume : /healthz jamais vert"
fi
arreter_proprement "gognito-test-persist2-$SUFFIX"
docker rm "gognito-test-persist2-$SUFFIX" >/dev/null

# --- 4. Mode éphémère :memory: -------------------------------------------
demarrer "gognito-test-mem-$SUFFIX" ":memory:"
if attendre_healthz "gognito-test-mem-$SUFFIX"; then
  ok "mode éphémère :memory: : /healthz vert"
  if sortie=$(api inscription "$UTILISATEUR_TEST" "$MDP_TEST"); then
    ok "mode éphémère : inscription possible ($sortie)"
  else
    ko "mode éphémère : inscription impossible ($sortie)"
  fi
else
  ko "mode éphémère :memory: : /healthz jamais vert"
fi
arreter_proprement "gognito-test-mem-$SUFFIX"
docker rm "gognito-test-mem-$SUFFIX" >/dev/null

demarrer "gognito-test-mem2-$SUFFIX" ":memory:"
if attendre_healthz "gognito-test-mem2-$SUFFIX"; then
  if sortie=$(api login-doit-echouer "$UTILISATEUR_TEST" "$MDP_TEST"); then
    ok "mode éphémère : données perdues au redémarrage ($sortie)"
  else
    ko "mode éphémère : $UTILISATEUR_TEST survit au redémarrage ($sortie)"
  fi
  if sortie=$(api login "$UTILISATEUR_SEEDE" "$MDP_SEEDE"); then
    ok "mode éphémère : le seed est réappliqué ($UTILISATEUR_SEEDE se connecte)"
  else
    ko "mode éphémère : seed non réappliqué ($sortie)"
  fi
else
  ko "mode éphémère (2e démarrage) : /healthz jamais vert"
fi
arreter_proprement "gognito-test-mem2-$SUFFIX"
docker rm "gognito-test-mem2-$SUFFIX" >/dev/null

# --- Bilan -----------------------------------------------------------------
if [ "$ECHECS" -eq 0 ]; then
  echo "Résultat : OK — tous les tests Docker passent (image $TAILLE_MIO Mio / budget $BUDGET_MB Mio)."
  exit 0
fi
echo "Résultat : ÉCHEC — $ECHECS test(s) en échec (voir ci-dessus)."
exit 1
