package domaine

import (
	"encoding/base64"
	"sort"
	"strconv"
	"strings"
	"time"
)

// Administration (phase 2) : pools, clients, groupes, utilisateurs.
// Appels SigV4 acceptés, non vérifiés par défaut (ADR-0009, local only).

func ErrPoolIntrouvable() *Erreur {
	return Err("ResourceNotFoundException", "User pool does not exist.")
}
func ErrClientIntrouvable(id string) *Erreur {
	return Err("ResourceNotFoundException", "User pool client "+id+" does not exist.")
}
func ErrGroupeIntrouvable() *Erreur {
	return Err("ResourceNotFoundException", "Group not found.")
}

func (s *Service) poolOuErreur(poolID string) (*Pool, error) {
	if poolID == "" {
		return nil, ErrInvalidParam("UserPoolId is required")
	}
	pool, err := s.Stockage.GetPool(poolID)
	if err != nil {
		return nil, err
	}
	if pool == nil {
		return nil, ErrPoolIntrouvable()
	}
	return pool, nil
}

func validerMFA(mfa string) (string, error) {
	mfa = strings.ToUpper(strings.TrimSpace(mfa))
	if mfa == "" {
		return "OPTIONAL", nil
	}
	if mfa != "OFF" && mfa != "OPTIONAL" && mfa != "ON" {
		return "", ErrInvalidParam("Invalid MfaConfiguration: " + mfa)
	}
	return mfa, nil
}

type OptionsPool struct {
	Name                          string
	Region                        string
	MFA                           string
	Politique                     *PolitiqueMotDePasse
	RequiredAttributes            []string
	AutoVerifiedAttributes        []string
	UsernameAttributes            []string
	PreventEnumeration            bool
	TemporaryPasswordValidityDays int
	AliasAttributes               []string
	Tags                          map[string]string
	CustomAttributes              []SchemaAttribut
	DeviceTracking                bool
	DeviceChallenge               bool
	DeviceOnlyRemembered          bool
	SmsMFAEnabled                 bool
	LambdaWebhooks                map[string]string
	WebhookTimeoutMs              int
	HostedUILogoURL               string
	HostedUICouleur               string
}

func (s *Service) CreateUserPool(o OptionsPool) (*Pool, error) {
	if strings.TrimSpace(o.Name) == "" {
		return nil, ErrInvalidParam("PoolName is required")
	}
	mfa, err := validerMFA(o.MFA)
	if err != nil {
		return nil, err
	}
	region := o.Region
	if region == "" {
		region = "eu-west-3"
	}
	suffixe, err := s.identifiant(6)
	if err != nil {
		return nil, err
	}
	politique := PolitiqueDefaut()
	if o.Politique != nil {
		politique = *o.Politique
		if politique.MinimumLength == 0 {
			politique.MinimumLength = 8
		}
	}
	maintenant := s.Horloge.Maintenant()
	pool := &Pool{
		ID: region + "_" + suffixe, Name: o.Name, Region: region, MFA: mfa,
		PasswordPolicy: politique, RequiredAttributes: o.RequiredAttributes,
		AutoVerifiedAttributes:        o.AutoVerifiedAttributes,
		UsernameAttributes:            o.UsernameAttributes,
		PreventEnumeration:            o.PreventEnumeration,
		TemporaryPasswordValidityDays: o.TemporaryPasswordValidityDays,
		AliasAttributes:               o.AliasAttributes,
		Tags:                          o.Tags,
		CustomAttributes:              o.CustomAttributes,
		DeviceTracking:                o.DeviceTracking,
		DeviceChallenge:               o.DeviceChallenge,
		DeviceOnlyRemembered:          o.DeviceOnlyRemembered,
		SmsMFAEnabled:                 o.SmsMFAEnabled,
		LambdaWebhooks:                o.LambdaWebhooks,
		WebhookTimeoutMs:              o.WebhookTimeoutMs,
		HostedUILogoURL:               o.HostedUILogoURL,
		HostedUICouleur:               o.HostedUICouleur,
		CreatedAt:                     maintenant, UpdatedAt: maintenant,
	}
	if err := s.Stockage.PutPool(pool); err != nil {
		return nil, err
	}
	if _, _, err := s.ClePool(pool.ID); err != nil {
		return nil, err
	}
	return pool, nil
}

