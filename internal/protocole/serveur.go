// Package protocole expose la surface HTTP de Gognito : protocole
// Cognito (AWS JSON 1.1) sur POST /, healthcheck et IHM embarquée.
package protocole

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"net/http"
	"strings"
)

// Version est injectée au build depuis le fichier VERSION.
var Version = "dev"

// NouveauServeur construit le handler HTTP racine. ihm est le système
// de fichiers de l'IHM Vue 3 embarquée (web/dist), servie sur /ui/.
func NouveauServeur(ihm fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("POST /{$}", operationInconnue)
	mux.Handle("/ui/", http.StripPrefix("/ui/", serveurIHM(ihm)))
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/ui/", http.StatusFound)
	})
	return mux
}

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","version":%q}`+"\n", Version)
}

// operationInconnue répond, au format d'erreur AWS JSON, pour toute
// opération Cognito pas encore implémentée (SPEC-01 EX-01-4).
func operationInconnue(w http.ResponseWriter, r *http.Request) {
	cible := r.Header.Get("X-Amz-Target")
	operation := cible
	if i := strings.LastIndex(cible, "."); i >= 0 {
		operation = cible[i+1:]
	}
	message := "Opération non implémentée dans cette version de Gognito."
	if operation != "" {
		message = fmt.Sprintf("Opération %s non implémentée dans cette version de Gognito.", operation)
	}
	w.Header().Set("Content-Type", "application/x-amz-json-1.1")
	w.Header().Set("x-amzn-ErrorType", "UnknownOperationException")
	w.WriteHeader(http.StatusBadRequest)
	json.NewEncoder(w).Encode(map[string]string{
		"__type":  "UnknownOperationException",
		"message": message,
	})
}

// serveurIHM sert les assets hashés avec cache long et retombe sur
// index.html pour les routes SPA (ADR-0013).
func serveurIHM(ihm fs.FS) http.Handler {
	fichiers := http.FileServerFS(ihm)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		chemin := strings.TrimPrefix(r.URL.Path, "/")
		if chemin == "" {
			chemin = "index.html"
		}
		if _, err := fs.Stat(ihm, chemin); err != nil || chemin == "index.html" {
			// Fallback SPA servi à la main : FileServer redirigerait
			// /index.html vers ./ au lieu de rendre le contenu.
			contenu, err := fs.ReadFile(ihm, "index.html")
			if err != nil {
				http.Error(w, "IHM introuvable", http.StatusInternalServerError)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			w.Write(contenu)
			return
		}
		if strings.HasPrefix(chemin, "assets/") {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		} else {
			w.Header().Set("Cache-Control", "no-cache")
		}
		fichiers.ServeHTTP(w, r)
	})
}
