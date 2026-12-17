// Package protocole expose la surface HTTP de Gognito : protocole
// Cognito (AWS JSON 1.1) sur POST /, JWKS, healthcheck, endpoints dev
// optionnels, API interne et IHM embarquée.
package protocole

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/nicolachoquet06250/Gognito/internal/config"
	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

// Version est injectée au build depuis le fichier VERSION.
var Version = "dev"

type Serveur struct {
	Service *domaine.Service
	Config  *config.Config
	Logger  *slog.Logger
	IHM     fs.FS
	Seed    *domaine.Seed // pour /_dev/reset et l'écran seed

	mu       sync.Mutex
	codes    []domaine.LivraisonCode // derniers codes livrés (mémoire seule)
	activite []Activite
}

type Activite struct {
	Quand   time.Time `json:"quand"`
	Message string    `json:"message"`
}

// NoterCode enregistre une livraison pour l'IHM et /_dev/codes.
func (s *Serveur) NoterCode(l domaine.LivraisonCode) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.codes = append([]domaine.LivraisonCode{l}, s.codes...)
	if len(s.codes) > 100 {
		s.codes = s.codes[:100]
	}
	s.noterActivite(fmt.Sprintf("Code %s émis pour %s", l.Type, l.Username))
}

func (s *Serveur) noterActivite(message string) {
	s.activite = append([]Activite{{Quand: time.Now().UTC(), Message: message}}, s.activite...)
	if len(s.activite) > 50 {
		s.activite = s.activite[:50]
	}
}

func (s *Serveur) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", s.healthz)
	mux.HandleFunc("POST /{$}", s.dispatch)
	mux.HandleFunc("OPTIONS /{$}", s.corsPreflight)
	if s.Config.DevCodes {
		mux.HandleFunc("GET /_dev/codes", s.devCodes)
	}
	if s.Config.DevReset {
		mux.HandleFunc("POST /_dev/reset", s.devReset)
	}
	// Routage manuel pour JWKS/IHM/API interne : les motifs ServeMux
	// /{pool}/... et /_ui/... entrent en conflit.
	interne := s.apiInterne()
	if s.Config.UI {
		// Préfixe indépendant du handler GET : les POST du testeur
		// (/_ui/api/testeur/...) doivent atteindre apiInterne (revue PR #2).
		mux.Handle("POST /_ui/api/", interne)
		mux.Handle("PUT /_ui/api/", interne)
		mux.Handle("DELETE /_ui/api/", interne)
	}
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		chemin := r.URL.Path
		if strings.HasSuffix(chemin, "/.well-known/jwks.json") {
			pool := strings.TrimSuffix(strings.TrimPrefix(chemin, "/"), "/.well-known/jwks.json")
			if pool != "" && !strings.Contains(pool, "/") {
				r.SetPathValue("pool", pool)
				s.jwks(w, r)
				return
			}
		}
		if s.Config.UI {
			if strings.HasPrefix(chemin, "/_ui/api/") {
				interne.ServeHTTP(w, r)
				return
			}
			if (chemin == "/ui" || strings.HasPrefix(chemin, "/ui/")) && s.IHM != nil {
				http.StripPrefix("/ui", serveurIHM(s.IHM)).ServeHTTP(w, r)
				return
			}
			if chemin == "/" {
				http.Redirect(w, r, "/ui/", http.StatusFound)
				return
			}
		}
		http.NotFound(w, r)
	})
	return s.avecCORS(mux)
}

// NouveauServeur conserve la signature phase 0 pour les tests existants :
// serveur sans service métier (opération inconnue) si svc est nil.
func NouveauServeur(ihm fs.FS) http.Handler {
	cfg := &config.Config{UI: true, CORSOrigin: "*", Endpoint: "http://localhost:9229"}
	s := &Serveur{Config: cfg, IHM: ihm, Logger: slog.Default()}
	return s.Handler()
}

func (s *Serveur) avecCORS(suivant http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origine := s.Config.CORSOrigin
		if origine == "" {
			origine = "*"
		}
		w.Header().Set("Access-Control-Allow-Origin", origine)
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, X-Amz-Target, Authorization, X-Amz-Date, X-Amz-Security-Token")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		suivant.ServeHTTP(w, r)
	})
}

