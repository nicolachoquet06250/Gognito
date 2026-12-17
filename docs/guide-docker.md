# Guide Docker — image, multi-arch, tests, budget taille

Image unique, binaire Go statique sur base `scratch`, utilisateur
non-root (`65534`), port 9229, healthcheck intégré
(`GET /healthz` via `/gognito -healthcheck`). Le répertoire `/data`
appartient à l'utilisateur non-root dans l'image : un volume nommé
monté dessus hérite de cette propriété et SQLite peut y créer la base.

> **État de validation** : Docker est absent de la VM de développement
> où ces scripts ont été écrits. Rien de ce guide n'y a été exécuté
> contre un vrai démon Docker ; la logique API des tests (login seedé,
> inscription, confirmation, SIGTERM) a été validée contre le binaire
> local, et les scripts sortent proprement en code 3 « non exécuté »
> sans Docker. La première validation Docker réelle se fait chez
> Nicolas ou en CI (`ci/docker.yml`, à copier dans
> `.github/workflows/`).

## Construire

```bash
bash scripts/docker.sh                  # build local, tags gognito:<VERSION> et :latest
bash scripts/docker.sh --multiarch      # buildx linux/amd64 + linux/arm64 (cache, rien de publié)
GOGNITO_IMAGE=ghcr.io/nicolachoquet06250/gognito \
  bash scripts/docker.sh --multiarch --push   # publication EXPLICITE uniquement
```

- `--push` exige un registre explicite dans `GOGNITO_IMAGE` (pas de
  poussée accidentelle vers Docker Hub) et implique `--multiarch`.
- `GOGNITO_PLATFORMS` surcharge les plateformes (défaut
  `linux/amd64,linux/arm64`).
- Multi-arch en local : buildx + émulation QEMU doivent être installés
  (Docker Desktop les inclut ; sous Linux, `docker-buildx-plugin` +
  `qemu-user-static`/binfmt). Sans `--push` ni `--load`, le résultat
  multi-arch reste dans le cache buildx : cela prouve la compilation
  des deux archis, sans rien publier ni charger.
- Sans Docker, le script explique la situation et sort en code 3 ;
  le binaire local (`bash scripts/build.sh`) reste le chemin de repli.

## Lancer

```bash
docker compose -f compose.exemple.yml up --build
# API : http://localhost:9229 — IHM : http://localhost:9229/ui/
# Mailpit : http://localhost:8025
```

Ou directement, éphémère :

```bash
docker run --rm -p 9229:9229 \
  -e COGNITO_LOCAL_DB=:memory: \
  -e COGNITO_LOCAL_SEED=/seed/cognito-seed.yaml \
  -v "$PWD/cognito-seed.exemple.yaml:/seed/cognito-seed.yaml:ro" \
  gognito:latest
```

Modes de données (SPEC-09 EX-09-3) : `COGNITO_LOCAL_DB=:memory:`
éphémère (tests/CI, repart du seed à chaque démarrage) ou fichier
SQLite sur volume (défaut de l'image : `/data/gognito.db`, persistant).

## Tester l'image

```bash
bash scripts/test-docker.sh
```

Scénarios, dans l'ordre : budget taille, démarrage seedé (`/healthz` +
login d'un utilisateur seedé avec `SecretHash`), inscription +
confirmation d'un utilisateur non seedé (code via `/_dev/codes`, activé
pour le test), arrêt SIGTERM (code de sortie 0 en moins de 10 s),
redémarrage sur le même volume (l'utilisateur inscrit survit, seed
idempotent), mode `:memory:` (l'utilisateur inscrit disparaît au
redémarrage, le seed est réappliqué). Chaque étape affiche `[OK]` ou
`[ÉCHEC]` ; bilan final et code de sortie 0/1.

Variables : `GOGNITO_IMAGE` (défaut `gognito:<VERSION>`),
`GOGNITO_SKIP_BUILD=1` (image déjà construite, cas CI),
`GOGNITO_TEST_PORT` (défaut 19229), `GOGNITO_KEEP=1` (conserver
conteneurs/volume pour debug). Prérequis : docker + python3 (stdlib).

Sans Docker (ou démon injoignable) : message « NON EXÉCUTÉ » et code de
sortie **3**, distinct d'un échec de test (1) — jamais de faux succès.

## Budget taille

`GOGNITO_IMAGE_BUDGET_MB`, défaut **40 Mio**, échec du test si dépassé.

Justification : l'image `scratch` ne contient que le binaire Go
statique strippé (`-s -w -trimpath`, front Vue 3 embarqué), mesuré à
**~13 Mo** en build local (12,6 Mio, version 0.5.0). 40 Mio laisse
environ 3× de marge pour la croissance du front et des fonctionnalités
avant de devoir justifier une hausse du budget — le but est de détecter
une dérive (dépendance lourde, assets embarqués par erreur), pas de
serrer au plus juste. La taille mesurée est celle de
`docker image inspect` (taille non compressée de l'image locale).

## CI

`ci/docker.yml` (à copier manuellement dans `.github/workflows/`, le
connecteur de Muse n'a pas la permission `workflows`) : build
multi-arch sans publication + `scripts/test-docker.sh` avec le budget
ci-dessus sur push/PR ; publication GHCR uniquement en déclenchement
manuel avec `publier=true`. `ci/provisioning-e2e.yml` couvre le
provisioning contre le binaire seedé, sans Docker.

## Limites connues

- **Non exécuté sur la VM de dev** (Docker absent) : build, multi-arch,
  persistance volume et budget restent à valider en CI ou chez Nicolas.
  Points de vigilance à la première exécution : propriété de `/data`
  sur volume nommé, émulation arm64 (QEMU) en CI, taille réelle de
  l'image.
- Image `scratch` : aucun shell dans le conteneur (debug via
  `docker logs` et l'IHM, pas d'`exec`).
- Publication : aucune image officielle publiée à ce jour ; le push
  reste une décision explicite de Nicolas (`--push` ou job manuel CI).