func (s *Service) DescribeUserPool(poolID string) (*Pool, error) { return s.poolOuErreur(poolID) }

// Pagination par offset encodé, stable car listes triées.
func paginer[T any](liste []T, limite int, token string) ([]T, string, error) {
	if limite <= 0 || limite > 60 {
		limite = 60 // plafond Cognito des List*
	}
	debut := 0
	if token != "" {
		brut, err := base64.RawURLEncoding.DecodeString(token)
		if err != nil {
			return nil, "", ErrInvalidParam("Invalid pagination token")
		}
		debut, err = strconv.Atoi(string(brut))
		if err != nil || debut < 0 {
			return nil, "", ErrInvalidParam("Invalid pagination token")
		}
	}
	if debut > len(liste) {
		return nil, "", ErrInvalidParam("Invalid pagination token")
	}
	fin := debut + limite
	suivant := ""
	if fin < len(liste) {
		suivant = base64.RawURLEncoding.EncodeToString([]byte(strconv.Itoa(fin)))
	} else {
		fin = len(liste)
	}
	return liste[debut:fin], suivant, nil
}

func (s *Service) ListUserPools(limite int, token string) ([]*Pool, string, error) {
	pools, err := s.Stockage.ListPools()
	if err != nil {
		return nil, "", err
	}
	sort.Slice(pools, func(i, j int) bool { return pools[i].ID < pools[j].ID })
	return paginer(pools, limite, token)
}

func (s *Service) UpdateUserPool(poolID string, o OptionsPool) (*Pool, error) {
	pool, err := s.poolOuErreur(poolID)
	if err != nil {
		return nil, err
	}
	if o.Name != "" {
		pool.Name = o.Name
	}
	if o.MFA != "" {
		mfa, err := validerMFA(o.MFA)
		if err != nil {
			return nil, err
		}
		pool.MFA = mfa
	}
	if o.Politique != nil {
		pool.PasswordPolicy = *o.Politique
		if pool.PasswordPolicy.MinimumLength == 0 {
			pool.PasswordPolicy.MinimumLength = 8
		}
	}
	if o.RequiredAttributes != nil {
		pool.RequiredAttributes = o.RequiredAttributes
	}
	if o.AutoVerifiedAttributes != nil {
		pool.AutoVerifiedAttributes = o.AutoVerifiedAttributes
	}
	if o.UsernameAttributes != nil {
		pool.UsernameAttributes = o.UsernameAttributes
	}
	if o.TemporaryPasswordValidityDays > 0 {
		pool.TemporaryPasswordValidityDays = o.TemporaryPasswordValidityDays
	}
	if o.AliasAttributes != nil {
		pool.AliasAttributes = o.AliasAttributes
	}
	if o.Tags != nil {
		pool.Tags = o.Tags
	}
	if o.DeviceTracking {
		pool.DeviceTracking = true
		pool.DeviceChallenge = o.DeviceChallenge
		pool.DeviceOnlyRemembered = o.DeviceOnlyRemembered
	}
	if o.SmsMFAEnabled {
		pool.SmsMFAEnabled = true
	}
	if o.LambdaWebhooks != nil {
		pool.LambdaWebhooks = o.LambdaWebhooks
	}
	if o.WebhookTimeoutMs > 0 {
		pool.WebhookTimeoutMs = o.WebhookTimeoutMs
	}
	if o.HostedUILogoURL != "" {
		pool.HostedUILogoURL = o.HostedUILogoURL
	}
	if o.HostedUICouleur != "" {
		pool.HostedUICouleur = o.HostedUICouleur
	}
	pool.UpdatedAt = s.Horloge.Maintenant()
	return pool, s.Stockage.PutPool(pool)
}

