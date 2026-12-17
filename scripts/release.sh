#!/usr/bin/env bash
# Release Gognito : binaires multi-plateformes reproductibles + archives
# + checksums SHA256 + SBOM simple, dans dist/.
#
# Usage :
#   bash scripts/release.sh              # front Vue 3 + 5 plateformes
#   bash scripts/release.sh --skip-web   # réutilise web/dist déjà buildé
#
# Plateformes : linux/amd64, linux/arm64, darwin/amd64, darwin/arm64,
# windows/amd64. CGO désactivé, -trimpath, version injectée depuis
# VERSION. Reproductibilité : SOURCE_DATE_EPOCH respecté (défaut :
# horodatage fixe), tar trié sans propriétaire, gzip sans nom/date,
# zip à date fixe. dist/ est gitignoré : rien n'est commité, la
# publication (tag + release GitHub) reste manuelle (voir
# docs/release-1.0.0.md et ci/release.yml à copier).
set -euo pipefail
cd "$(dirname "$0")/.."

SKIP_WEB=0
for arg in "$@"; do
  case "$arg" in
    --skip-web) SKIP_WEB=1 ;;
    -h|--help) sed -n '2,16p' "$0" | sed 's/^# \{0,1\}//'; exit 0 ;;
    *) echo "Option inconnue : $arg (voir --help)" >&2; exit 2 ;;
  esac
done

VERSION="$(cat VERSION)"
EPOCH="${SOURCE_DATE_EPOCH:-1735689600}" # 2025-01-01, fixe par défaut
export SOURCE_DATE_EPOCH="$EPOCH" CGO_ENABLED=0 GOFLAGS=-mod=mod
LDFLAGS="-s -w -buildid= -X github.com/nicolachoquet06250/Gognito/internal/protocole.Version=$VERSION"

if [ "$SKIP_WEB" -eq 0 ]; then
  echo "== Front Vue 3 (embarqué dans tous les binaires) =="
  (cd web && npm ci --no-audit --no-fund && npm run build)
fi
if [ ! -f web/dist/hosted.html ]; then
  echo "ERREUR : web/dist/hosted.html absent — lance sans --skip-web." >&2
  exit 1
fi

rm -rf dist
mkdir -p dist
PLATEFORMES="linux/amd64 linux/arm64 darwin/amd64 darwin/arm64 windows/amd64"
for plateforme in $PLATEFORMES; do
  os="${plateforme%/*}"; arch="${plateforme#*/}"
  nom="gognito_${VERSION}_${os}_${arch}"
  exe="gognito"; [ "$os" = "windows" ] && exe="gognito.exe"
  echo "== $plateforme =="
  mkdir -p "dist/$nom"
  GOOS="$os" GOARCH="$arch" go build -trimpath -ldflags "$LDFLAGS" \
    -o "dist/$nom/$exe" ./cmd/gognito
  cp README.md LICENSE CHANGELOG.md cognito-seed.exemple.yaml "dist/$nom/"
  touch -d "@$EPOCH" "dist/$nom"/* "dist/$nom"
  if [ "$os" = "windows" ]; then
    python3 - "$nom" "$EPOCH" <<'PY'
import sys, zipfile, pathlib, time
nom, epoch = sys.argv[1], int(sys.argv[2])
date = time.gmtime(epoch)[:6]
with zipfile.ZipFile(f"dist/{nom}.zip", "w", zipfile.ZIP_DEFLATED) as z:
    for p in sorted(pathlib.Path("dist", nom).iterdir()):
        info = zipfile.ZipInfo(f"{nom}/{p.name}", date_time=date)
        info.compress_type = zipfile.ZIP_DEFLATED
        info.external_attr = 0o755 << 16 if p.suffix == ".exe" else 0o644 << 16
        z.writestr(info, p.read_bytes())
PY
  else
    tar --sort=name --owner=0 --group=0 --numeric-owner \
      --mtime="@$EPOCH" -cf - -C dist "$nom" | gzip -n > "dist/$nom.tar.gz"
  fi
  rm -rf "dist/$nom"
done

echo "== SBOM (modules Go) =="
python3 - "$VERSION" <<'PY'
import subprocess, json, sys
modules = []
for ligne in subprocess.check_output(["go", "list", "-m", "all"], text=True).splitlines():
    parties = ligne.split()
    modules.append({"name": parties[0],
                    "version": parties[1] if len(parties) > 1 else ""})
sbom = {"bomFormat": "CycloneDX", "specVersion": "1.5",
        "metadata": {"component": {"type": "application", "name": "gognito",
                                   "version": sys.argv[1]}},
        "components": [{"type": "library", "name": m["name"],
                        "version": m["version"],
                        "purl": f"pkg:golang/{m['name']}@{m['version']}"}
                       for m in modules]}
open("dist/sbom.json", "w").write(json.dumps(sbom, indent=2) + "\n")
print(f"sbom.json : {len(modules)} modules")
PY

echo "== Checksums SHA256 =="
(cd dist && sha256sum gognito_* sbom.json > checksums.txt && cat checksums.txt)
echo "== Tailles =="
du -h dist/* | sort -k2
echo "OK : artefacts de release $VERSION dans dist/ (gitignoré, rien de publié)."
