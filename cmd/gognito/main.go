// Commande gognito : clone local de Cognito, binaire unique
// (API AWS JSON + IHM Vue 3 embarquée). Développement local uniquement.
package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/nicolachoquet06250/Gognito/internal/protocole"
	"github.com/nicolachoquet06250/Gognito/web"
)

func main() {
	port := flag.Int("port", portDepuisEnv(), "port d'écoute (défaut 9229, ou GOGNITO_PORT)")
	flag.Parse()

	adresse := fmt.Sprintf(":%d", *port)
	log.Printf("Gognito %s — écoute sur http://localhost%s (IHM : /ui/)", protocole.Version, adresse)
	log.Fatal(http.ListenAndServe(adresse, protocole.NouveauServeur(web.IHM())))
}

func portDepuisEnv() int {
	if v := os.Getenv("GOGNITO_PORT"); v != "" {
		var p int
		if _, err := fmt.Sscanf(v, "%d", &p); err == nil && p > 0 {
			return p
		}
	}
	return 9229
}
