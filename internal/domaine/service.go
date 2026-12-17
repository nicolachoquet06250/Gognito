package domaine

import (
	"encoding/base64"
	"fmt"
	"sort"
	"strings"
	"time"
)

// LivraisonCode est appelée à chaque émission de code local (logs/SMTP/UI).
type LivraisonCode struct {
	PoolID, Username, Type, Code, Destination string
	ExpiresAt                                 time.Time
}

type Service struct {
	Stockage  Stockage
	Horloge   Horloge
	Alea      Alea
	Chiffreur *Chiffreur
	Endpoint  string // base publique locale, ex. http://localhost:9229
	Argon     ParamsArgon

	CodeConfirmationTTL time.Duration // défaut 24 h
	CodeResetTTL        time.Duration // défaut 1 h
	SessionTTL          time.Duration // défaut 3 min
	MaxTentativesCode   int           // défaut 5
	MaxEchecsConnexion  int           // défaut 10, 0 = désactivé
	DureeVerrouillage   time.Duration // défaut 5 min
	LivrerCode          func(LivraisonCode)
}

func (s *Service) appliquerDefauts() {
	if s.CodeConfirmationTTL == 0 {
		s.CodeConfirmationTTL = 24 * time.Hour
	}
	if s.CodeResetTTL == 0 {
		s.CodeResetTTL = time.Hour
	}
	if s.SessionTTL == 0 {
		s.SessionTTL = 3 * time.Minute
	}
	if s.MaxTentativesCode == 0 {
		s.MaxTentativesCode = 5
	}
	if s.DureeVerrouillage == 0 {
		s.DureeVerrouillage = 5 * time.Minute
	}
	if s.Argon.Temps == 0 {
		s.Argon = ParamsArgonDefaut()
	}
}

func (s *Service) identifiant(octets int) (string, error) {
	brut := make([]byte, octets)
	if err := s.Alea.Remplir(brut); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(brut), nil
}

