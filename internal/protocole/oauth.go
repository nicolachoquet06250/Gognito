package protocole

// Phase 4 — Hosted UI locale, OAuth2/OIDC, IdP OIDC simulé, SAML simulé.
// Pages hébergées en Vue 3 (phase 5, bundle hosted.html embarqué,
// données injectées par Go) avec repli HTML serveur si le bundle
// n'est pas buildé ; parcours complet avec MFA TOTP/SMS.
// SAML : assertion locale NON signée XML, simulation explicite.

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"io/fs"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

const cookieSessionHotee = "gognito_hosted_session"

func (s *Serveur) endpoint() string {
	if s.Config != nil && s.Config.Endpoint != "" {
		return strings.TrimSuffix(s.Config.Endpoint, "/")
	}
	return strings.TrimSuffix(s.Service.Endpoint, "/")
}

func erreurOAuth(w http.ResponseWriter, statut int, code, description string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statut)
	json.NewEncoder(w).Encode(map[string]string{"error": code, "error_description": description})
}

func scopesAutorises(client *domaine.Client) map[string]bool {
	out := map[string]bool{
		"openid": true, "profile": true, "email": true, "phone": true,
		"aws.cognito.signin.user.admin": true, "offline_access": true,
	}
	for _, scope := range client.AllowedOAuthScopes {
		out[scope] = true
	}
	return out
}

func validerScopes(client *domaine.Client, demande string) (string, error) {
	if strings.TrimSpace(demande) == "" {
		return "openid", nil
	}
	autorises := scopesAutorises(client)
	for _, scope := range strings.Fields(demande) {
		if !autorises[scope] {
			return "", fmt.Errorf("scope %s is not allowed for this client", scope)
		}
	}
	return demande, nil
}

func fluxOAuthAutorise(client *domaine.Client, flux string) bool {
	if len(client.AllowedOAuthFlows) == 0 {
		return flux == "code" || flux == "implicit"
	}
	for _, f := range client.AllowedOAuthFlows {
		if f == flux {
			return true
		}
	}
	return false
}

func contient(liste []string, v string) bool {
	for _, item := range liste {
		if item == v {
			return true
		}
	}
	return false
}

// routePhase4GET intercepte les chemins phase 4 dans le handler GET /.
func (s *Serveur) routePhase4GET(w http.ResponseWriter, r *http.Request) bool {
	if s.Service == nil {
		return false
	}
	chemin := r.URL.Path
	switch {
	case strings.HasSuffix(chemin, "/.well-known/openid-configuration"):
		poolID := strings.TrimSuffix(strings.TrimPrefix(chemin, "/"), "/.well-known/openid-configuration")
		if poolID != "" && !strings.Contains(poolID, "/") {
			s.discovery(w, r, poolID)
			return true
		}
	case chemin == "/oauth2/authorize":
		s.authorize(w, r)
		return true
	case chemin == "/oauth2/userInfo":
		s.userInfo(w, r)
		return true
	case chemin == "/oauth2/idpresponse":
		s.idpReponse(w, r)
		return true
	case chemin == "/logout":
		s.logout(w, r)
		return true
	case chemin == "/login":
		s.pageLogin(w, r, "")
		return true
	case chemin == "/signup":
		s.pageSignup(w, r, "")
		return true
	case chemin == "/forgotPassword":
		s.pageForgot(w, r, "")
		return true
	case strings.HasPrefix(chemin, "/idp/"):
		s.routeIdP(w, r)
		return true
	case strings.HasPrefix(chemin, "/saml/"):
		s.routeSAML(w, r)
		return true
	}
	return false
}

func (s *Serveur) discovery(w http.ResponseWriter, r *http.Request, poolID string) {
	pool, err := s.Service.Stockage.GetPool(poolID)
	if err != nil || pool == nil {
		http.NotFound(w, r)
		return
	}
	base := s.endpoint()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"issuer":                                base + "/" + poolID,
		"authorization_endpoint":                base + "/oauth2/authorize",
		"token_endpoint":                        base + "/oauth2/token",
		"userinfo_endpoint":                     base + "/oauth2/userInfo",
		"end_session_endpoint":                  base + "/logout",
		"jwks_uri":                              base + "/" + poolID + "/.well-known/jwks.json",
		"response_types_supported":              []string{"code", "token", "id_token", "token id_token"},
		"grant_types_supported":                 []string{"authorization_code", "refresh_token", "client_credentials"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
		"scopes_supported":                      []string{"openid", "profile", "email", "phone", "aws.cognito.signin.user.admin"},
		"token_endpoint_auth_methods_supported": []string{"client_secret_basic", "client_secret_post", "none"},
		"code_challenge_methods_supported":      []string{"S256", "plain"},
		"claims_supported":                      []string{"sub", "aud", "iss", "exp", "iat", "auth_time", "token_use", "cognito:username", "cognito:groups", "email", "email_verified", "name", "identities", "nonce"},
	})
}

// --- Pages hébergées ---