// DeleteUserPool supprime en cascade utilisateurs, clients, groupes,
// codes, refresh, sessions et clé de signature du pool.
func (s *Service) DeleteUserPool(poolID string) error {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return err
	}
	utilisateurs, _ := s.Stockage.ListUtilisateurs(poolID)
	for _, u := range utilisateurs {
		_ = s.RevoquerTousRefresh(u.Sub)
		_ = s.Stockage.DeleteCode(poolID, u.Username, "confirmation")
		_ = s.Stockage.DeleteCode(poolID, u.Username, "reset")
		_ = s.Stockage.DeleteUtilisateur(u.Sub)
	}
	clients, _ := s.Stockage.ListClients(poolID)
	for _, c := range clients {
		_ = s.Stockage.DeleteClient(c.ID)
	}
	groupes, _ := s.Stockage.ListGroupes(poolID)
	for _, g := range groupes {
		_ = s.Stockage.DeleteGroupe(poolID, g.Name)
	}
	sessions, _ := s.Stockage.ListSessions()
	for _, sess := range sessions {
		if sess.PoolID == poolID {
			_ = s.Stockage.DeleteSession(sess.Hash)
		}
	}
	for _, kind := range []string{kindAppareil, kindJobImport, kindDomaine, kindResourceServer, kindIdP, kindCodeOAuth, kindSessionHotee, kindCodeIdP, kindWebAuthn, kindWebAuthnAttente} {
		if objets, err := s.Stockage.ListObjets(kind, poolID); err == nil {
			_ = objets
		}
		// Suppression par énumération typée ci-dessous.
		s.supprimerObjetsPool(kind, poolID)
	}
	_ = s.Stockage.DeleteCle(poolID)
	return s.Stockage.DeletePool(poolID)
}

func (s *Service) SetUserPoolMfaConfig(poolID, mfa string) (*Pool, error) {
	return s.UpdateUserPool(poolID, OptionsPool{MFA: mfa})
}

// --- Clients ---

type OptionsClient struct {
	Name                       string
	GenerateSecret             bool
	Flows                      []string
	AccessTTLMin, IDTTLMin     int
	RefreshTTLD                int
	PreventUserExistenceErrors string
	RefreshTokenRotation       *bool
	AllowedOAuthScopes         []string
	SupportedIdentityProviders []string
	CallbackURLs               []string
	LogoutURLs                 []string
	AllowedOAuthFlows          []string
	OAuthConsentement          *bool
}

var fluxConnus = map[string]bool{
	"ALLOW_USER_PASSWORD_AUTH": true, "ALLOW_REFRESH_TOKEN_AUTH": true,
	"ALLOW_USER_SRP_AUTH": true, "ALLOW_ADMIN_USER_PASSWORD_AUTH": true,
	"ALLOW_CUSTOM_AUTH": true, "ALLOW_USER_AUTH": true,
}

func validerFlows(flows []string) error {
	for _, f := range flows {
		if !fluxConnus[f] {
			return ErrInvalidParam("Invalid ExplicitAuthFlow: " + f)
		}
	}
	return nil
}

func flowsDefaut() []string {
	return []string{"ALLOW_USER_PASSWORD_AUTH", "ALLOW_REFRESH_TOKEN_AUTH",
		"ALLOW_USER_SRP_AUTH", "ALLOW_ADMIN_USER_PASSWORD_AUTH"}
}