func (s *Service) uuid() (string, error) {
	brut := make([]byte, 16)
	if err := s.Alea.Remplir(brut); err != nil {
		return "", err
	}
	brut[6] = (brut[6] & 0x0f) | 0x40
	brut[8] = (brut[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", brut[0:4], brut[4:6], brut[6:8], brut[8:10], brut[10:16]), nil
}

func (s *Service) jetonOpaque() (string, error) { return s.identifiant(32) }

func NormaliserUsername(u string) string { return strings.ToLower(strings.TrimSpace(u)) }

// ClientEtPool résout un clientId, erreur AWS si inconnu.
func (s *Service) ClientEtPool(clientID string) (*Client, *Pool, error) {
	if clientID == "" {
		return nil, nil, ErrInvalidParam("ClientId is required")
	}
	client, err := s.Stockage.GetClient(clientID)
	if err != nil {
		return nil, nil, err
	}
	if client == nil {
		return nil, nil, Err("ResourceNotFoundException", "User pool client "+clientID+" does not exist.")
	}
	pool, err := s.Stockage.GetPool(client.PoolID)
	if err != nil || pool == nil {
		return nil, nil, Err("ResourceNotFoundException", "User pool does not exist.")
	}
	return client, pool, nil
}

// VerifierSecretHash si le client a un secret (EX-01-5).
func (s *Service) VerifierSecretHash(client *Client, username, fourni string) error {
	if client.SecretEnc == "" {
		return nil
	}
	secret, err := s.Chiffreur.Dechiffrer(client.SecretEnc)
	if err != nil {
		return err
	}
	if fourni == "" || !SecretHashValide(secret, username, client.ID, fourni) {
		return ErrNotAuthorized("Unable to verify secret hash for client " + client.ID)
	}
	return nil
}

func (s *Service) utilisateur(poolID, username string) (*Utilisateur, error) {
	pool, err := s.Stockage.GetPool(poolID)
	if err != nil {
		return nil, err
	}
	if pool == nil {
		return nil, ErrUserNotFound()
	}
	u, err := s.resoudreIdentifiant(pool, username)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, ErrUserNotFound()
	}
	return u, nil
}

// EmettreCode génère, stocke haché et livre un code à 6 chiffres.
func (s *Service) EmettreCode(u *Utilisateur, typ string) (map[string]any, error) {
	s.appliquerDefauts()
	brut := make([]byte, 4)
	if err := s.Alea.Remplir(brut); err != nil {
		return nil, err
	}
	n := (uint32(brut[0])<<24 | uint32(brut[1])<<16 | uint32(brut[2])<<8 | uint32(brut[3])) % 1_000_000
	code := fmt.Sprintf("%06d", n)
	ttl := s.CodeConfirmationTTL
	if typ == "reset" || typ == "sms" || strings.HasPrefix(typ, "verify:") {
		ttl = s.CodeResetTTL
	}
	maintenant := s.Horloge.Maintenant()
	enreg := &Code{PoolID: u.PoolID, Username: u.Username, Type: typ,
		Hash:      HashSHA256(u.PoolID + "|" + u.Username + "|" + typ + "|" + code),
		ExpiresAt: maintenant.Add(ttl), CreatedAt: maintenant}
	if err := s.Stockage.PutCode(enreg); err != nil {
		return nil, err
	}
	attribut, medium := "email", "EMAIL"
	if typ == "sms" || typ == "verify:phone_number" {
		attribut, medium = "phone_number", "SMS"
	}
	destination := u.Attributes[attribut]
	if destination == "" {
		destination = u.Username
	}
	if s.LivrerCode != nil {
		s.LivrerCode(LivraisonCode{PoolID: u.PoolID, Username: u.Username, Type: typ,
			Code: code, Destination: destination, ExpiresAt: enreg.ExpiresAt})
	}
	return map[string]any{
		"Destination": destination, "DeliveryMedium": medium, "AttributeName": attribut,
	}, nil
}

// VerifierCode contrôle un code, le consomme au succès.
func (s *Service) VerifierCode(u *Utilisateur, typ, code string) error {
	s.appliquerDefauts()
	enreg, err := s.Stockage.GetCode(u.PoolID, u.Username, typ)
	if err != nil {
		return err
	}
	if enreg == nil {
		return ErrCodeMismatch()
	}
	if s.Horloge.Maintenant().After(enreg.ExpiresAt) {
		_ = s.Stockage.DeleteCode(u.PoolID, u.Username, typ)
		return ErrExpiredCode()
	}
	attendu := HashSHA256(u.PoolID + "|" + u.Username + "|" + typ + "|" + code)
	if attendu != enreg.Hash {
		enreg.Attempts++
		if enreg.Attempts >= s.MaxTentativesCode {
			_ = s.Stockage.DeleteCode(u.PoolID, u.Username, typ)
			return ErrLimitExceeded()
		}
		_ = s.Stockage.PutCode(enreg)
		return ErrCodeMismatch()
	}
	return s.Stockage.DeleteCode(u.PoolID, u.Username, typ)
}

// --- Inscription et compte ---

type Inscription struct {
	Sub       string
	Confirmed bool
	Livraison map[string]any
}

func (s *Service) SignUp(clientID, secretHash, username, motDePasse string, attributs map[string]string) (*Inscription, error) {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return nil, err
	}
	username = NormaliserUsername(username)
	if username == "" || motDePasse == "" {
		return nil, ErrInvalidParam("Username and Password are required")
	}
	if err := s.VerifierSecretHash(client, username, secretHash); err != nil {
		return nil, err
	}
	if err := ValiderPolitique(pool.PasswordPolicy, motDePasse); err != nil {
		return nil, err
	}
	for _, requis := range pool.RequiredAttributes {
		if attributs[requis] == "" {
			return nil, ErrInvalidParam("Missing required attribute: " + requis)
		}
	}
	if err := ValiderAttributs(pool, attributs, nil); err != nil {
		return nil, err
	}
	existant, err := s.resoudreIdentifiant(pool, username)
	if err != nil {
		return nil, err
	}
	if existant != nil {
		if preventEnumeration(client, pool) {
			// Réponse indistinguable d'une inscription réussie, aucun
			// code émis et aucun compte modifié (phase 3).
			fauxSub, _ := s.uuid()
			return &Inscription{Sub: fauxSub, Confirmed: false, Livraison: map[string]any{
				"Destination": username, "DeliveryMedium": "EMAIL", "AttributeName": "email"}}, nil
		}
		return nil, Err("UsernameExistsException", "User already exists")
	}
	sub, err := s.uuid()
	if err != nil {
		return nil, err
	}
	if attributs == nil {
		attributs = map[string]string{}
	}
	if attributs["email"] == "" && strings.Contains(username, "@") {
		attributs["email"] = username
	}
	attributs["sub"] = sub
	maintenant := s.Horloge.Maintenant()
	u := &Utilisateur{Sub: sub, PoolID: pool.ID, Username: username, Status: "UNCONFIRMED",
		Enabled: true, Attributes: attributs, CreatedAt: maintenant, UpdatedAt: maintenant}
	if err := s.definirMotDePasse(u, motDePasse); err != nil {
		return nil, err
	}
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return nil, err
	}
	livraison, err := s.EmettreCode(u, "confirmation")
	if err != nil {
		return nil, err
	}
	return &Inscription{Sub: sub, Confirmed: false, Livraison: livraison}, nil
}

func (s *Service) argon() ParamsArgon {
	s.appliquerDefauts()
	return s.Argon
}

func (s *Service) ConfirmSignUp(clientID, secretHash, username, code string) error {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return err
	}
	username = NormaliserUsername(username)
	if err := s.VerifierSecretHash(client, username, secretHash); err != nil {
		return err
	}
	u, err := s.utilisateur(pool.ID, username)
	if err != nil {
		return err
	}
	if u.Status == "CONFIRMED" {
		return Err("NotAuthorizedException", "User cannot be confirmed. Current status is CONFIRMED")
	}
	if err := s.VerifierCode(u, "confirmation", code); err != nil {
		return err
	}
	u.Status = "CONFIRMED"
	if u.Attributes["email"] != "" {
		u.Attributes["email_verified"] = "true"
	}
	u.UpdatedAt = s.Horloge.Maintenant()
	return s.Stockage.PutUtilisateur(u)
}