// donneesPageHotee est injecté dans le bundle Vue des pages hébergées.
type donneesPageHotee struct {
	Page      string `json:"page"`
	Title     string `json:"title"`
	PoolName  string `json:"poolName"`
	Color     string `json:"color"`
	LogoURL   string `json:"logoUrl,omitempty"`
	ClientID  string `json:"clientId"`
	OAuth     string `json:"oauth"`
	Error     string `json:"error,omitempty"`
	Username  string `json:"username,omitempty"`
	Challenge string `json:"challenge,omitempty"`
	Session   string `json:"session,omitempty"`
	IdPs      []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"idps,omitempty"`
}

// rendreHotee sert la page hébergée Vue 3 (hosted.html embarqué) avec
// les données injectées ; sans bundle buildé, repli sur le HTML
// serveur historique (corpsFallback).
func (s *Serveur) rendreHotee(w http.ResponseWriter, pool *domaine.Pool, titre, corpsFallback string, d donneesPageHotee) {
	d.Title = titre
	d.PoolName = "Gognito"
	d.Color = "#5b5bd6"
	if pool != nil {
		d.PoolName = pool.Name
		if pool.HostedUICouleur != "" {
			d.Color = pool.HostedUICouleur
		}
		d.LogoURL = pool.HostedUILogoURL
	}
	// Console désactivée : les assets /ui/ ne sont pas servis, le shell
	// Vue resterait blanc — repli HTML serveur (revue PR #6).
	if s.Config.UI && s.IHM != nil {
		if contenu, err := fs.ReadFile(s.IHM, "hosted.html"); err == nil &&
			strings.Contains(string(contenu), "<!--GOGNITO_HOSTED_DATA-->") {
			brut, err := json.Marshal(d)
			if err == nil {
				// Échapper </script> éventuel dans les données.
				brut = []byte(strings.ReplaceAll(string(brut), "</", `<\/`))
				page := strings.Replace(string(contenu), "<!--GOGNITO_HOSTED_DATA-->",
					"<script>window.__GOGNITO_HOSTED__="+string(brut)+"</script>", 1)
				w.Header().Set("Content-Type", "text/html; charset=utf-8")
				w.Header().Set("Cache-Control", "no-cache")
				_, _ = w.Write([]byte(page))
				return
			}
		}
	}
	s.pageHotee(w, pool, titre, corpsFallback)
}

func (s *Serveur) pageHotee(w http.ResponseWriter, pool *domaine.Pool, titre, corps string) {
	couleur := "#5b5bd6"
	nom := "Gognito"
	logo := ""
	if pool != nil {
		nom = pool.Name
		if pool.HostedUICouleur != "" {
			couleur = pool.HostedUICouleur
		}
		if pool.HostedUILogoURL != "" {
			logo = fmt.Sprintf(`<img src="%s" alt="" style="max-height:48px">`, html.EscapeString(pool.HostedUILogoURL))
		}
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<!doctype html><html lang="fr"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>%s — %s</title><style>
body{font-family:system-ui,sans-serif;background:#f4f4f8;color:#1c1c28;display:grid;place-items:center;min-height:100vh;margin:0}
main{background:#fff;border-radius:16px;padding:2rem;max-width:380px;width:92%%;box-shadow:0 8px 32px rgba(0,0,0,.12)}
h1{font-size:1.3rem} label{display:block;margin:.8rem 0 .3rem;font-size:.9rem}
input{width:100%%;padding:.6rem;border:1px solid #c9c9d4;border-radius:8px;box-sizing:border-box}
button{width:100%%;padding:.7rem;margin-top:1rem;border:0;border-radius:8px;background:%s;color:#fff;font-weight:600;cursor:pointer}
a{color:%s} .erreur{background:#fdecec;color:#8a1f1f;padding:.6rem;border-radius:8px}
.idp{display:block;text-align:center;border:1px solid #c9c9d4;border-radius:8px;padding:.6rem;margin-top:.6rem;text-decoration:none;color:#1c1c28}
</style></head><body><main>%s<h1>%s</h1>%s</main></body></html>`,
		html.EscapeString(titre), html.EscapeString(nom), couleur, couleur, logo,
		html.EscapeString(titre), corps)
}

func champCache(nom, valeur string) string {
	return fmt.Sprintf(`<input type="hidden" name="%s" value="%s">`,
		html.EscapeString(nom), html.EscapeString(valeur))
}

func (s *Serveur) poolClient(clientID string) (*domaine.Client, *domaine.Pool) {
	client, pool, err := s.Service.ClientEtPool(clientID)
	if err != nil {
		return nil, nil
	}
	return client, pool
}

func (s *Serveur) pageLogin(w http.ResponseWriter, r *http.Request, erreur string) {
	q := r.URL.Query()
	clientID, oauth := q.Get("client_id"), q.Get("oauth")
	_, pool := s.poolClient(clientID)
	corps := ""
	if erreur != "" {
		corps += `<p class="erreur">` + html.EscapeString(erreur) + `</p>`
	}
	corps += `<form method="post" action="/login">` +
		champCache("client_id", clientID) + champCache("oauth", oauth) +
		`<label>Email ou nom d'utilisateur<input name="username" required autocomplete="username"></label>
<label>Mot de passe<input name="password" type="password" required autocomplete="current-password"></label>
<button type="submit">Se connecter</button></form>`
	donnees := donneesPageHotee{Page: "login", ClientID: clientID, OAuth: oauth, Error: erreur}
	// Boutons fédérés : IdP du pool (ou ceux autorisés par le client).
	if pool != nil {
		if idps, _, err := s.Service.ListIdentityProviders(pool.ID, 60, ""); err == nil {
			for _, idp := range idps {
				params := url.Values{}
				if oauth != "" {
					if brut, err := base64.RawURLEncoding.DecodeString(oauth); err == nil {
						params, _ = url.ParseQuery(string(brut))
					}
				}
				params.Set("client_id", clientID)
				params.Set("identity_provider", idp.Name)
				if params.Get("response_type") == "" {
					params.Set("response_type", "code")
				}
				if params.Get("redirect_uri") == "" {
					if client, _ := s.poolClient(clientID); client != nil && len(client.CallbackURLs) > 0 {
						params.Set("redirect_uri", client.CallbackURLs[0])
					}
				}
				corps += fmt.Sprintf(`<a class="idp" href="/oauth2/authorize?%s">Se connecter avec %s</a>`,
					params.Encode(), html.EscapeString(idp.Name))
				donnees.IdPs = append(donnees.IdPs, struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				}{idp.Name, "/oauth2/authorize?" + params.Encode()})
			}
		}
	}
	corps += fmt.Sprintf(`<p><a href="/signup?client_id=%s&oauth=%s">Créer un compte</a> ·
<a href="/forgotPassword?client_id=%s&oauth=%s">Mot de passe oublié ?</a></p>`,
		url.QueryEscape(clientID), url.QueryEscape(oauth), url.QueryEscape(clientID), url.QueryEscape(oauth))
	s.rendreHotee(w, pool, "Connexion", corps, donnees)
}

func (s *Serveur) poserSessionHotee(w http.ResponseWriter, u *domaine.Utilisateur) {
	if u == nil {
		return
	}
	brut, err := s.Service.CreerSessionHotee(u)
	if err != nil {
		return
	}
	http.SetCookie(w, &http.Cookie{Name: cookieSessionHotee, Value: brut, Path: "/",
		HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 8 * 3600})
}

