// Package web embarque l'IHM Vue 3 buildée (web/dist) dans le binaire
// final via go:embed (ADR-0013). Le dist/index.html commité est un
// placeholder : `bash scripts/build.sh` le remplace par le vrai build.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// IHM retourne le système de fichiers de l'IHM, racine = web/dist.
func IHM() fs.FS {
	sous, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err)
	}
	return sous
}