func (s *Serveur) corsPreflight(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusNoContent)
}

func (s *Serveur) healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","version":%q}`+"\n", Version)
}

func (s *Serveur) jwks(w http.ResponseWriter, r *http.Request) {
	poolID := r.PathValue("pool")
	if s.Service == nil {
		http.NotFound(w, r)
		return
	}
	pool, err := s.Service.Stockage.GetPool(poolID)
	if err != nil || pool == nil {
		http.NotFound(w, r)
		return
	}
	doc, err := s.Service.JWKS(poolID)
	if err != nil {
		http.Error(w, "erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(doc)
}

func ecrireErreurAWS(w http.ResponseWriter, err error) {
	if e, ok := err.(*domaine.Erreur); ok {
		code := e.HTTP
		if code == 0 {
			code = 400
		}
		w.Header().Set("Content-Type", "application/x-amz-json-1.1")
		w.Header().Set("x-amzn-ErrorType", e.Type)
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]string{"__type": e.Type, "message": e.Message})
		return
	}
	w.Header().Set("Content-Type", "application/x-amz-json-1.1")
	w.Header().Set("x-amzn-ErrorType", "InternalErrorException")
	w.WriteHeader(http.StatusInternalServerError)
	json.NewEncoder(w).Encode(map[string]string{"__type": "InternalErrorException", "message": "Internal error"})
}

func ecrireJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/x-amz-json-1.1")
	json.NewEncoder(w).Encode(v)
}

// dispatch route POST / par X-Amz-Target, journalise sans le corps.
func (s *Serveur) dispatch(w http.ResponseWriter, r *http.Request) {
	debut := time.Now()
	cible := r.Header.Get("X-Amz-Target")
	operation := cible
	if i := strings.LastIndex(cible, "."); i >= 0 {
		operation = cible[i+1:]
	}
	statut := &captureStatut{ResponseWriter: w, code: 200}
	defer func() {
		if s.Logger != nil {
			s.Logger.Info("opération", "op", operation, "statut", statut.code,
				"duree_ms", time.Since(debut).Milliseconds())
		}
	}()
	if s.Service == nil {
		operationInconnue(statut, operation)
		return
	}
	corps, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		ecrireErreurAWS(statut, domaine.ErrInvalidParam("Unreadable body"))
		return
	}
	var requete map[string]any
	if len(corps) > 0 {
		if err := json.Unmarshal(corps, &requete); err != nil {
			ecrireErreurAWS(statut, domaine.ErrInvalidParam("Invalid JSON body"))
			return
		}
	}
	if requete == nil {
		requete = map[string]any{}
	}
	reponse, err := s.executer(operation, requete)
	if err != nil {
		if _, connue := operationsConnues[operation]; !connue {
			operationInconnue(statut, operation)
			return
		}
		ecrireErreurAWS(statut, err)
		return
	}
	ecrireJSON(statut, reponse)
}

type captureStatut struct {
	http.ResponseWriter
	code int
}

func (c *captureStatut) WriteHeader(code int) {
	c.code = code
	c.ResponseWriter.WriteHeader(code)
}

var operationsConnues = map[string]bool{
	"SignUp": true, "ConfirmSignUp": true, "ResendConfirmationCode": true,
	"InitiateAuth": true, "RespondToAuthChallenge": true,
	"ForgotPassword": true, "ConfirmForgotPassword": true,
	"AssociateSoftwareToken": true, "VerifySoftwareToken": true,
	"SetUserMFAPreference": true, "ChangePassword": true,
	"DeleteUser": true, "GlobalSignOut": true, "GetUser": true,
	"RevokeToken": true,
}

func init() {
	for op := range operationsAdmin {
		operationsConnues[op] = true
	}
}

func operationInconnue(w http.ResponseWriter, operation string) {
	message := "Opération non implémentée dans cette version de Gognito."
	if operation != "" {
		message = fmt.Sprintf("Opération %s non implémentée dans cette version de Gognito.", operation)
	}
	ecrireErreurAWS(w, domaine.Err("UnknownOperationException", message))
}