func retourApresLogin(w http.ResponseWriter, r *http.Request, oauth string) {
	if oauth != "" {
		if brut, err := base64.RawURLEncoding.DecodeString(oauth); err == nil {
			http.Redirect(w, r, "/oauth2/authorize?"+string(brut), http.StatusFound)
			return
		}
	}
	http.Redirect(w, r, "/ui/", http.StatusFound)
}

func (s *Serveur) pageChallenge(w http.ResponseWriter, pool *domaine.Pool, clientID, oauth, username, challenge, session string) {
	corps := `<p>Double authentification requise (` + html.EscapeString(challenge) + `).</p>
<form method="post" action="/login/challenge">` +
		champCache("client_id", clientID) + champCache("oauth", oauth) +
		champCache("username", username) + champCache("challenge", challenge) +
		champCache("session", session) +
		`<label>Code<input name="code" required autocomplete="one-time-code"></label>
<button type="submit">Valider</button></form>`
	s.rendreHotee(w, pool, "Vérification", corps, donneesPageHotee{
		Page: "challenge", ClientID: clientID, OAuth: oauth,
		Username: username, Challenge: challenge, Session: session,
	})
}

func (s *Serveur) postLogin(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	clientID, oauth := r.Form.Get("client_id"), r.Form.Get("oauth")
	username := r.Form.Get("username")
	res, u, err := s.Service.ConnexionHotee(clientID, username, r.Form.Get("password"))
	if err != nil {
		r.URL.RawQuery = url.Values{"client_id": {clientID}, "oauth": {oauth}}.Encode()
		s.pageLogin(w, r, err.Error())
		return
	}
	_, pool := s.poolClient(clientID)
	if res.Challenge != "" {
		s.pageChallenge(w, pool, clientID, oauth, username, res.Challenge, res.Session)
		return
	}
	s.poserSessionHotee(w, u)
	retourApresLogin(w, r, oauth)
}

func (s *Serveur) postLoginChallenge(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	clientID, oauth, username := r.Form.Get("client_id"), r.Form.Get("oauth"), r.Form.Get("username")
	challenge := r.Form.Get("challenge")
	code := r.Form.Get("code")
	reponses := map[string]string{"USERNAME": username, "ANSWER": code,
		"SOFTWARE_TOKEN_MFA_CODE": code, "SMS_MFA_CODE": code, "NEW_PASSWORD": code}
	res, u, err := s.Service.RepondreHotee(clientID, challenge, r.Form.Get("session"), reponses)
	_, pool := s.poolClient(clientID)
	if err != nil {
		s.pageHotee(w, pool, "Vérification", `<p class="erreur">`+html.EscapeString(err.Error())+
			`</p><p><a href="/login?client_id=`+url.QueryEscape(clientID)+`&oauth=`+url.QueryEscape(oauth)+`">Recommencer</a></p>`)
		return
	}
	if res.Challenge != "" {
		s.pageChallenge(w, pool, clientID, oauth, username, res.Challenge, res.Session)
		return
	}
	s.poserSessionHotee(w, u)
	retourApresLogin(w, r, oauth)
}

func (s *Serveur) pageSignup(w http.ResponseWriter, r *http.Request, erreur string) {
	q := r.URL.Query()
	clientID, oauth := q.Get("client_id"), q.Get("oauth")
	_, pool := s.poolClient(clientID)
	corps := ""
	if erreur != "" {
		corps += `<p class="erreur">` + html.EscapeString(erreur) + `</p>`
	}
	corps += `<form method="post" action="/signup">` +
		champCache("client_id", clientID) + champCache("oauth", oauth) +
		`<label>Email<input name="email" type="email" required autocomplete="email"></label>
<label>Nom<input name="name" autocomplete="name"></label>
<label>Mot de passe<input name="password" type="password" required autocomplete="new-password"></label>
<button type="submit">Créer mon compte</button></form>
<p><a href="/login?client_id=` + url.QueryEscape(clientID) + `&oauth=` + url.QueryEscape(oauth) + `">Déjà un compte ? Se connecter</a></p>`
	s.rendreHotee(w, pool, "Inscription", corps, donneesPageHotee{Page: "signup", ClientID: clientID, OAuth: oauth, Error: erreur})
}

func (s *Serveur) postSignup(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	clientID, oauth, email := r.Form.Get("client_id"), r.Form.Get("oauth"), r.Form.Get("email")
	_, pool := s.poolClient(clientID)
	insc, err := s.Service.SignUpHotee(clientID, email, r.Form.Get("password"),
		map[string]string{"email": email, "name": r.Form.Get("name")})
	if err != nil {
		r.URL.RawQuery = url.Values{"client_id": {clientID}, "oauth": {oauth}}.Encode()
		s.pageSignup(w, r, err.Error())
		return
	}
	if insc.Confirmed {
		http.Redirect(w, r, "/login?client_id="+url.QueryEscape(clientID)+"&oauth="+url.QueryEscape(oauth), http.StatusFound)
		return
	}
	corps := `<p>Code de confirmation envoyé localement (voir logs/IHM codes locaux).</p>
<form method="post" action="/signup/confirm">` +
		champCache("client_id", clientID) + champCache("oauth", oauth) + champCache("username", email) +
		`<label>Code<input name="code" required></label><button type="submit">Confirmer</button></form>`
	s.rendreHotee(w, pool, "Confirmation", corps, donneesPageHotee{
		Page: "signup-confirm", ClientID: clientID, OAuth: oauth, Username: email,
	})
}

func (s *Serveur) postSignupConfirm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	clientID, oauth := r.Form.Get("client_id"), r.Form.Get("oauth")
	_, pool := s.poolClient(clientID)
	if err := s.Service.ConfirmSignUpHotee(clientID, r.Form.Get("username"), r.Form.Get("code")); err != nil {
		s.rendreHotee(w, pool, "Confirmation", `<p class="erreur">`+html.EscapeString(err.Error())+`</p>`,
			donneesPageHotee{Page: "signup-confirm", ClientID: clientID, OAuth: oauth,
				Username: r.Form.Get("username"), Error: err.Error()})
		return
	}
	http.Redirect(w, r, "/login?client_id="+url.QueryEscape(clientID)+"&oauth="+url.QueryEscape(oauth), http.StatusFound)
}

