package protocole

// Phase 7 : protocole MCP (HTTP + stdio), catalogue partagé, parité
// MCP = WebMCP, auth par jeton UI, outil inconnu.

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"sort"
	"strings"
	"testing"

	"github.com/nicolachoquet06250/Gognito/internal/config"
	"github.com/nicolachoquet06250/Gognito/internal/domaine"
	"github.com/nicolachoquet06250/Gognito/internal/stockage"
)

func appelMCP(t *testing.T, url, corps string, entetes map[string]string) (int, map[string]any) {
	t.Helper()
	req, _ := http.NewRequest("POST", url+"/mcp", strings.NewReader(corps))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	for k, v := range entetes {
		req.Header.Set(k, v)
	}
	reponse, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer reponse.Body.Close()
	var sortie map[string]any
	_ = json.NewDecoder(reponse.Body).Decode(&sortie)
	return reponse.StatusCode, sortie
}

func nomsOutils(liste []any) []string {
	noms := []string{}
	for _, item := range liste {
		noms = append(noms, item.(map[string]any)["name"].(string))
	}
	sort.Strings(noms)
	return noms
}

func TestMCPProtocoleEtParite(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())

	// initialize : négociation de version + serverInfo.
	code, rep := appelMCP(t, env.serveur.URL,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-03-26","capabilities":{},"clientInfo":{"name":"test","version":"0"}}}`, nil)
	resultat := rep["result"].(map[string]any)
	if code != 200 || resultat["protocolVersion"] != "2025-03-26" ||
		resultat["serverInfo"].(map[string]any)["name"] != "gognito" {
		t.Fatalf("initialize = %d %v", code, rep)
	}
	// Notification : 202 sans corps.
	code, _ = appelMCP(t, env.serveur.URL,
		`{"jsonrpc":"2.0","method":"notifications/initialized"}`, nil)
	if code != http.StatusAccepted {
		t.Fatalf("notification = %d, attendu 202", code)
	}
	// ping.
	_, rep = appelMCP(t, env.serveur.URL, `{"jsonrpc":"2.0","id":2,"method":"ping"}`, nil)
	if rep["result"] == nil {
		t.Fatalf("ping = %v", rep)
	}

	// tools/list MCP == catalogue == GET /_ui/api/outils (WebMCP).
	_, rep = appelMCP(t, env.serveur.URL, `{"jsonrpc":"2.0","id":3,"method":"tools/list"}`, nil)
	outilsMCP := nomsOutils(rep["result"].(map[string]any)["tools"].([]any))
	reponse, err := http.Get(env.serveur.URL + "/_ui/api/outils")
	if err != nil {
		t.Fatal(err)
	}
	defer reponse.Body.Close()
	var catalogue struct {
		Outils []map[string]any `json:"outils"`
	}
	if err := json.NewDecoder(reponse.Body).Decode(&catalogue); err != nil {
		t.Fatal(err)
	}
	listeWeb := []any{}
	for _, o := range catalogue.Outils {
		listeWeb = append(listeWeb, o)
	}
	outilsWeb := nomsOutils(listeWeb)
	if len(outilsMCP) < 40 {
		t.Fatalf("catalogue trop petit : %d outils", len(outilsMCP))
	}
	if strings.Join(outilsMCP, ",") != strings.Join(outilsWeb, ",") {
		t.Fatalf("parité MCP/WebMCP rompue :\nMCP %v\nWeb %v", outilsMCP, outilsWeb)
	}
	// Annotations honnêtes : lecture vs destruction.
	for _, item := range rep["result"].(map[string]any)["tools"].([]any) {
		outil := item.(map[string]any)
		ann := outil["annotations"].(map[string]any)
		switch outil["name"] {
		case "annuaires_lister":
			if ann["readOnlyHint"] != true || ann["consequential"] != false {
				t.Fatalf("annotations lecture = %v", ann)
			}
		case "annuaire_supprimer":
			if ann["destructiveHint"] != true || ann["consequential"] != true {
				t.Fatalf("annotations destruction = %v", ann)
			}
		}
	}

	// tools/call : état, création d'annuaire, liste utilisateurs.
	call := func(nom, arguments string) map[string]any {
		_, rep := appelMCP(t, env.serveur.URL,
			`{"jsonrpc":"2.0","id":9,"method":"tools/call","params":{"name":"`+nom+`","arguments":`+arguments+`}}`, nil)
		res, ok := rep["result"].(map[string]any)
		if !ok {
			t.Fatalf("tools/call %s = %v", nom, rep)
		}
		if res["isError"] == true {
			t.Fatalf("tools/call %s en erreur : %v", nom, res)
		}
		return res["structuredContent"].(map[string]any)
	}
	etat := call("gognito_etat", `{}`)
	if etat["pools"].(float64) != 1 {
		t.Fatalf("état = %v", etat)
	}
	cree := call("annuaire_creer", `{"name":"mcp-demo","mfa":"OPTIONAL"}`)
	poolID := cree["pool"].(map[string]any)["id"].(string)
	users := call("utilisateurs_lister", `{"poolId":"eu-west-3_Test"}`)
	if len(users["utilisateurs"].([]any)) != 2 {
		t.Fatalf("utilisateurs = %v", users)
	}
	call("annuaire_supprimer", `{"poolId":"`+poolID+`"}`)

	// Outil inconnu : erreur JSON-RPC -32602.
	_, rep = appelMCP(t, env.serveur.URL,
		`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"inexistant","arguments":{}}}`, nil)
	if rep["error"].(map[string]any)["code"].(float64) != -32602 {
		t.Fatalf("outil inconnu = %v", rep)
	}
	// Erreur métier : isError, pas un crash protocole.
	_, rep = appelMCP(t, env.serveur.URL,
		`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"utilisateurs_lister","arguments":{"poolId":"eu-west-3_Nope"}}}`, nil)
	// (pool inconnu = liste vide côté API interne ; on vérifie juste la forme)
	if rep["result"] == nil {
		t.Fatalf("appel métier = %v", rep)
	}
	// Méthode inconnue.
	_, rep = appelMCP(t, env.serveur.URL, `{"jsonrpc":"2.0","id":6,"method":"resources/list"}`, nil)
	if rep["error"].(map[string]any)["code"].(float64) != -32601 {
		t.Fatalf("méthode inconnue = %v", rep)
	}
}