func chaine(m map[string]any, cle string) string {
	v, _ := m[cle].(string)
	return v
}

func attributsDe(m map[string]any) map[string]string {
	attributs := map[string]string{}
	liste, _ := m["UserAttributes"].([]any)
	for _, item := range liste {
		paire, _ := item.(map[string]any)
		attributs[chaine(paire, "Name")] = chaine(paire, "Value")
	}
	return attributs
}

func listeAttributs(u *domaine.Utilisateur) []map[string]string {
	noms := make([]string, 0, len(u.Attributes))
	for nom := range u.Attributes {
		noms = append(noms, nom)
	}
	sort.Strings(noms)
	sortie := []map[string]string{}
	for _, nom := range noms {
		sortie = append(sortie, map[string]string{"Name": nom, "Value": u.Attributes[nom]})
	}
	return sortie
}

func reponseAuth(res *domaine.ResultatAuth) map[string]any {
	if res.Challenge != "" {
		params := res.Parametres
		if params == nil {
			params = map[string]string{}
		}
		return map[string]any{
			"ChallengeName":       res.Challenge,
			"Session":             res.Session,
			"ChallengeParameters": params,
		}
	}
	resultat := map[string]any{
		"AccessToken": res.Jetons.AccessToken,
		"IdToken":     res.Jetons.IdToken,
		"ExpiresIn":   res.Jetons.ExpiresIn,
		"TokenType":   "Bearer",
	}
	if res.Jetons.RefreshToken != "" {
		resultat["RefreshToken"] = res.Jetons.RefreshToken
	}
	return map[string]any{"AuthenticationResult": resultat, "ChallengeParameters": map[string]string{}}
}