func (s *Serveur) pageForgot(w http.ResponseWriter, r *http.Request, erreur string) {
	q := r.URL.Query()
	clientID, oauth := q.Get("client_id"), q.Get("oauth")
	_, pool := s.poolClient(clientID)
	corps := ""
	if erreur != "" {
		corps += `<p class="erreur">` + html.EscapeString(erreur) + `</p>`
	}
	corps += `<form method="post" action="/forgotPassword">` +
		champCache("client_id", clientID) + champCache("oauth", oauth) +
		`<label>Email<input name="username" required></label>
<button type="submit">Recevoir un code</button></form>`
	s.rendreHotee(w, pool, "Mot de passe oublié", corps, donneesPageHotee{Page: "forgot", ClientID: clientID, OAuth: oauth, Error: erreur})
}

func (s *Serveur) postForgot(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	clientID, oauth, username := r.Form.Get("client_id"), r.Form.Get("oauth"), r.Form.Get("username")
	_, pool := s.poolClient(clientID)
	if _, err := s.Service.ForgotPasswordHotee(clientID, username); err != nil {
		r.URL.RawQuery = url.Values{"client_id": {clientID}, "oauth": {oauth}}.Encode()
		s.pageForgot(w, r, err.Error())
		return
	}
	corps := `<p>Code envoyé localement (voir logs/IHM codes locaux).</p>
<form method="post" action="/forgotPassword/confirm">` +
		champCache("client_id", clientID) + champCache("oauth", oauth) + champCache("username", username) +
		`<label>Code<input name="code" required></label>
<label>Nouveau mot de passe<input name="password" type="password" required></label>
<button type="submit">Réinitialiser</button></form>`
	s.rendreHotee(w, pool, "Nouveau mot de passe", corps, donneesPageHotee{
		Page: "forgot-confirm", ClientID: clientID, OAuth: oauth, Username: username,
	})
}

func (s *Serveur) postForgotConfirm(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	clientID, oauth := r.Form.Get("client_id"), r.Form.Get("oauth")
	_, pool := s.poolClient(clientID)
	if err := s.Service.ConfirmForgotPasswordHotee(clientID, r.Form.Get("username"),
		r.Form.Get("code"), r.Form.Get("password")); err != nil {
		s.rendreHotee(w, pool, "Nouveau mot de passe", `<p class="erreur">`+html.EscapeString(err.Error())+`</p>`,
			donneesPageHotee{Page: "forgot-confirm", ClientID: clientID, OAuth: oauth,
				Username: r.Form.Get("username"), Error: err.Error()})
		return
	}
	http.Redirect(w, r, "/login?client_id="+url.QueryEscape(clientID)+"&oauth="+url.QueryEscape(oauth), http.StatusFound)
}

// --- OAuth2 authorize / token / userInfo / logout ---

func (s *Serveur) authorize(w http.ResponseWriter, r *http.Request) {
	s.authorizeInterne(w, r, false)
}

func (s *Serveur) authorizeInterne(w http.ResponseWriter, r *http.Request, consentementValide bool) {
	q := r.URL.Query()
	clientID := q.Get("client_id")
	client, pool := s.poolClient(clientID)
	if client == nil {
		erreurOAuth(w, 400, "invalid_client", "Unknown client_id")
		return
	}
	redirectURI := q.Get("redirect_uri")
	if redirectURI == "" || !contient(client.CallbackURLs, redirectURI) {
		erreurOAuth(w, 400, "invalid_request", "redirect_uri is not registered for this client")
		return
	}
	erreurRedir := func(code, desc string) {
		cible, _ := url.Parse(redirectURI)
		params := cible.Query()
		params.Set("error", code)
		params.Set("error_description", desc)
		if q.Get("state") != "" {
			params.Set("state", q.Get("state"))
		}
		cible.RawQuery = params.Encode()
		http.Redirect(w, r, cible.String(), http.StatusFound)
	}
	responseType := q.Get("response_type")
	if responseType == "" {
		responseType = "code"
	}
	flux := "implicit"
	if responseType == "code" {
		flux = "code"
	}
	if !fluxOAuthAutorise(client, flux) {
		erreurRedir("unauthorized_client", "response_type "+responseType+" is not allowed for this client")
		return
	}
	scope, err := validerScopes(client, q.Get("scope"))
	if err != nil {
		erreurRedir("invalid_scope", err.Error())
		return
	}
	// Fédération : redirection vers l'IdP simulé / SAML simulé.
	if provider := q.Get("identity_provider"); provider != "" {
		if len(client.SupportedIdentityProviders) > 0 &&
			!contient(client.SupportedIdentityProviders, provider) {
			erreurRedir("invalid_request", "identity_provider is not supported by this client")
			return
		}
		idp, err := s.Service.DescribeIdentityProvider(pool.ID, provider)
		if err != nil || idp == nil {
			erreurRedir("invalid_request", "Unknown identity provider "+provider)
			return
		}
		etat := base64.RawURLEncoding.EncodeToString([]byte(q.Encode()))
		if strings.EqualFold(idp.Type, "SAML") {
			http.Redirect(w, r, "/saml/"+pool.ID+"/"+url.PathEscape(provider)+"/sso?state="+etat, http.StatusFound)
			return
		}
		params := url.Values{
			"client_id": {clientID}, "response_type": {"code"},
			"redirect_uri": {s.endpoint() + "/oauth2/idpresponse"},
			"state":        {etat}, "scope": {"openid profile email"},
		}
		http.Redirect(w, r, "/idp/"+pool.ID+"/"+url.PathEscape(provider)+"/authorize?"+params.Encode(), http.StatusFound)
		return
	}
	// Session hébergée ?
	var u *domaine.Utilisateur
	if cookie, err := r.Cookie(cookieSessionHotee); err == nil {
		u, _ = s.Service.UtilisateurSessionHotee(cookie.Value)
	}
	if u == nil || u.PoolID != pool.ID {
		oauth := base64.RawURLEncoding.EncodeToString([]byte(q.Encode()))
		http.Redirect(w, r, "/login?client_id="+url.QueryEscape(clientID)+"&oauth="+oauth, http.StatusFound)
		return
	}
	// Consentement simulé (désactivable par client).
	if client.OAuthConsentement {
		// consentementValide : approbation explicite de la soumission
		// courante, honorée immédiatement sans attendre le cookie de
		// réponse (revue PR #5).
		consenti := consentementValide
		if cookie, err := r.Cookie("gognito_consent_" + clientID); err == nil && cookie.Value == u.Sub {
			consenti = true
		}
		if !consenti {
			corps := `<p><strong>` + html.EscapeString(client.Name) + `</strong> demande l'accès à votre compte
(` + html.EscapeString(scope) + `).</p><form method="post" action="/oauth2/authorize">`
			for cle, valeurs := range q {
				for _, v := range valeurs {
					corps += champCache(cle, v)
				}
			}
			corps += `<button type="submit" name="decision" value="allow">Autoriser</button>
<button type="submit" name="decision" value="deny" style="background:#888">Refuser</button></form>`
			s.pageHotee(w, pool, "Consentement", corps)
			return
		}
	}
	s.delivrerOAuth(w, r, client, pool, u, q, scope)
}

