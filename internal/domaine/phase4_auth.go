package domaine

// Phase 4 — USER_AUTH passwordless (OTP email/SMS), CUSTOM_AUTH par
// webhooks Define/Create/Verify, préférences de facteurs, connexion
// hébergée côté serveur (sans SecretHash, le serveur est l'appelant).

import (
	"encoding/json"
	"strings"
)

// FacteursDisponibles liste les facteurs USER_AUTH enrôlés.
func (s *Service) FacteursDisponibles(u *Utilisateur) []string {
	var facteurs []string
	if u.PasswordHash != "" {
		facteurs = append(facteurs, "PASSWORD")
	}
	if u.Attributes["email"] != "" {
		facteurs = append(facteurs, "EMAIL_OTP")
	}
	if u.Attributes["phone_number"] != "" {
		facteurs = append(facteurs, "SMS_OTP")
	}
	if creds, _ := s.ListWebAuthnCredentials(u); len(creds) > 0 {
		facteurs = append(facteurs, "WEB_AUTHN")
	}
	return facteurs
}

// GetUserAuthFactors : facteurs enrôlés + préférence (phase 4).
func (s *Service) GetUserAuthFactors(accessToken string) (*Utilisateur, []string, error) {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return nil, nil, err
	}
	facteurs := s.FacteursDisponibles(u)
	if u.TOTPVerified {
		facteurs = append(facteurs, "SOFTWARE_TOKEN_MFA")
	}
	if u.SMSEnabled {
		facteurs = append(facteurs, "SMS_MFA")
	}
	return u, facteurs, nil
}

// SetFacteurPrefere enregistre la préférence USER_AUTH de l'utilisateur.
func (s *Service) SetFacteurPrefere(accessToken, facteur string) error {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return err
	}
	facteur = strings.ToUpper(strings.TrimSpace(facteur))
	disponibles := s.FacteursDisponibles(u)
	for _, f := range disponibles {
		if f == facteur {
			u.FacteurPrefere = facteur
			u.UpdatedAt = s.Horloge.Maintenant()
			return s.Stockage.PutUtilisateur(u)
		}
	}
	return ErrInvalidParam("Factor " + facteur + " is not enrolled for this user")
}

func (s *Service) utilisateurPourAuth(pool *Pool, client *Client, username string) (*Utilisateur, error) {
	u, err := s.resoudreIdentifiant(pool, username)
	if err != nil {
		return nil, err
	}
	if u == nil {
		if preventEnumeration(client, pool) {
			return nil, ErrNotAuthorized("Incorrect username or password.")
		}
		return nil, ErrUserNotFound()
	}
	if !u.Enabled {
		return nil, ErrNotAuthorized("User is disabled.")
	}
	if u.Status == "UNCONFIRMED" {
		return nil, Err("UserNotConfirmedException", "User is not confirmed.")
	}
	if u.Status == "RESET_REQUIRED" {
		return nil, Err("PasswordResetRequiredException", "Password reset required for the user")
	}
	return u, nil
}

// demarrerUSERAuth : SELECT_CHALLENGE ou facteur préféré directement.
func (s *Service) demarrerUSERAuth(client *Client, pool *Pool, params map[string]string) (*ResultatAuth, error) {
	if !fluxAutorise(client, "ALLOW_USER_AUTH") {
		return nil, ErrInvalidParam("USER_AUTH flow not enabled for this client")
	}
	username := NormaliserUsername(params["USERNAME"])
	u, err := s.utilisateurPourAuth(pool, client, username)
	if err != nil {
		return nil, err
	}
	disponibles := s.FacteursDisponibles(u)
	if len(disponibles) == 0 {
		return nil, ErrInvalidParam("No authentication factor available for this user")
	}
	prefere := strings.ToUpper(params["PREFERRED_CHALLENGE"])
	if prefere == "" {
		prefere = u.FacteurPrefere
	}
	if prefere != "" {
		for _, f := range disponibles {
			if f == prefere {
				return s.demarrerFacteur(u, client, pool, prefere)
			}
		}
		if params["PREFERRED_CHALLENGE"] != "" {
			return nil, ErrInvalidParam("Preferred challenge " + prefere + " is not available for this user")
		}
	}
	session, err := s.creerSession(u, client, "SELECT_CHALLENGE")
	if err != nil {
		return nil, err
	}
	brut, _ := json.Marshal(disponibles)
	return &ResultatAuth{Challenge: "SELECT_CHALLENGE", Session: session,
		Parametres: map[string]string{
			"AVAILABLE_CHALLENGES": string(brut), "USER_ID_FOR_SRP": u.Username}}, nil
}