func (s *Serveur) executer(operation string, req map[string]any) (map[string]any, error) {
	svc := s.Service
	if operationsAdmin[operation] {
		return s.executerAdmin(operation, req)
	}
	switch operation {
	case "SignUp":
		insc, err := svc.SignUp(chaine(req, "ClientId"), chaine(req, "SecretHash"),
			chaine(req, "Username"), chaine(req, "Password"), attributsDe(req))
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.noterActivite("Inscription de " + chaine(req, "Username"))
		s.mu.Unlock()
		return map[string]any{"UserConfirmed": insc.Confirmed, "UserSub": insc.Sub,
			"CodeDeliveryDetails": insc.Livraison}, nil
	case "ConfirmSignUp":
		err := svc.ConfirmSignUp(chaine(req, "ClientId"), chaine(req, "SecretHash"),
			chaine(req, "Username"), chaine(req, "ConfirmationCode"))
		return map[string]any{}, err
	case "ResendConfirmationCode":
		livraison, err := svc.ResendConfirmationCode(chaine(req, "ClientId"),
			chaine(req, "SecretHash"), chaine(req, "Username"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"CodeDeliveryDetails": livraison}, nil
	case "InitiateAuth":
		params := map[string]string{}
		if brut, ok := req["AuthParameters"].(map[string]any); ok {
			for k, v := range brut {
				params[k], _ = v.(string)
			}
		}
		res, err := svc.InitiateAuth(chaine(req, "ClientId"), chaine(req, "AuthFlow"), params)
		if err != nil {
			return nil, err
		}
		return reponseAuth(res), nil
	case "RespondToAuthChallenge":
		reponses := map[string]string{}
		if brut, ok := req["ChallengeResponses"].(map[string]any); ok {
			for k, v := range brut {
				reponses[k], _ = v.(string)
			}
		}
		res, err := svc.RespondToAuthChallenge(chaine(req, "ClientId"),
			chaine(req, "ChallengeName"), chaine(req, "Session"), reponses)
		if err != nil {
			return nil, err
		}
		return reponseAuth(res), nil
	case "ForgotPassword":
		livraison, err := svc.ForgotPassword(chaine(req, "ClientId"),
			chaine(req, "SecretHash"), chaine(req, "Username"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"CodeDeliveryDetails": livraison}, nil
	case "ConfirmForgotPassword":
		err := svc.ConfirmForgotPassword(chaine(req, "ClientId"), chaine(req, "SecretHash"),
			chaine(req, "Username"), chaine(req, "ConfirmationCode"), chaine(req, "Password"))
		return map[string]any{}, err
	case "AssociateSoftwareToken":
		secret, session, err := svc.AssociateSoftwareToken(chaine(req, "AccessToken"), chaine(req, "Session"))
		if err != nil {
			return nil, err
		}
		reponse := map[string]any{"SecretCode": secret}
		if session != "" {
			reponse["Session"] = session
		}
		return reponse, nil
	case "VerifySoftwareToken":
		session, err := svc.VerifySoftwareToken(chaine(req, "AccessToken"),
			chaine(req, "Session"), chaine(req, "UserCode"))
		if err != nil {
			return nil, err
		}
		reponse := map[string]any{"Status": "SUCCESS"}
		if session != "" {
			reponse["Session"] = session
		}
		return reponse, nil
	case "SetUserMFAPreference":
		enabled, preferred := false, false
		if reglages, ok := req["SoftwareTokenMfaSettings"].(map[string]any); ok {
			enabled, _ = reglages["Enabled"].(bool)
			preferred, _ = reglages["PreferredMfa"].(bool)
		}
		err := svc.SetUserMFAPreference(chaine(req, "AccessToken"), enabled, preferred)
		return map[string]any{}, err
	case "ChangePassword":
		err := svc.ChangePassword(chaine(req, "AccessToken"),
			chaine(req, "PreviousPassword"), chaine(req, "ProposedPassword"))
		return map[string]any{}, err
	case "DeleteUser":
		return map[string]any{}, svc.DeleteUser(chaine(req, "AccessToken"))
	case "GlobalSignOut":
		return map[string]any{}, svc.GlobalSignOut(chaine(req, "AccessToken"))
	case "RevokeToken":
		err := svc.RevokeToken(chaine(req, "ClientId"), chaine(req, "SecretHash"), chaine(req, "Token"))
		return map[string]any{}, err
	case "GetUser":
		u, err := svc.GetUser(chaine(req, "AccessToken"))
		if err != nil {
			return nil, err
		}
		reponse := map[string]any{
			"Username":       u.Username,
			"UserAttributes": listeAttributs(u),
			"UserStatus":     u.Status,
			"Enabled":        u.Enabled,
		}
		if u.TOTPEnabled && u.TOTPVerified {
			reponse["UserMFASettingList"] = []string{"SOFTWARE_TOKEN_MFA"}
			if u.TOTPPreferred {
				reponse["PreferredMfaSetting"] = "SOFTWARE_TOKEN_MFA"
			}
		}
		return reponse, nil
	}
	return nil, domaine.Err("UnknownOperationException", "Opération "+operation+" non implémentée")
}

// --- Endpoints dev (désactivés par défaut) ---

func (s *Serveur) devCodes(w http.ResponseWriter, r *http.Request) {
	username := domaine.NormaliserUsername(r.URL.Query().Get("username"))
	s.mu.Lock()
	defer s.mu.Unlock()
	sortie := []map[string]any{}
	for _, c := range s.codes {
		if username != "" && c.Username != username {
			continue
		}
		sortie = append(sortie, map[string]any{
			"username": c.Username, "type": c.Type, "code": c.Code,
			"poolId": c.PoolID, "expiresAt": c.ExpiresAt.Format(time.RFC3339),
		})
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"codes": sortie})
}

func (s *Serveur) reinitialiser() error {
	if err := s.Service.Stockage.Reset(); err != nil {
		return err
	}
	s.mu.Lock()
	s.codes = nil
	s.noterActivite("Base réinitialisée")
	s.mu.Unlock()
	if s.Seed != nil {
		_, err := s.Service.AppliquerSeed(s.Seed)
		return err
	}
	return nil
}

func (s *Serveur) devReset(w http.ResponseWriter, r *http.Request) {
	if err := s.reinitialiser(); err != nil {
		http.Error(w, "reset impossible : "+err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"reset": true})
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