func (s *Serveur) postAuthorizeConsent(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	q := url.Values{}
	for cle, valeurs := range r.Form {
		if cle == "decision" {
			continue
		}
		q[cle] = valeurs
	}
	if r.Form.Get("decision") != "allow" {
		redirectURI := q.Get("redirect_uri")
		cible, _ := url.Parse(redirectURI)
		params := cible.Query()
		params.Set("error", "access_denied")
		if q.Get("state") != "" {
			params.Set("state", q.Get("state"))
		}
		cible.RawQuery = params.Encode()
		http.Redirect(w, r, cible.String(), http.StatusFound)
		return
	}
	approuve := false
	client, _ := s.poolClient(q.Get("client_id"))
	if client != nil {
		if cookie, err := r.Cookie(cookieSessionHotee); err == nil {
			if u, _ := s.Service.UtilisateurSessionHotee(cookie.Value); u != nil {
				http.SetCookie(w, &http.Cookie{
					Name: "gognito_consent_" + client.ID, Value: u.Sub, Path: "/",
					HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 8 * 3600})
				approuve = true
			}
		}
	}
	r.URL.RawQuery = q.Encode()
	s.authorizeInterne(w, r, approuve)
}

func (s *Serveur) delivrerOAuth(w http.ResponseWriter, r *http.Request, client *domaine.Client, pool *domaine.Pool, u *domaine.Utilisateur, q url.Values, scope string) {
	redirectURI := q.Get("redirect_uri")
	responseType := q.Get("response_type")
	if responseType == "" {
		responseType = "code"
	}
	if responseType == "code" {
		code, err := s.Service.CreerCodeOAuth(&domaine.CodeOAuth{
			PoolID: pool.ID, ClientID: client.ID, Sub: u.Sub, RedirectURI: redirectURI,
			Scope: scope, Nonce: q.Get("nonce"),
			PKCE: q.Get("code_challenge"), PKCEMethod: q.Get("code_challenge_method")})
		if err != nil {
			erreurOAuth(w, 500, "server_error", err.Error())
			return
		}
		cible, _ := url.Parse(redirectURI)
		params := cible.Query()
		params.Set("code", code)
		if q.Get("state") != "" {
			params.Set("state", q.Get("state"))
		}
		cible.RawQuery = params.Encode()
		http.Redirect(w, r, cible.String(), http.StatusFound)
		return
	}
	// Implicit : jetons en fragment.
	jetons, err := s.Service.EmettreJetonsOptions(u, client, domaine.OptionsJetons{
		Scope: scope, Nonce: q.Get("nonce")})
	if err != nil {
		erreurOAuth(w, 500, "server_error", err.Error())
		return
	}
	fragment := url.Values{}
	types := strings.Fields(responseType)
	if contient(types, "token") {
		fragment.Set("access_token", jetons.AccessToken)
		fragment.Set("token_type", "Bearer")
		fragment.Set("expires_in", fmt.Sprint(jetons.ExpiresIn))
	}
	if contient(types, "id_token") {
		fragment.Set("id_token", jetons.IdToken)
	}
	if q.Get("state") != "" {
		fragment.Set("state", q.Get("state"))
	}
	http.Redirect(w, r, redirectURI+"#"+fragment.Encode(), http.StatusFound)
}

func (s *Serveur) clientOAuthToken(w http.ResponseWriter, r *http.Request) (*domaine.Client, *domaine.Pool, bool) {
	clientID, secret, basic := r.BasicAuth()
	if !basic {
		clientID = r.Form.Get("client_id")
		secret = r.Form.Get("client_secret")
	}
	client, pool := s.poolClient(clientID)
	if client == nil {
		erreurOAuth(w, 401, "invalid_client", "Unknown client")
		return nil, nil, false
	}
	if err := s.Service.VerifierSecretClient(client, secret); err != nil {
		erreurOAuth(w, 401, "invalid_client", "Invalid client secret")
		return nil, nil, false
	}
	return client, pool, true
}

