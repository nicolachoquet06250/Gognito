package protocole

// Régressions revue PR #5 (6 findings Codex).

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"net/url"
	"strings"
	"testing"

	"github.com/nicolachoquet06250/Gognito/internal/domaine"
	"github.com/nicolachoquet06250/Gognito/internal/stockage"
)

// P1 : /login/challenge ne doit pas faire confiance au username soumis.
func TestRevuePR5ChallengeHoteUsernameUsurpe(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	clientID, secret := creerClientOAuth(t, env, "eu-west-3_Test", nil)
	httpClient := clientSansRedirection()
	base := env.serveur.URL
	// nicolas (TOTP actif) se connecte en hébergé -> challenge MFA.
	reponse, page := requete(t, httpClient, "POST", base+"/login", url.Values{
		"client_id": {clientID}, "username": {"nicolas@exemple.fr"}, "password": {"Owner!2026"}}, nil)
	if reponse.StatusCode != 200 || !strings.Contains(page, "SOFTWARE_TOKEN_MFA") {
		t.Fatalf("challenge hébergé attendu : %d %s", reponse.StatusCode, page)
	}
	debut := strings.Index(page, `name="session" value="`)
	session := page[debut+len(`name="session" value="`):]
	session = session[:strings.Index(session, `"`)]
	code, err := domaine.CodeTOTP("JBSWY3DPEHPK3PXPJBSWY3DPEHPK3PXP", env.horloge.Maintenant())
	if err != nil {
		t.Fatal(err)
	}
	// Username remplacé par celui de marie, code MFA de nicolas.
	reponse, _ = requete(t, httpClient, "POST", base+"/login/challenge", url.Values{
		"client_id": {clientID}, "username": {"marie@exemple.fr"},
		"challenge": {"SOFTWARE_TOKEN_MFA"}, "session": {session}, "code": {code}}, nil)
	if reponse.StatusCode != 302 || len(reponse.Cookies()) == 0 {
		t.Fatalf("login hébergé MFA : %d", reponse.StatusCode)
	}
	cookies := reponse.Cookies()
	// La session hébergée doit appartenir à nicolas, pas à marie.
	params := url.Values{"client_id": {clientID}, "response_type": {"code"},
		"redirect_uri": {"http://localhost:3000/callback"}, "scope": {"openid email"}}
	reponse, _ = requete(t, httpClient, "GET", base+"/oauth2/authorize?"+params.Encode(), nil, cookies)
	if reponse.StatusCode != 302 || !strings.HasPrefix(reponse.Header.Get("Location"), "http://localhost:3000/callback?") {
		t.Fatalf("authorize : %d %s", reponse.StatusCode, reponse.Header.Get("Location"))
	}
	retour, _ := url.Parse(reponse.Header.Get("Location"))
	reponse, corps := requete(t, httpClient, "POST", base+"/oauth2/token", url.Values{
		"grant_type": {"authorization_code"}, "code": {retour.Query().Get("code")},
		"redirect_uri": {"http://localhost:3000/callback"},
		"client_id":    {clientID}, "client_secret": {secret}}, nil)
	if reponse.StatusCode != 200 {
		t.Fatalf("token %d %s", reponse.StatusCode, corps)
	}
	var jetons map[string]any
	_ = json.Unmarshal([]byte(corps), &jetons)
	claims := decoderClaims(t, jetons["id_token"].(string))
	if claims["email"] != "nicolas@exemple.fr" {
		t.Fatalf("session hébergée usurpée : email=%v, attendu nicolas@exemple.fr", claims["email"])
	}
}

// P2 : PreAuthentication bloquant aussi via USER_SRP_AUTH.
func TestRevuePR5PreAuthWebhookSRP(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	poolID, clientID, _ := creerPoolClient(t, env, "app-preauth-srp", false)
	creerUtilisateurPhase4(t, env, poolID, "bloque@exemple.fr", "Definitif1")
	webhook := httptestNouveauWebhook(t, func(trigger string, doc map[string]any) (int, map[string]any) {
		if trigger == "PreAuthentication_Authentication" && doc["userName"] == "bloque@exemple.fr" {
			return 400, map[string]any{"error": "Connexion bloquée par le webhook"}
		}
		return 200, map[string]any{"response": map[string]any{}}
	})
	statut, corps := env.appel(t, "UpdateUserPool", map[string]any{
		"UserPoolId":   poolID,
		"LambdaConfig": map[string]string{"PreAuthentication": webhook}})
	if statut != 200 {
		t.Fatalf("UpdateUserPool %d %v", statut, corps)
	}
	statut, corps = srpLogin(t, env, clientID, poolID, "bloque@exemple.fr", "Definitif1", "")
	if statut != 400 || corps["AuthenticationResult"] != nil ||
		!strings.Contains(corps["message"].(string), "bloquée") {
		t.Fatalf("pre-auth SRP refus attendu : %d %v", statut, corps)
	}
}