func (s *Service) demarrerFacteur(u *Utilisateur, client *Client, pool *Pool, facteur string) (*ResultatAuth, error) {
	switch facteur {
	case "EMAIL_OTP", "SMS_OTP":
		typ, medium, destination := "email-otp", "EMAIL", u.Attributes["email"]
		if facteur == "SMS_OTP" {
			typ, medium, destination = "sms-otp", "SMS", u.Attributes["phone_number"]
		}
		if _, err := s.EmettreCode(u, typ); err != nil {
			return nil, err
		}
		session, err := s.creerSession(u, client, facteur)
		if err != nil {
			return nil, err
		}
		return &ResultatAuth{Challenge: facteur, Session: session,
			Parametres: map[string]string{
				"CODE_DELIVERY_DELIVERY_MEDIUM": medium,
				"CODE_DELIVERY_DESTINATION":     destination,
				"USER_ID_FOR_SRP":               u.Username}}, nil
	case "PASSWORD":
		session, err := s.creerSession(u, client, "PASSWORD")
		if err != nil {
			return nil, err
		}
		return &ResultatAuth{Challenge: "PASSWORD", Session: session,
			Parametres: map[string]string{"USER_ID_FOR_SRP": u.Username}}, nil
	case "WEB_AUTHN":
		return s.demarrerAssertionWebAuthn(u, client, pool)
	}
	return nil, ErrInvalidParam("Unsupported factor: " + facteur)
}

// --- CUSTOM_AUTH par webhooks ---

type etapeCustom struct {
	ChallengeName     string `json:"challengeName"`
	ChallengeResult   bool   `json:"challengeResult"`
	ChallengeMetadata string `json:"challengeMetadata,omitempty"`
}

func (s *Service) demarrerCustomAuth(client *Client, pool *Pool, params map[string]string) (*ResultatAuth, error) {
	if !fluxAutorise(client, "ALLOW_CUSTOM_AUTH") {
		return nil, ErrInvalidParam("CUSTOM_AUTH flow not enabled for this client")
	}
	if WebhookConfigure(pool, "define-auth-challenge") == "" {
		return nil, ErrInvalidParam("CUSTOM_AUTH requires define/create/verify auth challenge webhooks on the pool")
	}
	username := NormaliserUsername(params["USERNAME"])
	u, err := s.utilisateurPourAuth(pool, client, username)
	if err != nil {
		return nil, err
	}
	if err := s.webhookPreAuth(pool, client.ID, u); err != nil {
		return nil, err
	}
	return s.etapeCustom(u, client, pool, nil, 0)
}

// etapeCustom appelle Define puis Create si un challenge est demandé.
func (s *Service) etapeCustom(u *Utilisateur, client *Client, pool *Pool, historique []etapeCustom, rounds int) (*ResultatAuth, error) {
	if rounds > 5 {
		return nil, ErrNotAuthorized("Custom authentication failed: too many challenge rounds")
	}
	sessionAny := make([]any, 0, len(historique))
	for _, e := range historique {
		sessionAny = append(sessionAny, map[string]any{
			"challengeName": e.ChallengeName, "challengeResult": e.ChallengeResult,
			"challengeMetadata": e.ChallengeMetadata})
	}
	resp, err := s.appelerWebhook(pool, "define-auth-challenge", "DefineAuthChallenge_Authentication",
		u.Username, client.ID, map[string]any{
			"userAttributes": attributsAny(u), "session": sessionAny, "clientMetadata": map[string]any{}})
	if err != nil {
		return nil, err
	}
	if resp == nil {
		return nil, ErrInvalidParam("DefineAuthChallenge webhook not configured")
	}
	if resp["failAuthentication"] == true {
		return nil, ErrNotAuthorized("Custom authentication failed")
	}
	if resp["issueTokens"] == true {
		return s.emettreApresAuth(u, client, pool, "")
	}
	nom, _ := resp["challengeName"].(string)
	if nom == "" {
		nom = "CUSTOM_CHALLENGE"
	}
	if nom != "CUSTOM_CHALLENGE" {
		return nil, ErrInvalidParam("Unsupported custom challengeName: " + nom)
	}
	creation, err := s.appelerWebhook(pool, "create-auth-challenge", "CreateAuthChallenge_Authentication",
		u.Username, client.ID, map[string]any{
			"userAttributes": attributsAny(u), "challengeName": nom, "session": sessionAny,
			"clientMetadata": map[string]any{}})
	if err != nil {
		return nil, err
	}
	publiques := map[string]string{"USER_ID_FOR_SRP": u.Username}
	privees := map[string]any{}
	metadata := ""
	if creation != nil {
		if pub, ok := creation["publicChallengeParameters"].(map[string]any); ok {
			for k, v := range pub {
				if chaine, ok := v.(string); ok {
					publiques[k] = chaine
				}
			}
		}
		if priv, ok := creation["privateChallengeParameters"].(map[string]any); ok {
			privees = priv
		}
		metadata, _ = creation["challengeMetadata"].(string)
	}
	historiqueBrut, _ := json.Marshal(historique)
	priveesBrut, _ := json.Marshal(privees)
	session, err := s.creerSessionEtat(u, client, "CUSTOM_CHALLENGE", map[string]string{
		"history": string(historiqueBrut), "private": string(priveesBrut),
		"metadata": metadata}, rounds)
	if err != nil {
		return nil, err
	}
	return &ResultatAuth{Challenge: "CUSTOM_CHALLENGE", Session: session, Parametres: publiques}, nil
}