func (s *Service) ResendConfirmationCode(clientID, secretHash, username string) (map[string]any, error) {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return nil, err
	}
	username = NormaliserUsername(username)
	if err := s.VerifierSecretHash(client, username, secretHash); err != nil {
		return nil, err
	}
	u, err := s.utilisateur(pool.ID, username)
	if err != nil {
		return nil, err
	}
	if u.Status == "CONFIRMED" {
		return nil, ErrInvalidParam("User is already confirmed.")
	}
	// Débit limité : un renvoi toutes les 30 s au plus.
	if existant, err := s.Stockage.GetCode(pool.ID, username, "confirmation"); err == nil && existant != nil {
		if s.Horloge.Maintenant().Sub(existant.CreatedAt) < 30*time.Second {
			return nil, ErrLimitExceeded()
		}
	}
	return s.EmettreCode(u, "confirmation")
}

func (s *Service) ForgotPassword(clientID, secretHash, username string) (map[string]any, error) {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return nil, err
	}
	username = NormaliserUsername(username)
	if err := s.VerifierSecretHash(client, username, secretHash); err != nil {
		return nil, err
	}
	u, err := s.resoudreIdentifiant(pool, username)
	if err != nil {
		return nil, err
	}
	if u == nil {
		if preventEnumeration(client, pool) {
			// Réponse indistinguable, aucun code émis.
			return map[string]any{"Destination": username, "DeliveryMedium": "EMAIL", "AttributeName": "email"}, nil
		}
		return nil, ErrUserNotFound()
	}
	if u.Status == "UNCONFIRMED" {
		return nil, ErrInvalidParam("Cannot reset password for the user as there is no registered/verified email or phone_number")
	}
	return s.EmettreCode(u, "reset")
}

func (s *Service) ConfirmForgotPassword(clientID, secretHash, username, code, nouveau string) error {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return err
	}
	username = NormaliserUsername(username)
	if err := s.VerifierSecretHash(client, username, secretHash); err != nil {
		return err
	}
	u, err := s.utilisateur(pool.ID, username)
	if err != nil {
		return err
	}
	if err := ValiderPolitique(pool.PasswordPolicy, nouveau); err != nil {
		return err
	}
	if err := s.VerifierCode(u, "reset", code); err != nil {
		return err
	}
	if err := s.definirMotDePasse(u, nouveau); err != nil {
		return err
	}
	if u.Status == "RESET_REQUIRED" {
		u.Status = "CONFIRMED"
	}
	u.FailedLogins = 0
	u.LockedUntil = time.Time{}
	u.UpdatedAt = s.Horloge.Maintenant()
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return err
	}
	return s.RevoquerTousRefresh(u.Sub)
}

func (s *Service) ChangePassword(accessToken, ancien, nouveau string) error {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return err
	}
	pool, err := s.Stockage.GetPool(u.PoolID)
	if err != nil || pool == nil {
		return ErrUserNotFound()
	}
	if !VerifierMotDePasse(ancien, u.PasswordHash) {
		return ErrNotAuthorized("Incorrect username or password.")
	}
	if err := ValiderPolitique(pool.PasswordPolicy, nouveau); err != nil {
		return err
	}
	if err := s.definirMotDePasse(u, nouveau); err != nil {
		return err
	}
	u.UpdatedAt = s.Horloge.Maintenant()
	return s.Stockage.PutUtilisateur(u)
}

func (s *Service) GetUser(accessToken string) (*Utilisateur, error) {
	u, _, err := s.ValiderAccessToken(accessToken)
	return u, err
}

func (s *Service) DeleteUser(accessToken string) error {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return err
	}
	if err := s.RevoquerTousRefresh(u.Sub); err != nil {
		return err
	}
	return s.Stockage.DeleteUtilisateur(u.Sub)
}