// CreateUserPoolClient retourne le client et le secret en clair (une fois).
func (s *Service) CreateUserPoolClient(poolID string, o OptionsClient) (*Client, string, error) {
	pool, err := s.poolOuErreur(poolID)
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(o.Name) == "" {
		return nil, "", ErrInvalidParam("ClientName is required")
	}
	if err := validerFlows(o.Flows); err != nil {
		return nil, "", err
	}
	id, err := s.identifiant(19)
	if err != nil {
		return nil, "", err
	}
	id = strings.NewReplacer("-", "a", "_", "b").Replace(id)
	flows := o.Flows
	if len(flows) == 0 {
		flows = flowsDefaut()
	}
	maintenant := s.Horloge.Maintenant()
	client := &Client{ID: id, PoolID: pool.ID, Name: o.Name, Flows: flows,
		AccessTTLMin: o.AccessTTLMin, IDTTLMin: o.IDTTLMin, RefreshTTLD: o.RefreshTTLD,
		PreventUserExistenceErrors: o.PreventUserExistenceErrors,
		AllowedOAuthScopes:         o.AllowedOAuthScopes,
		SupportedIdentityProviders: o.SupportedIdentityProviders,
		CallbackURLs:               o.CallbackURLs, LogoutURLs: o.LogoutURLs,
		AllowedOAuthFlows: o.AllowedOAuthFlows,
		CreatedAt:         maintenant, UpdatedAt: maintenant}
	if o.OAuthConsentement != nil {
		client.OAuthConsentement = *o.OAuthConsentement
	}
	if o.RefreshTokenRotation != nil {
		client.RefreshTokenRotation = *o.RefreshTokenRotation
	}
	secret := ""
	if o.GenerateSecret {
		secret, err = s.identifiant(36)
		if err != nil {
			return nil, "", err
		}
		enc, err := s.Chiffreur.Chiffrer(s.Alea, secret)
		if err != nil {
			return nil, "", err
		}
		client.SecretEnc = enc
	}
	if err := s.Stockage.PutClient(client); err != nil {
		return nil, "", err
	}
	return client, secret, nil
}

func (s *Service) clientDuPool(poolID, clientID string) (*Client, error) {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return nil, err
	}
	client, err := s.Stockage.GetClient(clientID)
	if err != nil {
		return nil, err
	}
	if client == nil || client.PoolID != poolID {
		return nil, ErrClientIntrouvable(clientID)
	}
	return client, nil
}

func (s *Service) DescribeUserPoolClient(poolID, clientID string) (*Client, error) {
	return s.clientDuPool(poolID, clientID)
}

func (s *Service) ListUserPoolClients(poolID string, limite int, token string) ([]*Client, string, error) {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return nil, "", err
	}
	clients, err := s.Stockage.ListClients(poolID)
	if err != nil {
		return nil, "", err
	}
	sort.Slice(clients, func(i, j int) bool { return clients[i].ID < clients[j].ID })
	return paginer(clients, limite, token)
}

func (s *Service) UpdateUserPoolClient(poolID, clientID string, o OptionsClient) (*Client, error) {
	client, err := s.clientDuPool(poolID, clientID)
	if err != nil {
		return nil, err
	}
	if err := validerFlows(o.Flows); err != nil {
		return nil, err
	}
	if o.Name != "" {
		client.Name = o.Name
	}
	if len(o.Flows) > 0 {
		client.Flows = o.Flows
	}
	if o.AccessTTLMin > 0 {
		client.AccessTTLMin = o.AccessTTLMin
	}
	if o.IDTTLMin > 0 {
		client.IDTTLMin = o.IDTTLMin
	}
	if o.RefreshTTLD > 0 {
		client.RefreshTTLD = o.RefreshTTLD
	}
	if o.PreventUserExistenceErrors != "" {
		client.PreventUserExistenceErrors = o.PreventUserExistenceErrors
	}
	if o.RefreshTokenRotation != nil {
		client.RefreshTokenRotation = *o.RefreshTokenRotation
	}
	if o.AllowedOAuthScopes != nil {
		client.AllowedOAuthScopes = o.AllowedOAuthScopes
	}
	if o.SupportedIdentityProviders != nil {
		client.SupportedIdentityProviders = o.SupportedIdentityProviders
	}
	if o.CallbackURLs != nil {
		client.CallbackURLs = o.CallbackURLs
	}
	if o.LogoutURLs != nil {
		client.LogoutURLs = o.LogoutURLs
	}
	if o.AllowedOAuthFlows != nil {
		client.AllowedOAuthFlows = o.AllowedOAuthFlows
	}
	if o.OAuthConsentement != nil {
		client.OAuthConsentement = *o.OAuthConsentement
	}
	client.UpdatedAt = s.Horloge.Maintenant()
	return client, s.Stockage.PutClient(client)
}