func (s *Service) repondreCustom(sess *SessionChallenge, u *Utilisateur, client *Client, pool *Pool, reponses map[string]string) (*ResultatAuth, error) {
	var privees map[string]any
	_ = json.Unmarshal([]byte(sess.Etat["private"]), &privees)
	if privees == nil {
		privees = map[string]any{}
	}
	resp, err := s.appelerWebhook(pool, "verify-auth-challenge", "VerifyAuthChallengeResponse_Authentication",
		u.Username, client.ID, map[string]any{
			"userAttributes": attributsAny(u), "privateChallengeParameters": privees,
			"challengeAnswer": reponses["ANSWER"], "clientMetadata": map[string]any{}})
	if err != nil {
		return nil, err
	}
	correct := resp != nil && resp["answerCorrect"] == true
	var historique []etapeCustom
	_ = json.Unmarshal([]byte(sess.Etat["history"]), &historique)
	historique = append(historique, etapeCustom{
		ChallengeName: "CUSTOM_CHALLENGE", ChallengeResult: correct,
		ChallengeMetadata: sess.Etat["metadata"]})
	_ = s.Stockage.DeleteSession(sess.Hash)
	return s.etapeCustom(u, client, pool, historique, sess.Rounds+1)
}

// --- Connexion hébergée (Hosted UI côté serveur) ---

// ConnexionHotee authentifie sans SecretHash : l'appelant est le serveur
// hébergé lui-même, pas le client OAuth.
func (s *Service) ConnexionHotee(clientID, username, motDePasse string) (*ResultatAuth, *Utilisateur, error) {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return nil, nil, err
	}
	res, err := s.initiateAuthInterne(client, pool, "USER_PASSWORD_AUTH",
		map[string]string{"USERNAME": username, "PASSWORD": motDePasse}, false, "ALLOW_USER_PASSWORD_AUTH")
	if err != nil {
		return nil, nil, err
	}
	u, _ := s.resoudreIdentifiant(pool, NormaliserUsername(username))
	return res, u, nil
}

func (s *Service) RepondreHotee(clientID, challenge, session string, reponses map[string]string) (*ResultatAuth, *Utilisateur, error) {
	// L'utilisateur de la session hébergée est celui lié au challenge
	// validé (sess.Sub), jamais le username soumis dans le formulaire :
	// sinon un attaquant authentifié pourrait usurper un autre compte
	// du pool en changeant le champ username (revue PR #5, P1).
	// Capturé avant respondToAuthChallenge, qui consomme la session.
	var u *Utilisateur
	if sess, err := s.Stockage.GetSession(HashSHA256(session)); err == nil && sess != nil {
		u, _ = s.Stockage.GetUtilisateurParSub(sess.Sub)
	}
	res, err := s.respondToAuthChallenge(clientID, challenge, session, reponses, false)
	if err != nil {
		return nil, nil, err
	}
	if u == nil {
		return nil, nil, ErrNotAuthorized("Invalid session for the user, session is expired.")
	}
	// Recharger l'état à jour (statut, MFA) de ce même utilisateur.
	if frais, err := s.Stockage.GetUtilisateurParSub(u.Sub); err == nil && frais != nil {
		u = frais
	}
	return res, u, nil
}

// VerifierSecretClient contrôle le secret d'un client confidentiel OAuth.
func (s *Service) VerifierSecretClient(client *Client, secret string) error {
	if client.SecretEnc == "" {
		return nil
	}
	attendu, err := s.Chiffreur.Dechiffrer(client.SecretEnc)
	if err != nil {
		return err
	}
	if secret == "" || !comparaisonConstante(secret, attendu) {
		return ErrNotAuthorized("Invalid client secret")
	}
	return nil
}

func comparaisonConstante(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	diff := 0
	for i := range a {
		diff |= int(a[i] ^ b[i])
	}
	return diff == 0
}

// RafraichirOAuth : grant refresh_token de /oauth2/token, rotation si
// le client l'active, scope d'origine préservé.
func (s *Service) RafraichirOAuth(client *Client, refresh string) (*Jetons, error) {
	enreg, err := s.Stockage.GetRefresh(HashSHA256(refresh))
	if err != nil {
		return nil, err
	}
	if enreg == nil || enreg.Revoked || s.Horloge.Maintenant().After(enreg.ExpiresAt) ||
		enreg.ClientID != client.ID {
		return nil, ErrInvalidParam("Invalid refresh token")
	}
	u, err := s.Stockage.GetUtilisateurParSub(enreg.Sub)
	if err != nil || u == nil || !u.Enabled {
		return nil, ErrInvalidParam("Invalid refresh token")
	}
	avecRefresh := false
	if client.RefreshTokenRotation {
		enreg.Revoked = true
		_ = s.Stockage.PutRefresh(enreg)
		avecRefresh = true
	}
	return s.EmettreJetonsOptions(u, client, OptionsJetons{
		AvecRefresh: avecRefresh, Scope: enreg.Scope})
}