func (s *Service) RevoquerTousRefresh(sub string) error {
	liste, err := s.Stockage.ListRefreshParUtilisateur(sub)
	if err != nil {
		return err
	}
	for _, r := range liste {
		r.Revoked = true
		if err := s.Stockage.PutRefresh(r); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) GlobalSignOut(accessToken string) error {
	u, _, err := s.ValiderAccessToken(accessToken)
	if err != nil {
		return err
	}
	return s.RevoquerTousRefresh(u.Sub)
}

// RevokeToken révoque un refresh token (phase 1, EX-04-11).
func (s *Service) RevokeToken(clientID, secretHash, refresh string) error {
	client, _, err := s.ClientEtPool(clientID)
	if err != nil {
		return err
	}
	enreg, err := s.Stockage.GetRefresh(HashSHA256(refresh))
	if err != nil {
		return err
	}
	if enreg == nil {
		return ErrNotAuthorized("Invalid Refresh Token")
	}
	u, err := s.Stockage.GetUtilisateurParSub(enreg.Sub)
	if err != nil || u == nil {
		return ErrNotAuthorized("Invalid Refresh Token")
	}
	if err := s.VerifierSecretHash(client, u.Username, secretHash); err != nil {
		return err
	}
	enreg.Revoked = true
	return s.Stockage.PutRefresh(enreg)
}

// --- Authentification ---

type ResultatAuth struct {
	Jetons         *Jetons
	Challenge      string
	Session        string
	Parametres     map[string]string
	DeviceKey      string
	DeviceGroupKey string
}

func fluxAutorise(client *Client, flux string) bool {
	if len(client.Flows) == 0 {
		return true
	}
	for _, f := range client.Flows {
		if f == flux {
			return true
		}
	}
	return false
}

func (s *Service) InitiateAuth(clientID, flux string, params map[string]string) (*ResultatAuth, error) {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return nil, err
	}
	return s.initiateAuthInterne(client, pool, flux, params, true, "ALLOW_USER_PASSWORD_AUTH")
}

// AdminInitiateAuth : mêmes flux, sans SecretHash (SigV4 non vérifié, ADR-0009).
func (s *Service) AdminInitiateAuth(poolID, clientID, flux string, params map[string]string) (*ResultatAuth, error) {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return nil, err
	}
	if poolID != "" && pool.ID != poolID {
		return nil, Err("ResourceNotFoundException", "User pool client "+clientID+" does not exist.")
	}
	permission := "ALLOW_USER_PASSWORD_AUTH"
	if flux == "ADMIN_USER_PASSWORD_AUTH" {
		// Le flux admin exige sa propre permission client, distincte du
		// flux public (revue PR #3).
		flux = "USER_PASSWORD_AUTH"
		permission = "ALLOW_ADMIN_USER_PASSWORD_AUTH"
	}
	return s.initiateAuthInterne(client, pool, flux, params, false, permission)
}

func (s *Service) initiateAuthInterne(client *Client, pool *Pool, flux string, params map[string]string, verifierSecret bool, permissionMotDePasse string) (*ResultatAuth, error) {
	s.appliquerDefauts()
	switch flux {
	case "USER_PASSWORD_AUTH":
		if !fluxAutorise(client, permissionMotDePasse) {
			return nil, ErrInvalidParam("USER_PASSWORD_AUTH flow not enabled for this client")
		}
		username := NormaliserUsername(params["USERNAME"])
		if verifierSecret {
			if err := s.VerifierSecretHash(client, username, params["SECRET_HASH"]); err != nil {
				return nil, err
			}
		}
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
		maintenant := s.Horloge.Maintenant()
		if s.MaxEchecsConnexion > 0 && maintenant.Before(u.LockedUntil) {
			return nil, ErrTooManyRequests()
		}
		if !VerifierMotDePasse(params["PASSWORD"], u.PasswordHash) {
			u.FailedLogins++
			if s.MaxEchecsConnexion > 0 && u.FailedLogins >= s.MaxEchecsConnexion {
				u.LockedUntil = maintenant.Add(s.DureeVerrouillage)
				u.FailedLogins = 0
			}
			_ = s.Stockage.PutUtilisateur(u)
			return nil, ErrNotAuthorized("Incorrect username or password.")
		}
		u.FailedLogins = 0
		u.LockedUntil = time.Time{}
		_ = s.Stockage.PutUtilisateur(u)
		if !u.Enabled {
			return nil, ErrNotAuthorized("User is disabled.")
		}
		if u.Status == "UNCONFIRMED" {
			return nil, Err("UserNotConfirmedException", "User is not confirmed.")
		}
		if u.Status == "RESET_REQUIRED" {
			return nil, Err("PasswordResetRequiredException", "Password reset required for the user")
		}
		return s.apresMotDePasse(u, client, pool, params["DEVICE_KEY"])
	case "USER_SRP_AUTH":
		if !fluxAutorise(client, "ALLOW_USER_SRP_AUTH") {
			return nil, ErrInvalidParam("USER_SRP_AUTH flow not enabled for this client")
		}
		username := NormaliserUsername(params["USERNAME"])
		if verifierSecret {
			if err := s.VerifierSecretHash(client, username, params["SECRET_HASH"]); err != nil {
				return nil, err
			}
		}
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
		return s.demarrerSRP(u, client, pool, params["SRP_A"])
	case "REFRESH_TOKEN_AUTH", "REFRESH_TOKEN":
		if !fluxAutorise(client, "ALLOW_REFRESH_TOKEN_AUTH") {
			return nil, ErrInvalidParam("REFRESH_TOKEN_AUTH flow not enabled for this client")
		}
		enreg, err := s.Stockage.GetRefresh(HashSHA256(params["REFRESH_TOKEN"]))
		if err != nil {
			return nil, err
		}
		if enreg == nil || enreg.Revoked || s.Horloge.Maintenant().After(enreg.ExpiresAt) {
			return nil, ErrNotAuthorized("Invalid Refresh Token")
		}
		if enreg.ClientID != client.ID {
			return nil, ErrNotAuthorized("Invalid Refresh Token")
		}
		u, err := s.Stockage.GetUtilisateurParSub(enreg.Sub)
		if err != nil || u == nil || !u.Enabled {
			return nil, ErrNotAuthorized("Invalid Refresh Token")
		}
		// SecretHash du refresh : calculé sur le sub côté ArduinoBlock.
		if verifierSecret {
			if err := s.VerifierSecretHashRefresh(client, u, params["SECRET_HASH"]); err != nil {
				return nil, err
			}
		}
		avecRefresh := false
		if client.RefreshTokenRotation {
			// Rotation : l'ancien refresh est révoqué, un nouveau est émis.
			enreg.Revoked = true
			_ = s.Stockage.PutRefresh(enreg)
			avecRefresh = true
		}
		jetons, err := s.EmettreJetons(u, client, avecRefresh)
		if err != nil {
			return nil, err
		}
		return &ResultatAuth{Jetons: jetons}, nil
	default:
		return nil, ErrInvalidParam("Invalid AuthFlow: " + flux)
	}
}