func (s *Service) DeleteUserPoolClient(poolID, clientID string) error {
	if _, err := s.clientDuPool(poolID, clientID); err != nil {
		return err
	}
	return s.Stockage.DeleteClient(clientID)
}

// --- Groupes ---

func (s *Service) CreateGroup(poolID, name, description string, precedence int) (*Groupe, error) {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return nil, err
	}
	if strings.TrimSpace(name) == "" {
		return nil, ErrInvalidParam("GroupName is required")
	}
	existant, err := s.Stockage.GetGroupe(poolID, name)
	if err != nil {
		return nil, err
	}
	if existant != nil {
		return nil, Err("GroupExistsException", "Group already exists.")
	}
	maintenant := s.Horloge.Maintenant()
	g := &Groupe{PoolID: poolID, Name: name, Description: description,
		Precedence: precedence, CreatedAt: maintenant, UpdatedAt: maintenant}
	return g, s.Stockage.PutGroupe(g)
}

func (s *Service) GetGroup(poolID, name string) (*Groupe, error) {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return nil, err
	}
	g, err := s.Stockage.GetGroupe(poolID, name)
	if err != nil {
		return nil, err
	}
	if g == nil {
		return nil, ErrGroupeIntrouvable()
	}
	return g, nil
}

func (s *Service) ListGroups(poolID string, limite int, token string) ([]*Groupe, string, error) {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return nil, "", err
	}
	groupes, err := s.Stockage.ListGroupes(poolID)
	if err != nil {
		return nil, "", err
	}
	sort.Slice(groupes, func(i, j int) bool { return groupes[i].Name < groupes[j].Name })
	return paginer(groupes, limite, token)
}

func (s *Service) UpdateGroup(poolID, name, description string, precedence *int) (*Groupe, error) {
	g, err := s.GetGroup(poolID, name)
	if err != nil {
		return nil, err
	}
	if description != "" {
		g.Description = description
	}
	if precedence != nil {
		g.Precedence = *precedence
	}
	g.UpdatedAt = s.Horloge.Maintenant()
	return g, s.Stockage.PutGroupe(g)
}

func (s *Service) DeleteGroup(poolID, name string) error {
	if _, err := s.GetGroup(poolID, name); err != nil {
		return err
	}
	utilisateurs, _ := s.Stockage.ListUtilisateurs(poolID)
	for _, u := range utilisateurs {
		avant := len(u.Groups)
		u.Groups = retirer(u.Groups, name)
		if len(u.Groups) != avant {
			_ = s.Stockage.PutUtilisateur(u)
		}
	}
	return s.Stockage.DeleteGroupe(poolID, name)
}

func retirer(liste []string, valeur string) []string {
	out := liste[:0]
	for _, v := range liste {
		if v != valeur {
			out = append(out, v)
		}
	}
	return out
}

func contient(liste []string, valeur string) bool {
	for _, v := range liste {
		if v == valeur {
			return true
		}
	}
	return false
}

func (s *Service) AdminAddUserToGroup(poolID, username, groupName string) error {
	if _, err := s.GetGroup(poolID, groupName); err != nil {
		return err
	}
	u, err := s.utilisateur(poolID, username)
	if err != nil {
		return err
	}
	if !contient(u.Groups, groupName) {
		u.Groups = append(u.Groups, groupName)
		u.UpdatedAt = s.Horloge.Maintenant()
		return s.Stockage.PutUtilisateur(u)
	}
	return nil
}

