#!/usr/bin/env bash
# Image Docker multi-étapes (front Vue 3 -> Go -> scratch).
#
# Usage :
#   bash scripts/docker.sh                  # build local (archi de la machine)
#   bash scripts/docker.sh --multiarch      # buildx linux/amd64 + linux/arm64
#                                           # (résultat en cache buildx, pas chargé)
#   bash scripts/docker.sh --multiarch --push
#                                           # idem + publication (EXPLICITE :
#                                           # rien n'est poussé sans --push)
#
# Variables :
#   GOGNITO_IMAGE      nom d'image (défaut : gognito ;
#                      pour --push, inclure le registre,
#                      ex. GOGNITO_IMAGE=ghcr.io/nicolachoquet06250/gognito)
#   GOGNITO_PLATFORMS  plateformes buildx (défaut : linux/amd64,linux/arm64)
#
# Codes de sortie : 0 ok · 1 échec de build · 2 usage · 3 docker absent/injoignable.
set -euo pipefail
cd "$(dirname "$0")/.."

MULTIARCH=0
PUSH=0
for arg in "$@"; do
  case "$arg" in
    --multiarch) MULTIARCH=1 ;;
    --push) PUSH=1 ;;
    -h|--help)
      sed -n '2,20p' "$0" | sed 's/^# \{0,1\}//'
      exit 0
      ;;
    *)
      echo "Option inconnue : $arg (voir --help)" >&2
      exit 2
      ;;
  esac
done
# --push n'a de sens qu'en multi-arch via buildx (manifeste multi-archi).
[ "$PUSH" -eq 1 ] && MULTIARCH=1

if ! command -v docker >/dev/null 2>&1; then
  echo "ERREUR : docker est absent de cette machine — image NON construite." >&2
  echo "Installe Docker (ou lance ce script en CI) ; en attendant, le binaire" >&2
  echo "local reste utilisable : bash scripts/build.sh && ./bin/gognito" >&2
  exit 3
fi
if ! docker info >/dev/null 2>&1; then
  echo "ERREUR : docker est installé mais le démon est injoignable — image NON construite." >&2
  echo "Démarre Docker Desktop / le service docker, puis relance ce script." >&2
  exit 3
fi

VERSION="$(cat VERSION)"
IMAGE="${GOGNITO_IMAGE:-gognito}"
PLATFORMS="${GOGNITO_PLATFORMS:-linux/amd64,linux/arm64}"

if [ "$MULTIARCH" -eq 0 ]; then
  echo "== Build local : $IMAGE:$VERSION (+ :latest) =="
  docker build -t "$IMAGE:$VERSION" -t "$IMAGE:latest" .
  echo "OK : docker run --rm -p 9229:9229 $IMAGE:$VERSION"
  echo "Tests de l'image : bash scripts/test-docker.sh"
  exit 0
fi

if ! docker buildx version >/dev/null 2>&1; then
  echo "ERREUR : docker buildx est absent — build multi-arch impossible." >&2
  echo "Installe le plugin buildx (inclus dans Docker Desktop / docker-buildx-plugin)." >&2
  exit 3
fi

if [ "$PUSH" -eq 1 ]; then
  # Un nom sans registre pousserait vers Docker Hub par défaut : on exige
  # un registre explicite pour éviter toute publication accidentelle.
  case "${IMAGE%%/*}" in
    *.*|*:*|localhost) ;;
    *)
      echo "ERREUR : --push exige un registre explicite dans GOGNITO_IMAGE" >&2
      echo "(ex. GOGNITO_IMAGE=ghcr.io/nicolachoquet06250/gognito) — rien n'a été poussé." >&2
      exit 2
      ;;
  esac
  echo "== Build multi-arch ($PLATFORMS) + PUSH : $IMAGE:$VERSION (+ :latest) =="
  docker buildx build --platform "$PLATFORMS" \
    -t "$IMAGE:$VERSION" -t "$IMAGE:latest" --push .
  echo "OK : image publiée $IMAGE:$VERSION ($PLATFORMS)"
else
  echo "== Build multi-arch ($PLATFORMS), sans push : $IMAGE:$VERSION =="
  # Sans --push ni --load, le résultat multi-archi reste dans le cache
  # buildx : cela prouve que les deux archis compilent, sans publier.
  docker buildx build --platform "$PLATFORMS" -t "$IMAGE:$VERSION" .
  echo "OK : build $PLATFORMS réussi (cache buildx uniquement, rien de publié)."
  echo "Pour publier : GOGNITO_IMAGE=<registre>/gognito bash scripts/docker.sh --multiarch --push"
fi