func reponseJetonsOAuth(w http.ResponseWriter, jetons *domaine.Jetons, scope string, avecID bool) {
	reponse := map[string]any{
		"access_token": jetons.AccessToken, "token_type": "Bearer",
		"expires_in": jetons.ExpiresIn,
	}
	if avecID && jetons.IdToken != "" {
		reponse["id_token"] = jetons.IdToken
	}
	if jetons.RefreshToken != "" {
		reponse["refresh_token"] = jetons.RefreshToken
	}
	if scope != "" {
		reponse["scope"] = scope
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	json.NewEncoder(w).Encode(reponse)
}

func (s *Serveur) postToken(w http.ResponseWriter, r *http.Request) {
	_ = r.ParseForm()
	client, pool, ok := s.clientOAuthToken(w, r)
	if !ok {
		return
	}
	switch r.Form.Get("grant_type") {
	case "authorization_code":
		code, err := s.Service.ConsommerCodeOAuth(r.Form.Get("code"))
		if err != nil {
			erreurOAuth(w, 400, "invalid_grant", err.Error())
			return
		}
		if code.ClientID != client.ID {
			erreurOAuth(w, 400, "invalid_grant", "Code was issued to another client")
			return
		}
		if redirect := r.Form.Get("redirect_uri"); redirect != "" && redirect != code.RedirectURI {
			erreurOAuth(w, 400, "invalid_grant", "redirect_uri mismatch")
			return
		}
		if code.PKCE != "" {
			verifier := r.Form.Get("code_verifier")
			calcule := verifier
			if code.PKCEMethod == "S256" || code.PKCEMethod == "" {
				h := sha256.Sum256([]byte(verifier))
				calcule = base64.RawURLEncoding.EncodeToString(h[:])
			}
			if verifier == "" || calcule != code.PKCE {
				erreurOAuth(w, 400, "invalid_grant", "PKCE verification failed")
				return
			}
		}
		u, err := s.Service.Stockage.GetUtilisateurParSub(code.Sub)
		if err != nil || u == nil || !u.Enabled {
			erreurOAuth(w, 400, "invalid_grant", "User no longer exists or is disabled")
			return
		}
		jetons, err := s.Service.EmettreJetonsOptions(u, client, domaine.OptionsJetons{
			AvecRefresh: true, Scope: code.Scope, Nonce: code.Nonce})
		if err != nil {
			erreurOAuth(w, 500, "server_error", err.Error())
			return
		}
		reponseJetonsOAuth(w, jetons, code.Scope, true)
	case "refresh_token":
		jetons, err := s.Service.RafraichirOAuth(client, r.Form.Get("refresh_token"))
		if err != nil {
			erreurOAuth(w, 400, "invalid_grant", err.Error())
			return
		}
		reponseJetonsOAuth(w, jetons, "", true)
	case "client_credentials":
		if !fluxOAuthAutorise(client, "client_credentials") {
			erreurOAuth(w, 400, "unauthorized_client", "client_credentials is not allowed for this client")
			return
		}
		if client.SecretEnc == "" {
			erreurOAuth(w, 401, "invalid_client", "client_credentials requires a confidential client")
			return
		}
		scope, err := validerScopes(client, r.Form.Get("scope"))
		if err != nil {
			erreurOAuth(w, 400, "invalid_scope", err.Error())
			return
		}
		// Scopes resource servers uniquement (pas openid/profile...).
		for _, sc := range strings.Fields(scope) {
			if !contient(client.AllowedOAuthScopes, sc) {
				erreurOAuth(w, 400, "invalid_scope", "client_credentials scope must be a resource server scope: "+sc)
				return
			}
		}
		machine := &domaine.Utilisateur{Sub: client.ID, PoolID: pool.ID,
			Username: client.ID, Attributes: map[string]string{}}
		jetons, err := s.Service.EmettreJetonsOptions(machine, client, domaine.OptionsJetons{
			Scope: scope, SansIDToken: true, SubAccess: client.ID})
		if err != nil {
			erreurOAuth(w, 500, "server_error", err.Error())
			return
		}
		reponseJetonsOAuth(w, jetons, scope, false)
	default:
		erreurOAuth(w, 400, "unsupported_grant_type", "grant_type "+r.Form.Get("grant_type")+" is not supported")
	}
}

func (s *Serveur) userInfo(w http.ResponseWriter, r *http.Request) {
	entete := r.Header.Get("Authorization")
	token := strings.TrimPrefix(entete, "Bearer ")
	u, claims, err := s.Service.ValiderAccessToken(token)
	if err != nil {
		w.Header().Set("WWW-Authenticate", `Bearer error="invalid_token"`)
		erreurOAuth(w, 401, "invalid_token", "Access token is invalid or expired")
		return
	}
	scope, _ := claims["scope"].(string)
	reponse := map[string]any{"sub": u.Sub, "username": u.Username}
	if strings.Contains(scope, "profile") || strings.Contains(scope, "openid") {
		for _, nom := range []string{"name", "given_name", "family_name", "picture", "locale"} {
			if v := u.Attributes[nom]; v != "" {
				reponse[nom] = v
			}
		}
	}
	if strings.Contains(scope, "email") {
		if v := u.Attributes["email"]; v != "" {
			reponse["email"] = v
			reponse["email_verified"] = u.Attributes["email_verified"] == "true"
		}
	}
	if strings.Contains(scope, "phone") {
		if v := u.Attributes["phone_number"]; v != "" {
			reponse["phone_number"] = v
			reponse["phone_number_verified"] = u.Attributes["phone_number_verified"] == "true"
		}
	}
	for nom, v := range u.Attributes {
		if strings.HasPrefix(nom, "custom:") {
			reponse[nom] = v
		}
	}
	if len(u.Groups) > 0 {
		reponse["cognito:groups"] = u.Groups
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(reponse)
}

func (s *Serveur) logout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(cookieSessionHotee); err == nil {
		s.Service.SupprimerSessionHotee(cookie.Value)
	}
	http.SetCookie(w, &http.Cookie{Name: cookieSessionHotee, Value: "", Path: "/",
		HttpOnly: true, MaxAge: -1, Expires: time.Unix(0, 0)})
	q := r.URL.Query()
	client, pool := s.poolClient(q.Get("client_id"))
	logoutURI := q.Get("logout_uri")
	if logoutURI == "" {
		logoutURI = q.Get("post_logout_redirect_uri")
	}
	if client != nil && logoutURI != "" && contient(client.LogoutURLs, logoutURI) {
		cible, _ := url.Parse(logoutURI)
		if q.Get("state") != "" {
			params := cible.Query()
			params.Set("state", q.Get("state"))
			cible.RawQuery = params.Encode()
		}
		http.Redirect(w, r, cible.String(), http.StatusFound)
		return
	}
	s.pageHotee(w, pool, "Déconnexion", `<p>Vous êtes déconnecté.</p>`)
}

// --- IdP OIDC simulé intégré ---

func decouperIdP(chemin, prefixe string) (poolID, provider, reste string, ok bool) {
	parties := strings.SplitN(strings.TrimPrefix(chemin, prefixe), "/", 3)
	if len(parties) < 2 {
		return "", "", "", false
	}
	poolID, _ = url.PathUnescape(parties[0])
	provider, _ = url.PathUnescape(parties[1])
	if len(parties) == 3 {
		reste = "/" + parties[2]
	}
	return poolID, provider, reste, true
}

func (s *Serveur) routeIdP(w http.ResponseWriter, r *http.Request) {
	poolID, provider, reste, ok := decouperIdP(r.URL.Path, "/idp/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	idp, err := s.Service.DescribeIdentityProvider(poolID, provider)
	if err != nil || idp == nil {
		http.NotFound(w, r)
		return
	}
	base := s.endpoint() + "/idp/" + poolID + "/" + url.PathEscape(provider)
	switch reste {
	case "/.well-known/openid-configuration":
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]any{
			"issuer":                                s.Service.EmetteurIdP(poolID, provider),
			"authorization_endpoint":                base + "/authorize",
			"token_endpoint":                        base + "/token",
			"jwks_uri":                              base + "/jwks",
			"response_types_supported":              []string{"code"},
			"subject_types_supported":               []string{"public"},
			"id_token_signing_alg_values_supported": []string{"RS256"},
			"scopes_supported":                      []string{"openid", "profile", "email"},
		})
	case "/jwks":
		doc, err := s.Service.JWKS(poolID)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(doc)
	case "/authorize":
		if r.Method == http.MethodPost {
			s.postIdPAuthorize(w, r, poolID, idp)
			return
		}
		q := r.URL.Query()
		// Utilisateurs de test configurables : details["testUsers"] JSON
		// [{"sub":...,"email":...,"name":...}] affichés en boutons.
		corps := `<p>Fournisseur simulé local — choisissez ou saisissez une identité de test.</p>`
		if brut := idp.Details["testUsers"]; brut != "" {
			var utilisateurs []map[string]string
			if json.Unmarshal([]byte(brut), &utilisateurs) == nil {
				for _, tu := range utilisateurs {
					corps += `<form method="post" action="/idp/` + poolID + `/` + url.PathEscape(provider) + `/authorize">` +
						champCache("redirect_uri", q.Get("redirect_uri")) + champCache("state", q.Get("state")) +
						champCache("client_id", q.Get("client_id")) +
						champCache("sub", tu["sub"]) + champCache("email", tu["email"]) + champCache("name", tu["name"]) +
						`<button type="submit">` + html.EscapeString(tu["email"]) + `</button></form>`
				}
			}
		}
		corps += `<form method="post" action="/idp/` + poolID + `/` + url.PathEscape(provider) + `/authorize">` +
			champCache("redirect_uri", q.Get("redirect_uri")) + champCache("state", q.Get("state")) +
			champCache("client_id", q.Get("client_id")) +
			`<label>Subject (sub)<input name="sub" required></label>
<label>Email<input name="email" type="email"></label>
<label>Nom<input name="name"></label>
<button type="submit">Continuer (simulé)</button></form>`
		pool, _ := s.Service.Stockage.GetPool(poolID)
		s.pageHotee(w, pool, "Connexion "+provider+" (simulé)", corps)
	case "/token":
		s.postIdPToken(w, r, poolID, idp)
	default:
		http.NotFound(w, r)
	}
}