func (s *Service) AdminRemoveUserFromGroup(poolID, username, groupName string) error {
	if _, err := s.GetGroup(poolID, groupName); err != nil {
		return err
	}
	u, err := s.utilisateur(poolID, username)
	if err != nil {
		return err
	}
	u.Groups = retirer(u.Groups, groupName)
	u.UpdatedAt = s.Horloge.Maintenant()
	return s.Stockage.PutUtilisateur(u)
}

func (s *Service) AdminListGroupsForUser(poolID, username string, limite int, token string) ([]*Groupe, string, error) {
	u, err := s.utilisateur(poolID, username)
	if err != nil {
		return nil, "", err
	}
	var groupes []*Groupe
	for _, nom := range u.Groups {
		if g, err := s.Stockage.GetGroupe(poolID, nom); err == nil && g != nil {
			groupes = append(groupes, g)
		}
	}
	sort.Slice(groupes, func(i, j int) bool { return groupes[i].Name < groupes[j].Name })
	return paginer(groupes, limite, token)
}

func (s *Service) ListUsersInGroup(poolID, groupName string, limite int, token string) ([]*Utilisateur, string, error) {
	if _, err := s.GetGroup(poolID, groupName); err != nil {
		return nil, "", err
	}
	utilisateurs, err := s.Stockage.ListUtilisateurs(poolID)
	if err != nil {
		return nil, "", err
	}
	var membres []*Utilisateur
	for _, u := range utilisateurs {
		if contient(u.Groups, groupName) {
			membres = append(membres, u)
		}
	}
	sort.Slice(membres, func(i, j int) bool { return membres[i].Username < membres[j].Username })
	return paginer(membres, limite, token)
}

// --- Utilisateurs admin ---

type OptionsAdminCreateUser struct {
	Username           string
	TemporaryPassword  string
	Attributes         map[string]string
	SuppressMessage    bool // MessageAction SUPPRESS
	ForceAliasCreation bool
}

// AdminCreateUser crée un compte FORCE_CHANGE_PASSWORD et livre le mot de
// passe temporaire localement (logs/IHM/Mailpit via LivrerCode, type
// "invitation") sauf suppression explicite. Sans mot de passe fourni, un
// temporaire est généré et livré de la même façon.
func (s *Service) AdminCreateUser(poolID string, o OptionsAdminCreateUser) (*Utilisateur, error) {
	pool, err := s.poolOuErreur(poolID)
	if err != nil {
		return nil, err
	}
	username := NormaliserUsername(o.Username)
	if username == "" {
		return nil, ErrInvalidParam("Username is required")
	}
	existant, err := s.Stockage.GetUtilisateur(pool.ID, username)
	if err != nil {
		return nil, err
	}
	if existant != nil {
		return nil, Err("UsernameExistsException", "User account already exists")
	}
	temporaire := o.TemporaryPassword
	if temporaire == "" {
		genere, err := s.identifiant(12)
		if err != nil {
			return nil, err
		}
		temporaire = "Tmp!" + genere + "9"
	}
	if err := ValiderPolitique(pool.PasswordPolicy, temporaire); err != nil {
		return nil, err
	}
	attributs := map[string]string{}
	for k, v := range o.Attributes {
		attributs[k] = v
	}
	if err := ValiderAttributs(pool, attributs, nil); err != nil {
		return nil, err
	}
	if attributs["email"] == "" && strings.Contains(username, "@") {
		attributs["email"] = username
	}
	sub, err := s.uuid()
	if err != nil {
		return nil, err
	}
	attributs["sub"] = sub
	maintenant := s.Horloge.Maintenant()
	validite := pool.TemporaryPasswordValidityDays
	if validite <= 0 {
		validite = 7
	}
	u := &Utilisateur{Sub: sub, PoolID: pool.ID, Username: username,
		Status: "FORCE_CHANGE_PASSWORD", Enabled: true, Attributes: attributs,
		TemporaryPasswordExpiresAt: maintenant.Add(time.Duration(validite) * 24 * time.Hour),
		CreatedAt:                  maintenant, UpdatedAt: maintenant}
	if err := s.definirMotDePasse(u, temporaire); err != nil {
		return nil, err
	}
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return nil, err
	}
	if !o.SuppressMessage && s.LivrerCode != nil {
		destination := attributs["email"]
		if destination == "" {
			destination = username
		}
		s.LivrerCode(LivraisonCode{PoolID: pool.ID, Username: username,
			Type: "invitation", Code: temporaire, Destination: destination,
			ExpiresAt: u.TemporaryPasswordExpiresAt})
	}
	return u, nil
}