func TestMCPAuthJetonUI(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	// Rebranche un serveur avec jeton UI sur le même service.
	cfg := &config.Config{UI: true, MCP: true, UIToken: "jeton-test",
		Endpoint: "http://localhost:9229", CORSOrigin: "*"}
	srv := &Serveur{Service: env.service, Config: cfg,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	serveur := httptest.NewServer(srv.Handler())
	defer serveur.Close()

	code, _ := appelMCP(t, serveur.URL, `{"jsonrpc":"2.0","id":1,"method":"ping"}`, nil)
	if code != http.StatusUnauthorized {
		t.Fatalf("sans jeton = %d, attendu 401", code)
	}
	code, _ = appelMCP(t, serveur.URL, `{"jsonrpc":"2.0","id":1,"method":"ping"}`,
		map[string]string{"Authorization": "Bearer jeton-test"})
	if code != 200 {
		t.Fatalf("avec jeton Bearer = %d", code)
	}
	code, _ = appelMCP(t, serveur.URL, `{"jsonrpc":"2.0","id":1,"method":"ping"}`,
		map[string]string{"X-Gognito-UI-Token": "jeton-test"})
	if code != 200 {
		t.Fatalf("avec jeton X-Gognito-UI-Token = %d", code)
	}
	// MCP désactivé : pas de route (handler reconstruit).
	cfg.MCP = false
	serveurOff := httptest.NewServer(srv.Handler())
	defer serveurOff.Close()
	code, _ = appelMCP(t, serveurOff.URL, `{"jsonrpc":"2.0","id":1,"method":"ping"}`,
		map[string]string{"Authorization": "Bearer jeton-test"})
	if code != http.StatusNotFound && code != http.StatusMethodNotAllowed {
		t.Fatalf("MCP off = %d, attendu 404/405", code)
	}
}

func TestMCPStdio(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	cfg := &config.Config{UI: true, MCP: true, Endpoint: "http://localhost:9229"}
	srv := &Serveur{Service: env.service, Config: cfg,
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	entree := strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2024-11-05"}}` + "\n" +
			`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"annuaires_lister","arguments":{}}}` + "\n")
	var sortie bytes.Buffer
	if err := srv.MCPStdio(entree, &sortie); err != nil {
		t.Fatal(err)
	}
	lignes := strings.Split(strings.TrimSpace(sortie.String()), "\n")
	if len(lignes) != 2 {
		t.Fatalf("stdio : %d réponses, attendu 2 : %s", len(lignes), sortie.String())
	}
	var init, call map[string]any
	if err := json.Unmarshal([]byte(lignes[0]), &init); err != nil {
		t.Fatal(err)
	}
	if init["result"].(map[string]any)["protocolVersion"] != "2024-11-05" {
		t.Fatalf("stdio initialize = %v", init)
	}
	if err := json.Unmarshal([]byte(lignes[1]), &call); err != nil {
		t.Fatal(err)
	}
	structured := call["result"].(map[string]any)["structuredContent"].(map[string]any)
	if len(structured["pools"].([]any)) != 1 {
		t.Fatalf("stdio annuaires = %v", structured)
	}
}

// Régression revue PR #11 : groupe_modifier sans precedence préserve
// la précédence existante au lieu de l'écraser à 0.
func TestGroupeModifierSansPrecedence(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	pool, err := env.service.CreateUserPool(domaine.OptionsPool{Name: "mcp-groupes"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := env.service.CreateGroup(pool.ID, "admins", "avant", 7); err != nil {
		t.Fatal(err)
	}
	srv := &Serveur{Service: env.service, Config: &config.Config{UI: true, MCP: true},
		Logger: slog.New(slog.NewTextHandler(io.Discard, nil))}
	res, err := srv.ExecuterOutil("groupe_modifier", map[string]any{
		"poolId": pool.ID, "groupe": "admins", "description": "après"})
	if err != nil {
		t.Fatal(err)
	}
	_ = res
	g, err := env.service.GetGroup(pool.ID, "admins")
	if err != nil {
		t.Fatal(err)
	}
	if g.Precedence != 7 || g.Description != "après" {
		t.Fatalf("groupe = %+v, précédence 7 et description après attendues", g)
	}
}