// P2 : origine WebAuthn validée (autre port localhost refusé).
func TestRevuePR5WebAuthnOrigine(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	poolID, clientID, _ := creerPoolClient(t, env, "app-webauthn-origine", false)
	creerUtilisateurPhase4(t, env, poolID, "passkey@exemple.fr", "Definitif1")
	_, corps := env.appel(t, "InitiateAuth", map[string]any{
		"ClientId": clientID, "AuthFlow": "USER_PASSWORD_AUTH",
		"AuthParameters": map[string]string{"USERNAME": "passkey@exemple.fr", "PASSWORD": "Definitif1"}})
	access := corps["AuthenticationResult"].(map[string]any)["AccessToken"].(string)
	statut, corps := env.appel(t, "StartWebAuthnRegistration", map[string]any{"AccessToken": access})
	if statut != 200 {
		t.Fatalf("StartWebAuthnRegistration %d %v", statut, corps)
	}
	var options map[string]any
	_ = json.Unmarshal([]byte(corps["CredentialCreationOptions"].(string)), &options)
	challenge := options["challenge"].(string)
	clePrivee, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	x, y := make([]byte, 32), make([]byte, 32)
	clePrivee.PublicKey.X.FillBytes(x)
	clePrivee.PublicKey.Y.FillBytes(y)
	cose := cborValeur(map[any]any{1: 2, 3: -7, -1: 1, -2: x, -3: y})
	credID := []byte("credential-origine-1")
	rpHash := sha256.Sum256([]byte("localhost"))
	authData := append([]byte{}, rpHash[:]...)
	authData = append(authData, 0x45)
	compteur := make([]byte, 4)
	binary.BigEndian.PutUint32(compteur, 1)
	authData = append(authData, compteur...)
	authData = append(authData, make([]byte, 16)...)
	longueur := make([]byte, 2)
	binary.BigEndian.PutUint16(longueur, uint16(len(credID)))
	authData = append(authData, longueur...)
	authData = append(authData, credID...)
	authData = append(authData, cose...)
	attestation := cborValeur(map[any]any{
		"fmt": "none", "attStmt": map[any]any{}, "authData": authData})
	credential := func(origine string) string {
		clientData, _ := json.Marshal(map[string]any{
			"type": "webauthn.create", "challenge": challenge, "origin": origine})
		brut, _ := json.Marshal(map[string]any{
			"id": base64.RawURLEncoding.EncodeToString(credID), "type": "public-key",
			"response": map[string]any{
				"clientDataJSON":    base64.RawURLEncoding.EncodeToString(clientData),
				"attestationObject": base64.RawURLEncoding.EncodeToString(attestation)}})
		return string(brut)
	}
	// Même RP ID (localhost), autre port : refusé.
	statut, corps = env.appel(t, "CompleteWebAuthnRegistration", map[string]any{
		"AccessToken": access, "Credential": credential("http://localhost:3000")})
	if statut != 400 || !strings.Contains(corps["message"].(string), "origin") {
		t.Fatalf("origine étrangère acceptée : %d %v", statut, corps)
	}
	// Origine de l'endpoint : acceptée.
	statut, corps = env.appel(t, "CompleteWebAuthnRegistration", map[string]any{
		"AccessToken": access, "Credential": credential("http://localhost:9229")})
	if statut != 200 {
		t.Fatalf("origine de confiance refusée : %d %v", statut, corps)
	}
}

func loginIdToken(t *testing.T, env *environnement, clientID, email, motDePasse string) string {
	t.Helper()
	statut, corps := env.appel(t, "InitiateAuth", map[string]any{
		"ClientId": clientID, "AuthFlow": "USER_PASSWORD_AUTH",
		"AuthParameters": map[string]string{"USERNAME": email, "PASSWORD": motDePasse}})
	if statut != 200 {
		t.Fatalf("login %d %v", statut, corps)
	}
	return corps["AuthenticationResult"].(map[string]any)["IdToken"].(string)
}

// P2 : pas de token/credentials authentifiés sans preuve de login.
func TestRevuePR5IdentitySansLogins(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	poolID, clientID, _ := creerPoolClient(t, env, "app-identity-sans-logins", false)
	creerUtilisateurPhase4(t, env, poolID, "admin@exemple.fr", "Definitif1")
	idToken := loginIdToken(t, env, clientID, "admin@exemple.fr", "Definitif1")
	issuer := "http://localhost:9229/" + poolID
	statut, corps := env.appel(t, "CreateIdentityPool", map[string]any{
		"IdentityPoolName": "sans-logins", "AllowUnauthenticatedIdentities": false,
		"CognitoIdentityProviders": []map[string]any{{"ProviderName": issuer, "ClientId": clientID}}})
	if statut != 200 {
		t.Fatalf("CreateIdentityPool %d %v", statut, corps)
	}
	identityPoolID := corps["IdentityPoolId"].(string)
	statut, corps = env.appel(t, "GetId", map[string]any{
		"IdentityPoolId": identityPoolID, "Logins": map[string]string{issuer: idToken}})
	if statut != 200 {
		t.Fatalf("GetId %d %v", statut, corps)
	}
	identityID := corps["IdentityId"].(string)
	// IdentityId seul : refusé pour token et credentials.
	statut, corps = env.appel(t, "GetOpenIdToken", map[string]any{"IdentityId": identityID})
	if statut != 400 {
		t.Fatalf("GetOpenIdToken sans Logins accepté : %d %v", statut, corps)
	}
	statut, corps = env.appel(t, "GetCredentialsForIdentity", map[string]any{"IdentityId": identityID})
	if statut != 400 {
		t.Fatalf("GetCredentialsForIdentity sans Logins accepté : %d %v", statut, corps)
	}
	// Avec preuve de login : accepté.
	statut, corps = env.appel(t, "GetCredentialsForIdentity", map[string]any{
		"IdentityId": identityID, "Logins": map[string]string{issuer: idToken}})
	if statut != 200 {
		t.Fatalf("GetCredentialsForIdentity avec Logins %d %v", statut, corps)
	}
}