// Le client de référence signe le refresh avec le sub, le vrai Cognito
// avec le username : accepter les deux, refuser le reste.
func (s *Service) VerifierSecretHashRefresh(client *Client, u *Utilisateur, fourni string) error {
	if client.SecretEnc == "" {
		return nil
	}
	if s.VerifierSecretHash(client, u.Username, fourni) == nil {
		return nil
	}
	return s.VerifierSecretHash(client, u.Sub, fourni)
}

// apresMotDePasse enchaîne NEW_PASSWORD_REQUIRED, MFA_SETUP, facteurs
// MFA (TOTP/SMS, choix SELECT_MFA_TYPE) et appareils de confiance.
func (s *Service) apresMotDePasse(u *Utilisateur, client *Client, pool *Pool, deviceKey string) (*ResultatAuth, error) {
	if u.Status == "FORCE_CHANGE_PASSWORD" {
		if !u.TemporaryPasswordExpiresAt.IsZero() && s.Horloge.Maintenant().After(u.TemporaryPasswordExpiresAt) {
			return nil, ErrNotAuthorized("Temporary password has expired and must be reset by an administrator.")
		}
		session, err := s.creerSession(u, client, "NEW_PASSWORD_REQUIRED")
		return &ResultatAuth{Challenge: "NEW_PASSWORD_REQUIRED", Session: session,
			Parametres: map[string]string{"USER_ID_FOR_SRP": u.Username, "requiredAttributes": "[]"}}, err
	}
	// Appareil connu : challenge SRP d'appareil si le pool l'exige,
	// sinon contournement MFA si l'appareil est remembered.
	if deviceKey != "" && pool.DeviceTracking {
		appareil, err := s.appareil(u.Sub, deviceKey)
		if err != nil {
			return nil, err
		}
		if appareil == nil {
			return nil, ErrInvalidParam("Invalid device key")
		}
		if pool.DeviceChallenge && appareil.VerifierEnc != "" {
			return s.demarrerSRPAppareil(u, client, appareil)
		}
		if appareil.Status == "remembered" {
			appareil.LastAuthenticated = s.Horloge.Maintenant()
			_ = s.putObjet(kindAppareil, u.Sub+"|"+deviceKey, u.PoolID, appareil)
			return s.emettreApresAuth(u, client, pool, deviceKey)
		}
	}
	totpActif := u.TOTPVerified && pool.MFA != "OFF" && (u.TOTPEnabled || pool.MFA == "ON")
	smsActif := u.SMSEnabled && u.Attributes["phone_number"] != "" && pool.MFA != "OFF"
	if pool.MFA == "ON" && !totpActif && !smsActif {
		session, err := s.creerSession(u, client, "MFA_SETUP")
		return &ResultatAuth{Challenge: "MFA_SETUP", Session: session}, err
	}
	if totpActif && smsActif && !u.TOTPPreferred && !u.SMSPreferred {
		session, err := s.creerSession(u, client, "SELECT_MFA_TYPE")
		return &ResultatAuth{Challenge: "SELECT_MFA_TYPE", Session: session,
			Parametres: map[string]string{
				"MFAS_CAN_CHOOSE": `["SMS_MFA","SOFTWARE_TOKEN_MFA"]`,
				"USER_ID_FOR_SRP": u.Username}}, err
	}
	if smsActif && (u.SMSPreferred || !totpActif) {
		return s.challengeSMS(u, client)
	}
	if totpActif {
		session, err := s.creerSession(u, client, "SOFTWARE_TOKEN_MFA")
		return &ResultatAuth{Challenge: "SOFTWARE_TOKEN_MFA", Session: session}, err
	}
	return s.emettreApresAuth(u, client, pool, deviceKey)
}