func (s *Service) AdminGetUser(poolID, username string) (*Utilisateur, error) {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return nil, err
	}
	return s.utilisateur(poolID, username)
}

func (s *Service) AdminUpdateUserAttributes(poolID, username string, attributs map[string]string) error {
	pool, err := s.poolOuErreur(poolID)
	if err != nil {
		return err
	}
	u, err := s.AdminGetUser(poolID, username)
	if err != nil {
		return err
	}
	if err := ValiderAttributs(pool, attributs, u); err != nil {
		return err
	}
	for k, v := range attributs {
		if k == "sub" {
			continue
		}
		u.Attributes[k] = v
	}
	u.UpdatedAt = s.Horloge.Maintenant()
	return s.Stockage.PutUtilisateur(u)
}

func (s *Service) AdminDeleteUser(poolID, username string) error {
	u, err := s.AdminGetUser(poolID, username)
	if err != nil {
		return err
	}
	_ = s.RevoquerTousRefresh(u.Sub)
	_ = s.Stockage.DeleteCode(poolID, u.Username, "confirmation")
	_ = s.Stockage.DeleteCode(poolID, u.Username, "reset")
	return s.Stockage.DeleteUtilisateur(u.Sub)
}

func (s *Service) AdminDisableUser(poolID, username string) error {
	u, err := s.AdminGetUser(poolID, username)
	if err != nil {
		return err
	}
	u.Enabled = false
	u.UpdatedAt = s.Horloge.Maintenant()
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return err
	}
	// Invalider aussi les challenges en attente (revue PR #3).
	if sessions, err := s.Stockage.ListSessions(); err == nil {
		for _, sess := range sessions {
			if sess.Sub == u.Sub {
				_ = s.Stockage.DeleteSession(sess.Hash)
			}
		}
	}
	return s.RevoquerTousRefresh(u.Sub)
}

func (s *Service) AdminEnableUser(poolID, username string) error {
	u, err := s.AdminGetUser(poolID, username)
	if err != nil {
		return err
	}
	u.Enabled = true
	u.UpdatedAt = s.Horloge.Maintenant()
	return s.Stockage.PutUtilisateur(u)
}

func (s *Service) AdminConfirmSignUp(poolID, username string) error {
	u, err := s.AdminGetUser(poolID, username)
	if err != nil {
		return err
	}
	if u.Status == "CONFIRMED" {
		return Err("NotAuthorizedException", "User cannot be confirmed. Current status is CONFIRMED")
	}
	u.Status = "CONFIRMED"
	if u.Attributes["email"] != "" {
		u.Attributes["email_verified"] = "true"
	}
	u.UpdatedAt = s.Horloge.Maintenant()
	_ = s.Stockage.DeleteCode(poolID, u.Username, "confirmation")
	return s.Stockage.PutUtilisateur(u)
}