func (s *Serveur) postIdPAuthorize(w http.ResponseWriter, r *http.Request, poolID string, idp *domaine.IdentityProvider) {
	_ = r.ParseForm()
	claims := map[string]string{
		"sub": r.Form.Get("sub"), "email": r.Form.Get("email"),
		"name": r.Form.Get("name"), "email_verified": "true",
	}
	if claims["sub"] == "" {
		claims["sub"] = claims["email"]
	}
	code, err := s.Service.CreerCodeIdP(&domaine.CodeIdP{
		PoolID: poolID, Provider: idp.Name, Claims: claims,
		RedirectURI: r.Form.Get("redirect_uri")})
	if err != nil {
		erreurOAuth(w, 500, "server_error", err.Error())
		return
	}
	cible, _ := url.Parse(r.Form.Get("redirect_uri"))
	params := cible.Query()
	params.Set("code", code)
	if r.Form.Get("state") != "" {
		params.Set("state", r.Form.Get("state"))
	}
	cible.RawQuery = params.Encode()
	http.Redirect(w, r, cible.String(), http.StatusFound)
}

func (s *Serveur) postIdPToken(w http.ResponseWriter, r *http.Request, poolID string, idp *domaine.IdentityProvider) {
	_ = r.ParseForm()
	code, err := s.Service.ConsommerCodeIdP(r.Form.Get("code"))
	if err != nil || code.Provider != idp.Name {
		erreurOAuth(w, 400, "invalid_grant", "Invalid IdP code")
		return
	}
	maintenant := time.Now()
	claims := map[string]any{
		"iss": s.Service.EmetteurIdP(poolID, idp.Name),
		"aud": r.Form.Get("client_id"), "sub": code.Claims["sub"],
		"exp": maintenant.Add(time.Hour).Unix(), "iat": maintenant.Unix(),
		"email": code.Claims["email"], "name": code.Claims["name"],
		"email_verified": true,
	}
	idToken, err := s.Service.SignerJWTPool(poolID, claims)
	if err != nil {
		erreurOAuth(w, 500, "server_error", err.Error())
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{
		"access_token": idToken, "id_token": idToken,
		"token_type": "Bearer", "expires_in": 3600})
}

// idpReponse : retour de l'IdP simulé vers le flux OAuth du pool.
func (s *Serveur) idpReponse(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	brut, err := base64.RawURLEncoding.DecodeString(q.Get("state"))
	if err != nil {
		erreurOAuth(w, 400, "invalid_request", "Invalid state")
		return
	}
	oauth, _ := url.ParseQuery(string(brut))
	client, pool := s.poolClient(oauth.Get("client_id"))
	if client == nil {
		erreurOAuth(w, 400, "invalid_client", "Unknown client")
		return
	}
	provider := oauth.Get("identity_provider")
	idp, err := s.Service.DescribeIdentityProvider(pool.ID, provider)
	if err != nil || idp == nil {
		erreurOAuth(w, 400, "invalid_request", "Unknown identity provider")
		return
	}
	code, err := s.Service.ConsommerCodeIdP(q.Get("code"))
	if err != nil {
		erreurOAuth(w, 400, "invalid_grant", err.Error())
		return
	}
	u, err := s.Service.CreerOuLierFedera(pool, idp, code.Claims)
	if err != nil {
		erreurOAuth(w, 400, "access_denied", err.Error())
		return
	}
	s.poserSessionHotee(w, u)
	oauth.Del("identity_provider")
	http.Redirect(w, r, "/oauth2/authorize?"+oauth.Encode(), http.StatusFound)
}