// P2 : audience client du fournisseur identity pool enforced.
func TestRevuePR5IdentityAudienceClient(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	poolID, clientID, _ := creerPoolClient(t, env, "app-identity-audience", false)
	creerUtilisateurPhase4(t, env, poolID, "admin@exemple.fr", "Definitif1")
	// Deuxième client du même pool.
	statut, corps := env.appel(t, "CreateUserPoolClient", map[string]any{
		"UserPoolId": poolID, "ClientName": "autre-client"})
	if statut != 200 {
		t.Fatalf("CreateUserPoolClient %d %v", statut, corps)
	}
	autreClient := corps["UserPoolClient"].(map[string]any)["ClientId"].(string)
	tokenAutre := loginIdToken(t, env, autreClient, "admin@exemple.fr", "Definitif1")
	issuer := "http://localhost:9229/" + poolID
	statut, corps = env.appel(t, "CreateIdentityPool", map[string]any{
		"IdentityPoolName": "audience", "AllowUnauthenticatedIdentities": false,
		"CognitoIdentityProviders": []map[string]any{{"ProviderName": issuer, "ClientId": clientID}}})
	if statut != 200 {
		t.Fatalf("CreateIdentityPool %d %v", statut, corps)
	}
	identityPoolID := corps["IdentityPoolId"].(string)
	// Token émis pour l'autre client : refusé malgré le même pool/issuer.
	statut, corps = env.appel(t, "GetId", map[string]any{
		"IdentityPoolId": identityPoolID, "Logins": map[string]string{issuer: tokenAutre}})
	if statut != 400 || !strings.Contains(corps["message"].(string), "audience") {
		t.Fatalf("audience étrangère acceptée : %d %v", statut, corps)
	}
	// Token du client configuré : accepté.
	tokenOK := loginIdToken(t, env, clientID, "admin@exemple.fr", "Definitif1")
	statut, corps = env.appel(t, "GetId", map[string]any{
		"IdentityPoolId": identityPoolID, "Logins": map[string]string{issuer: tokenOK}})
	if statut != 200 {
		t.Fatalf("GetId audience configurée %d %v", statut, corps)
	}
}

// P2 : consentement OAuth honoré dès la première approbation.
func TestRevuePR5ConsentementPremiereApprobation(t *testing.T) {
	env := nouvelEnvironnement(t, stockage.NouvelleMemoire())
	poolID, _, _ := creerPoolClient(t, env, "app-consentement", false)
	clientID, _ := creerClientOAuth(t, env, poolID, map[string]any{"OAuthConsentement": true})
	creerUtilisateurPhase4(t, env, poolID, "lea@exemple.fr", "Definitif1")
	httpClient := clientSansRedirection()
	base := env.serveur.URL
	reponse, _ := requete(t, httpClient, "POST", base+"/login", url.Values{
		"client_id": {clientID}, "username": {"lea@exemple.fr"}, "password": {"Definitif1"}}, nil)
	if reponse.StatusCode != 302 || len(reponse.Cookies()) == 0 {
		t.Fatalf("login hébergé : %d", reponse.StatusCode)
	}
	cookies := reponse.Cookies() // session hébergée, aucun cookie de consentement
	params := url.Values{"client_id": {clientID}, "response_type": {"code"},
		"redirect_uri": {"http://localhost:3000/callback"}, "scope": {"openid email"},
		"state": {"etat-consentement"}}
	reponse, page := requete(t, httpClient, "GET", base+"/oauth2/authorize?"+params.Encode(), nil, cookies)
	if reponse.StatusCode != 200 || !strings.Contains(page, "Consentement") {
		t.Fatalf("page de consentement attendue : %d %s", reponse.StatusCode, page)
	}
	form := url.Values{}
	for cle, valeurs := range params {
		form[cle] = valeurs
	}
	form.Set("decision", "allow")
	reponse, page = requete(t, httpClient, "POST", base+"/oauth2/authorize", form, cookies)
	if reponse.StatusCode != 302 ||
		!strings.HasPrefix(reponse.Header.Get("Location"), "http://localhost:3000/callback?") ||
		!strings.Contains(reponse.Header.Get("Location"), "code=") {
		t.Fatalf("première approbation non honorée : %d %s %s",
			reponse.StatusCode, reponse.Header.Get("Location"), page)
	}
}