func (s *Service) challengeSMS(u *Utilisateur, client *Client) (*ResultatAuth, error) {
	if _, err := s.EmettreCode(u, "sms"); err != nil {
		return nil, err
	}
	session, err := s.creerSession(u, client, "SMS_MFA")
	if err != nil {
		return nil, err
	}
	return &ResultatAuth{Challenge: "SMS_MFA", Session: session,
		Parametres: map[string]string{
			"CODE_DELIVERY_DELIVERY_MEDIUM": "SMS",
			"CODE_DELIVERY_DESTINATION":     u.Attributes["phone_number"],
			"USER_ID_FOR_SRP":               u.Username}}, nil
}

// emettreApresAuth émet les jetons et, si le suivi d'appareil est actif
// sans appareil connu, enregistre un nouvel appareil à confirmer.
func (s *Service) emettreApresAuth(u *Utilisateur, client *Client, pool *Pool, deviceKey string) (*ResultatAuth, error) {
	u.LastLoginAt = s.Horloge.Maintenant()
	_ = s.Stockage.PutUtilisateur(u)
	jetons, err := s.EmettreJetons(u, client, true)
	if err != nil {
		return nil, err
	}
	res := &ResultatAuth{Jetons: jetons}
	if pool.DeviceTracking && deviceKey == "" {
		if dk, gk, err := s.enregistrerAppareil(u); err == nil {
			res.DeviceKey, res.DeviceGroupKey = dk, gk
		}
	}
	return res, nil
}

func (s *Service) creerSession(u *Utilisateur, client *Client, challenge string) (string, error) {
	s.appliquerDefauts()
	// Nettoyage opportuniste des sessions expirées.
	if sessions, err := s.Stockage.ListSessions(); err == nil {
		for _, sess := range sessions {
			if s.Horloge.Maintenant().After(sess.ExpiresAt) {
				_ = s.Stockage.DeleteSession(sess.Hash)
			}
		}
	}
	brut, err := s.jetonOpaque()
	if err != nil {
		return "", err
	}
	maintenant := s.Horloge.Maintenant()
	err = s.Stockage.PutSession(&SessionChallenge{
		Hash: HashSHA256(brut), PoolID: u.PoolID, Sub: u.Sub, ClientID: client.ID,
		Challenge: challenge, ExpiresAt: maintenant.Add(s.SessionTTL), CreatedAt: maintenant,
	})
	return brut, err
}

func (s *Service) sessionValide(client *Client, session, challenge string) (*SessionChallenge, *Utilisateur, error) {
	s.appliquerDefauts()
	if session == "" {
		return nil, nil, ErrInvalidParam("Session is required")
	}
	sess, err := s.Stockage.GetSession(HashSHA256(session))
	if err != nil {
		return nil, nil, err
	}
	if sess == nil {
		return nil, nil, ErrNotAuthorized("Invalid session for the user, session is expired.")
	}
	if s.Horloge.Maintenant().After(sess.ExpiresAt) {
		_ = s.Stockage.DeleteSession(sess.Hash)
		return nil, nil, ErrNotAuthorized("Invalid session for the user, session is expired.")
	}
	if sess.ClientID != client.ID || (challenge != "" && sess.Challenge != challenge) {
		return nil, nil, ErrInvalidParam("Invalid challenge response")
	}
	u, err := s.Stockage.GetUtilisateurParSub(sess.Sub)
	if err != nil || u == nil {
		return nil, nil, ErrUserNotFound()
	}
	if !u.Enabled {
		// Un challenge émis avant désactivation ne doit plus aboutir
		// à des jetons (revue PR #3).
		_ = s.Stockage.DeleteSession(sess.Hash)
		return nil, nil, ErrNotAuthorized("User is disabled.")
	}
	return sess, u, nil
}

func (s *Service) RespondToAuthChallenge(clientID, challenge, session string, reponses map[string]string) (*ResultatAuth, error) {
	return s.respondToAuthChallenge(clientID, challenge, session, reponses, true)
}

// AdminRespondToAuthChallenge : variante admin, sans SecretHash (AWS).
func (s *Service) AdminRespondToAuthChallenge(clientID, challenge, session string, reponses map[string]string) (*ResultatAuth, error) {
	return s.respondToAuthChallenge(clientID, challenge, session, reponses, false)
}