// --- SAML simulé (assertion locale non signée, documenté) ---

func (s *Serveur) routeSAML(w http.ResponseWriter, r *http.Request) {
	poolID, provider, reste, ok := decouperIdP(r.URL.Path, "/saml/")
	if !ok {
		http.NotFound(w, r)
		return
	}
	idp, err := s.Service.DescribeIdentityProvider(poolID, provider)
	if err != nil || idp == nil {
		http.NotFound(w, r)
		return
	}
	base := s.endpoint() + "/saml/" + poolID + "/" + url.PathEscape(provider)
	switch reste {
	case "/metadata":
		w.Header().Set("Content-Type", "application/samlmetadata+xml")
		fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?>
<EntityDescriptor xmlns="urn:oasis:names:tc:SAML:2.0:metadata" entityID="%s">
  <IDPSSODescriptor protocolSupportEnumeration="urn:oasis:names:tc:SAML:2.0:protocol">
    <SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-Redirect" Location="%s/sso"/>
    <SingleSignOnService Binding="urn:oasis:names:tc:SAML:2.0:bindings:HTTP-POST" Location="%s/sso"/>
  </IDPSSODescriptor>
</EntityDescriptor>`, html.EscapeString(base), base, base)
	case "/sso":
		if r.Method == http.MethodPost {
			s.postSAMLSSO(w, r, poolID, idp)
			return
		}
		etat := r.URL.Query().Get("state")
		if etat == "" {
			etat = r.URL.Query().Get("RelayState")
		}
		corps := `<p>IdP SAML simulé local — assertion non signée (voir guide phase 4).</p>
<form method="post" action="/saml/` + poolID + `/` + url.PathEscape(provider) + `/sso">` +
			champCache("state", etat) +
			`<label>NameID<input name="nameId" required></label>
<label>Email<input name="email" type="email"></label>
<label>Nom<input name="name"></label>
<button type="submit">Continuer (simulé)</button></form>`
		pool, _ := s.Service.Stockage.GetPool(poolID)
		s.pageHotee(w, pool, "Connexion SAML "+provider+" (simulé)", corps)
	case "/acs":
		s.postSAMLACS(w, r, poolID, idp)
	default:
		http.NotFound(w, r)
	}
}

func (s *Serveur) postSAMLSSO(w http.ResponseWriter, r *http.Request, poolID string, idp *domaine.IdentityProvider) {
	_ = r.ParseForm()
	maintenant := time.Now().UTC().Format(time.RFC3339)
	assertion := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<samlp:Response xmlns:samlp="urn:oasis:names:tc:SAML:2.0:protocol" xmlns:saml="urn:oasis:names:tc:SAML:2.0:assertion" IssueInstant="%s">
<saml:Assertion IssueInstant="%s"><saml:Issuer>%s</saml:Issuer>
<saml:Subject><saml:NameID>%s</saml:NameID></saml:Subject>
<saml:AttributeStatement>
<saml:Attribute Name="email"><saml:AttributeValue>%s</saml:AttributeValue></saml:Attribute>
<saml:Attribute Name="name"><saml:AttributeValue>%s</saml:AttributeValue></saml:Attribute>
</saml:AttributeStatement></saml:Assertion></samlp:Response>`,
		maintenant, maintenant, html.EscapeString(s.endpoint()+"/saml/"+poolID+"/"+idp.Name),
		html.EscapeString(r.Form.Get("nameId")), html.EscapeString(r.Form.Get("email")),
		html.EscapeString(r.Form.Get("name")))
	encodee := base64.StdEncoding.EncodeToString([]byte(assertion))
	corps := `<form method="post" action="/saml/` + poolID + `/` + url.PathEscape(idp.Name) + `/acs">` +
		champCache("SAMLResponse", encodee) + champCache("RelayState", r.Form.Get("state")) +
		`<button type="submit">Envoyer l'assertion (simulée)</button></form>
<script>document.forms[0].submit()</script>`
	pool, _ := s.Service.Stockage.GetPool(poolID)
	s.pageHotee(w, pool, "SAML simulé", corps)
}

var (
	reNameID   = regexp.MustCompile(`(?s)<saml:NameID[^>]*>([^<]+)</saml:NameID>`)
	reAttribut = regexp.MustCompile(`(?s)<saml:Attribute Name="([^"]+)">\s*<saml:AttributeValue>([^<]*)</saml:AttributeValue>`)
)

func (s *Serveur) postSAMLACS(w http.ResponseWriter, r *http.Request, poolID string, idp *domaine.IdentityProvider) {
	_ = r.ParseForm()
	brut, err := base64.StdEncoding.DecodeString(r.Form.Get("SAMLResponse"))
	if err != nil {
		erreurOAuth(w, 400, "invalid_request", "Invalid SAMLResponse encoding")
		return
	}
	claims := map[string]string{"email_verified": "true"}
	if m := reNameID.FindSubmatch(brut); m != nil {
		claims["sub"] = html.UnescapeString(string(m[1]))
	}
	for _, m := range reAttribut.FindAllSubmatch(brut, -1) {
		claims[string(m[1])] = html.UnescapeString(string(m[2]))
	}
	pool, _ := s.Service.Stockage.GetPool(poolID)
	if pool == nil {
		http.NotFound(w, r)
		return
	}
	u, err := s.Service.CreerOuLierFedera(pool, idp, claims)
	if err != nil {
		erreurOAuth(w, 400, "access_denied", err.Error())
		return
	}
	s.poserSessionHotee(w, u)
	etat := r.Form.Get("RelayState")
	if brutEtat, err := base64.RawURLEncoding.DecodeString(etat); err == nil && len(brutEtat) > 0 {
		oauth, _ := url.ParseQuery(string(brutEtat))
		oauth.Del("identity_provider")
		if oauth.Get("client_id") != "" {
			http.Redirect(w, r, "/oauth2/authorize?"+oauth.Encode(), http.StatusFound)
			return
		}
	}
	s.pageHotee(w, pool, "SAML simulé", `<p>Connecté en tant que `+html.EscapeString(u.Username)+`.</p>`)
}
