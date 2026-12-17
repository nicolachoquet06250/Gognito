package protocole

// Phase 5 (consolidation) : pages hébergées Vue 3 servies avec données
// injectées, repli HTML serveur sans bundle.

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/nicolachoquet06250/Gognito/internal/config"
	"github.com/nicolachoquet06250/Gognito/internal/stockage"
)

func TestPagesHebergeesVue(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	cfg := &config.Config{UI: true, CORSOrigin: "*", Endpoint: "http://localhost:9229"}
	ihm := fstest.MapFS{
		"index.html":  {Data: []byte("<html>console</html>")},
		"hosted.html": {Data: []byte(`<html><head><!--GOGNITO_HOSTED_DATA--></head><body><div id="app"></div></body></html>`)},
	}
	srv := &Serveur{Service: env.service, Config: cfg,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), IHM: ihm}
	serveur := httptest.NewServer(srv.Handler())
	defer serveur.Close()

	for chemin, page := range map[string]string{
		"/login?client_id=client-test":          `"page":"login"`,
		"/signup?client_id=client-test":         `"page":"signup"`,
		"/forgotPassword?client_id=client-test": `"page":"forgot"`,
	} {
		reponse, err := http.Get(serveur.URL + chemin)
		if err != nil {
			t.Fatal(err)
		}
		brut, _ := io.ReadAll(reponse.Body)
		reponse.Body.Close()
		corps := string(brut)
		if reponse.StatusCode != 200 ||
			!strings.Contains(corps, "window.__GOGNITO_HOSTED__=") ||
			!strings.Contains(corps, page) ||
			!strings.Contains(corps, `"clientId":"client-test"`) {
			t.Fatalf("%s : page hébergée Vue attendue, reçu %d %s", chemin, reponse.StatusCode, corps)
		}
	}

	// Sans bundle hosted.html : repli HTML serveur historique.
	srv.IHM = fstest.MapFS{"index.html": {Data: []byte("<html>console</html>")}}
	reponse, err := http.Get(serveur.URL + "/login?client_id=client-test")
	if err != nil {
		t.Fatal(err)
	}
	brut, _ := io.ReadAll(reponse.Body)
	reponse.Body.Close()
	if !strings.Contains(string(brut), "Se connecter") ||
		strings.Contains(string(brut), "__GOGNITO_HOSTED__") {
		t.Fatalf("repli HTML serveur attendu, reçu %s", brut)
	}
}

// Régression conformité Amplify (phase 5) : les suffixes d'ID de pool
// et les ID client générés sont alphanumériques comme chez AWS — un
// « _ » dans le suffixe cassait l'identité SRP côté Amplify.
func TestIdentifiantsAlphanumeriques(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	for i := 0; i < 30; i++ {
		statut, corps := env.appel(t, "CreateUserPool", map[string]any{"PoolName": "pool-id"})
		if statut != 200 {
			t.Fatalf("CreateUserPool %d %v", statut, corps)
		}
		poolID := corps["UserPool"].(map[string]any)["Id"].(string)
		suffixe := strings.SplitN(poolID, "_", 2)[1]
		for _, c := range suffixe {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
				t.Fatalf("suffixe de pool non alphanumérique : %s", poolID)
			}
		}
		statut, corps = env.appel(t, "CreateUserPoolClient", map[string]any{
			"UserPoolId": poolID, "ClientName": "web", "GenerateSecret": true,
		})
		if statut != 200 {
			t.Fatalf("CreateUserPoolClient %d %v", statut, corps)
		}
		client := corps["UserPoolClient"].(map[string]any)
		for _, champ := range []string{"ClientId", "ClientSecret"} {
			for _, c := range client[champ].(string) {
				if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9') {
					t.Fatalf("%s non alphanumérique : %s", champ, client[champ])
				}
			}
		}
	}
}

// Régression revue PR #6 : console désactivée, pages hébergées en HTML
// serveur (les assets Vue /ui/ ne sont pas servis, shell blanc sinon).
func TestPagesHebergeesSansConsole(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	cfg := &config.Config{UI: false, CORSOrigin: "*", Endpoint: "http://localhost:9229"}
	ihm := fstest.MapFS{
		"index.html":  {Data: []byte("<html>console</html>")},
		"hosted.html": {Data: []byte(`<html><head><!--GOGNITO_HOSTED_DATA--></head><body><div id="app"></div></body></html>`)},
	}
	srv := &Serveur{Service: env.service, Config: cfg,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil)), IHM: ihm}
	serveur := httptest.NewServer(srv.Handler())
	defer serveur.Close()

	reponse, err := http.Get(serveur.URL + "/login?client_id=client-test")
	if err != nil {
		t.Fatal(err)
	}
	brut, _ := io.ReadAll(reponse.Body)
	reponse.Body.Close()
	corps := string(brut)
	if reponse.StatusCode != 200 || strings.Contains(corps, "__GOGNITO_HOSTED__") ||
		!strings.Contains(corps, "<form") {
		t.Fatalf("repli HTML serveur attendu sans console : %d %s", reponse.StatusCode, corps)
	}
}

// Phase 6 (release) : en-têtes de sécurité sur toutes les réponses.
func TestEnTetesSecurite(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	reponse, err := http.Get(env.serveur.URL + "/healthz")
	if err != nil {
		t.Fatal(err)
	}
	defer reponse.Body.Close()
	for entete, attendu := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	} {
		if reponse.Header.Get(entete) != attendu {
			t.Fatalf("%s = %q, attendu %q", entete, reponse.Header.Get(entete), attendu)
		}
	}
}