func (s *Service) AdminSetUserPassword(poolID, username, motDePasse string, permanent bool) error {
	pool, err := s.poolOuErreur(poolID)
	if err != nil {
		return err
	}
	u, err := s.utilisateur(poolID, username)
	if err != nil {
		return err
	}
	if err := ValiderPolitique(pool.PasswordPolicy, motDePasse); err != nil {
		return err
	}
	if err := s.definirMotDePasse(u, motDePasse); err != nil {
		return err
	}
	if permanent {
		u.Status = "CONFIRMED"
		u.TemporaryPasswordExpiresAt = time.Time{}
	} else {
		u.Status = "FORCE_CHANGE_PASSWORD"
		validite := pool.TemporaryPasswordValidityDays
		if validite <= 0 {
			validite = 7
		}
		u.TemporaryPasswordExpiresAt = s.Horloge.Maintenant().Add(time.Duration(validite) * 24 * time.Hour)
	}
	u.FailedLogins = 0
	u.LockedUntil = time.Time{}
	u.UpdatedAt = s.Horloge.Maintenant()
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return err
	}
	return s.RevoquerTousRefresh(u.Sub)
}

func (s *Service) AdminResetUserPassword(poolID, username string) (map[string]any, error) {
	u, err := s.AdminGetUser(poolID, username)
	if err != nil {
		return nil, err
	}
	u.Status = "RESET_REQUIRED"
	u.UpdatedAt = s.Horloge.Maintenant()
	if err := s.Stockage.PutUtilisateur(u); err != nil {
		return nil, err
	}
	_ = s.RevoquerTousRefresh(u.Sub)
	return s.EmettreCode(u, "reset")
}

func (s *Service) AdminUserGlobalSignOut(poolID, username string) error {
	u, err := s.AdminGetUser(poolID, username)
	if err != nil {
		return err
	}
	return s.RevoquerTousRefresh(u.Sub)
}

func (s *Service) AdminSetUserMFAPreference(poolID, username string, enabled, preferred bool) error {
	return s.AdminSetUserMFAPreferenceComplet(poolID, username, ReglagesMFA{
		HasTOTP: true, TOTPEnabled: enabled, TOTPPreferred: preferred})
}

// ListUsers : filtre Cognito `attribut = "valeur"` ou `attribut ^= "préfixe"`,
// attributs standards ou custom:, plus status/cognito:user_status.
func (s *Service) ListUsers(poolID, filtre string, limite int, token string) ([]*Utilisateur, string, error) {
	if _, err := s.poolOuErreur(poolID); err != nil {
		return nil, "", err
	}
	utilisateurs, err := s.Stockage.ListUtilisateurs(poolID)
	if err != nil {
		return nil, "", err
	}
	if strings.TrimSpace(filtre) != "" {
		attribut, operateur, valeur, err := parserFiltreListUsers(filtre)
		if err != nil {
			return nil, "", err
		}
		if attribut != "username" && attribut != "status" &&
			attribut != "cognito:user_status" && !attributsStandards[attribut] &&
			!strings.HasPrefix(attribut, "custom:") {
			return nil, "", ErrInvalidParam("Invalid Filter attribute: " + attribut)
		}
		var gardes []*Utilisateur
		for _, u := range utilisateurs {
			reel := ""
			switch attribut {
			case "username":
				reel = u.Username
			case "status", "cognito:user_status":
				reel = u.Status
			case "sub":
				reel = u.Sub
			default:
				reel = u.Attributes[attribut]
			}
			if operateur == "=" && reel == valeur {
				gardes = append(gardes, u)
			}
			if operateur == "^=" && strings.HasPrefix(reel, valeur) {
				gardes = append(gardes, u)
			}
		}
		utilisateurs = gardes
	}
	sort.Slice(utilisateurs, func(i, j int) bool { return utilisateurs[i].Username < utilisateurs[j].Username })
	return paginer(utilisateurs, limite, token)
}

func parserFiltreListUsers(filtre string) (string, string, string, error) {
	for _, op := range []string{"^=", "="} {
		if i := strings.Index(filtre, op); i > 0 {
			attribut := strings.TrimSpace(filtre[:i])
			valeur := strings.TrimSpace(filtre[i+len(op):])
			valeur = strings.Trim(valeur, "\"")
			if attribut == "" {
				break
			}
			return attribut, op, valeur, nil
		}
	}
	return "", "", "", ErrInvalidParam("Invalid Filter: " + filtre)
}