func (s *Service) respondToAuthChallenge(clientID, challenge, session string, reponses map[string]string, verifierSecret bool) (*ResultatAuth, error) {
	client, pool, err := s.ClientEtPool(clientID)
	if err != nil {
		return nil, err
	}
	username := NormaliserUsername(reponses["USERNAME"])
	if verifierSecret && username != "" {
		if err := s.VerifierSecretHash(client, username, reponses["SECRET_HASH"]); err != nil {
			return nil, err
		}
	}
	sess, u, err := s.sessionValide(client, session, challenge)
	if err != nil {
		return nil, err
	}
	switch challenge {
	case "PASSWORD_VERIFIER":
		if err := s.verifierPreuveSRP(sess, u, reponses); err != nil {
			sess.Attempts++
			if sess.Attempts >= s.MaxTentativesCode {
				_ = s.Stockage.DeleteSession(sess.Hash)
				return nil, ErrLimitExceeded()
			}
			_ = s.Stockage.PutSession(sess)
			return nil, err
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		u.FailedLogins = 0
		u.LockedUntil = time.Time{}
		_ = s.Stockage.PutUtilisateur(u)
		return s.apresMotDePasse(u, client, pool, reponses["DEVICE_KEY"])
	case "NEW_PASSWORD_REQUIRED":
		nouveau := reponses["NEW_PASSWORD"]
		if nouveau == "" {
			return nil, ErrInvalidParam("NEW_PASSWORD is required")
		}
		if err := ValiderPolitique(pool.PasswordPolicy, nouveau); err != nil {
			return nil, err
		}
		if err := s.definirMotDePasse(u, nouveau); err != nil {
			return nil, err
		}
		u.Status = "CONFIRMED"
		u.TemporaryPasswordExpiresAt = time.Time{}
		u.UpdatedAt = s.Horloge.Maintenant()
		if err := s.Stockage.PutUtilisateur(u); err != nil {
			return nil, err
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		return s.apresMotDePasse(u, client, pool, reponses["DEVICE_KEY"])
	case "SELECT_MFA_TYPE":
		choix := reponses["ANSWER"]
		_ = s.Stockage.DeleteSession(sess.Hash)
		switch choix {
		case "SMS_MFA":
			if !u.SMSEnabled {
				return nil, ErrInvalidParam("SMS MFA is not enabled for this user")
			}
			return s.challengeSMS(u, client)
		case "SOFTWARE_TOKEN_MFA":
			if !u.TOTPVerified {
				return nil, ErrInvalidParam("Software token MFA is not enabled for this user")
			}
			session, err := s.creerSession(u, client, "SOFTWARE_TOKEN_MFA")
			return &ResultatAuth{Challenge: "SOFTWARE_TOKEN_MFA", Session: session}, err
		default:
			return nil, ErrInvalidParam("Invalid ANSWER for SELECT_MFA_TYPE: " + choix)
		}
	case "SMS_MFA":
		if err := s.VerifierCode(u, "sms", reponses["SMS_MFA_CODE"]); err != nil {
			sess.Attempts++
			if sess.Attempts >= s.MaxTentativesCode {
				_ = s.Stockage.DeleteSession(sess.Hash)
				return nil, ErrLimitExceeded()
			}
			_ = s.Stockage.PutSession(sess)
			return nil, err
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		return s.emettreApresAuth(u, client, pool, reponses["DEVICE_KEY"])
	case "DEVICE_SRP_AUTH":
		return s.repondreSRPAppareil(sess, u, client, reponses)
	case "DEVICE_PASSWORD_VERIFIER":
		if err := s.verifierPreuveSRPAppareil(sess, u, reponses); err != nil {
			sess.Attempts++
			if sess.Attempts >= s.MaxTentativesCode {
				_ = s.Stockage.DeleteSession(sess.Hash)
				return nil, ErrLimitExceeded()
			}
			_ = s.Stockage.PutSession(sess)
			return nil, err
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		if appareil, err := s.appareil(u.Sub, sess.DeviceKey); err == nil && appareil != nil {
			appareil.LastAuthenticated = s.Horloge.Maintenant()
			_ = s.putObjet(kindAppareil, u.Sub+"|"+sess.DeviceKey, u.PoolID, appareil)
			if appareil.Status == "remembered" {
				return s.emettreApresAuth(u, client, pool, sess.DeviceKey)
			}
		}
		// Appareil prouvé mais non remembered : MFA toujours exigé.
		poolSansChallenge := *pool
		poolSansChallenge.DeviceChallenge = false
		return s.apresMotDePasse(u, client, &poolSansChallenge, "")
	case "SOFTWARE_TOKEN_MFA":
		if !u.TOTPVerified || u.TOTPSecretEnc == "" {
			return nil, ErrInvalidParam("User does not have a software token")
		}
		secret, err := s.Chiffreur.Dechiffrer(u.TOTPSecretEnc)
		if err != nil {
			return nil, err
		}
		if !VerifierTOTP(secret, reponses["SOFTWARE_TOKEN_MFA_CODE"], s.Horloge.Maintenant()) {
			sess.Attempts++
			if sess.Attempts >= s.MaxTentativesCode {
				_ = s.Stockage.DeleteSession(sess.Hash)
				return nil, ErrLimitExceeded()
			}
			_ = s.Stockage.PutSession(sess)
			return nil, ErrCodeMismatch()
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		return s.emettreApresAuth(u, client, pool, reponses["DEVICE_KEY"])
	case "MFA_SETUP":
		// Après Associate+Verify par session, Respond termine le parcours.
		if !u.TOTPVerified {
			return nil, ErrInvalidParam("MFA setup is not complete")
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		_ = pool
		u.TOTPEnabled = true
		_ = s.Stockage.PutUtilisateur(u)
		return s.emettreApresAuth(u, client, pool, reponses["DEVICE_KEY"])
	default:
		return nil, ErrInvalidParam("Unsupported challenge: " + challenge)
	}
}

// --- MFA TOTP ---

func (s *Service) utilisateurParAccessOuSession(accessToken, session string) (*Utilisateur, *SessionChallenge, error) {
	if accessToken != "" {
		u, _, err := s.ValiderAccessToken(accessToken)
		return u, nil, err
	}
	if session != "" {
		sess, err := s.Stockage.GetSession(HashSHA256(session))
		if err != nil || sess == nil || s.Horloge.Maintenant().After(sess.ExpiresAt) {
			return nil, nil, ErrNotAuthorized("Invalid session for the user, session is expired.")
		}
		// Une session ne peut enrôler/remplacer un facteur que pendant
		// MFA_SETUP : un challenge SOFTWARE_TOKEN_MFA ne doit pas
		// autoriser le remplacement du facteur qu'il vérifie (revue PR #2).
		if sess.Challenge != "MFA_SETUP" {
			return nil, nil, ErrNotAuthorized("Invalid session for the user, session is expired.")
		}
		u, err := s.Stockage.GetUtilisateurParSub(sess.Sub)
		if err != nil || u == nil {
			return nil, nil, ErrUserNotFound()
		}
		if !u.Enabled {
			return nil, nil, ErrNotAuthorized("User is disabled.")
		}
		return u, sess, nil
	}
	return nil, nil, ErrInvalidParam("AccessToken or Session is required")
}

func (s *Service) AssociateSoftwareToken(accessToken, session string) (string, string, error) {
	u, sess, err := s.utilisateurParAccessOuSession(accessToken, session)
	if err != nil {
		return "", "", err
	}
	secret, err := NouveauSecretTOTP(s.Alea)
	if err != nil {
		return "", "", err
	}
	enc, err := s.Chiffreur.Chiffrer(s.Alea, secret)
	if err != nil {
		return "", "", err
	}
	u.TOTPSecretEnc = enc
	u.TOTPVerified = false
	u.UpdatedAt = s.Horloge.Maintenant()
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return "", "", err
	}
	nouvelleSession := ""
	if sess != nil {
		// Le vrai Cognito renvoie une session fraîche pour Verify.
		client, err := s.Stockage.GetClient(sess.ClientID)
		if err != nil || client == nil {
			return "", "", ErrInvalidParam("Invalid session")
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		nouvelleSession, err = s.creerSession(u, client, sess.Challenge)
		if err != nil {
			return "", "", err
		}
	}
	return secret, nouvelleSession, nil
}

func (s *Service) VerifySoftwareToken(accessToken, session, code string) (string, error) {
	u, sess, err := s.utilisateurParAccessOuSession(accessToken, session)
	if err != nil {
		return "", err
	}
	if u.TOTPSecretEnc == "" {
		return "", Err("EnableSoftwareTokenMFAException", "No software token associated")
	}
	secret, err := s.Chiffreur.Dechiffrer(u.TOTPSecretEnc)
	if err != nil {
		return "", err
	}
	if !VerifierTOTP(secret, code, s.Horloge.Maintenant()) {
		return "", ErrCodeMismatch()
	}
	u.TOTPVerified = true
	u.UpdatedAt = s.Horloge.Maintenant()
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return "", err
	}
	nouvelleSession := ""
	if sess != nil {
		client, err := s.Stockage.GetClient(sess.ClientID)
		if err != nil || client == nil {
			return "", ErrInvalidParam("Invalid session")
		}
		_ = s.Stockage.DeleteSession(sess.Hash)
		nouvelleSession, err = s.creerSession(u, client, sess.Challenge)
		if err != nil {
			return "", err
		}
	}
	return nouvelleSession, nil
}

func (s *Service) SetUserMFAPreference(accessToken string, enabled, preferred bool) error {
	return s.SetUserMFAPreferenceComplet(accessToken, ReglagesMFA{
		HasTOTP: true, TOTPEnabled: enabled, TOTPPreferred: preferred})
}

// GetTokensFromRefreshToken : variante moderne du renouvellement, avec
// rotation si le client l'active.
func (s *Service) GetTokensFromRefreshToken(clientID, refresh, secretHash string) (*ResultatAuth, error) {
	return s.InitiateAuth(clientID, "REFRESH_TOKEN_AUTH", map[string]string{
		"REFRESH_TOKEN": refresh, "SECRET_HASH": secretHash})
}

// GroupesTries retourne les groupes de l'utilisateur triés par précédence.
func (s *Service) GroupesTries(poolID string, noms []string) []string {
	groupes, _ := s.Stockage.ListGroupes(poolID)
	precedence := map[string]int{}
	for _, g := range groupes {
		precedence[g.Name] = g.Precedence
	}
	tries := append([]string{}, noms...)
	sort.SliceStable(tries, func(i, j int) bool { return precedence[tries[i]] < precedence[tries[j]] })
	return tries
}
