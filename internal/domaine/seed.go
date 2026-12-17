package domaine

import (
	"bytes"
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

// Seed déclaratif YAML (ADR-0006, SPEC-08).
type Seed struct {
	Reset         bool               `yaml:"reset"`
	Pools         []SeedPool         `yaml:"pools"`
	IdentityPools []SeedIdentityPool `yaml:"identityPools"`
}
type SeedIdentityPool struct {
	Name                 string         `yaml:"name"`
	AllowUnauthenticated bool           `yaml:"allowUnauthenticated"`
	AuthenticatedRole    string         `yaml:"authenticatedRole"`
	UnauthenticatedRole  string         `yaml:"unauthenticatedRole"`
	RoleRules            []SeedRoleRule `yaml:"roleRules"`
}
type SeedRoleRule struct {
	Claim string `yaml:"claim"`
	Value string `yaml:"value"`
	Role  string `yaml:"role"`
}
type SeedIdP struct {
	Name             string            `yaml:"name"`
	Type             string            `yaml:"type"`
	Details          map[string]string `yaml:"details"`
	AttributeMapping map[string]string `yaml:"attributeMapping"`
}
type SeedPool struct {
	ID                 string            `yaml:"id"`
	Name               string            `yaml:"name"`
	Region             string            `yaml:"region"`
	MFA                string            `yaml:"mfa"`
	PasswordPolicy     *SeedPolicy       `yaml:"passwordPolicy"`
	RequiredAttributes []string          `yaml:"requiredAttributes"`
	PreventEnumeration bool              `yaml:"preventEnumeration"`
	AliasAttributes    []string          `yaml:"aliasAttributes"`
	CustomAttributes   []SeedCustomAttr  `yaml:"customAttributes"`
	Tags               map[string]string `yaml:"tags"`
	DeviceTracking     bool              `yaml:"deviceTracking"`
	DeviceChallenge    bool              `yaml:"deviceChallenge"`
	SmsMFA             bool              `yaml:"smsMfa"`
	LambdaWebhooks     map[string]string `yaml:"lambdaWebhooks"`
	HostedUICouleur    string            `yaml:"hostedUiCouleur"`
	HostedUILogoURL    string            `yaml:"hostedUiLogoUrl"`
	IdentityProviders  []SeedIdP         `yaml:"identityProviders"`
	Clients            []SeedClient      `yaml:"clients"`
	Groups             []SeedGroup       `yaml:"groups"`
	Users              []SeedUser        `yaml:"users"`
}
type SeedCustomAttr struct {
	Name      string `yaml:"name"`
	DataType  string `yaml:"dataType"`
	Mutable   *bool  `yaml:"mutable"`
	MinLength int    `yaml:"minLength"`
	MaxLength int    `yaml:"maxLength"`
}
type SeedPolicy struct {
	MinimumLength    int  `yaml:"minimumLength"`
	RequireUppercase bool `yaml:"requireUppercase"`
	RequireLowercase bool `yaml:"requireLowercase"`
	RequireNumbers   bool `yaml:"requireNumbers"`
	RequireSymbols   bool `yaml:"requireSymbols"`
}
type SeedClient struct {
	ID                         string   `yaml:"id"`
	Name                       string   `yaml:"name"`
	Secret                     string   `yaml:"secret"`
	GenerateSecret             bool     `yaml:"generateSecret"`
	ExplicitAuthFlows          []string `yaml:"explicitAuthFlows"`
	AccessTokenValidityMin     int      `yaml:"accessTokenValidityMinutes"`
	IDTokenValidityMin         int      `yaml:"idTokenValidityMinutes"`
	RefreshTokenValidityDays   int      `yaml:"refreshTokenValidityDays"`
	CallbackURLs               []string `yaml:"callbackUrls"`
	LogoutURLs                 []string `yaml:"logoutUrls"`
	AllowedOAuthFlows          []string `yaml:"allowedOAuthFlows"`
	AllowedOAuthScopes         []string `yaml:"allowedOAuthScopes"`
	SupportedIdentityProviders []string `yaml:"supportedIdentityProviders"`
	OAuthConsentement          bool     `yaml:"oauthConsentement"`
}

// Un groupe seedé peut être une simple chaîne ou un objet.
type SeedGroup struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Precedence  int    `yaml:"precedence"`
}

func (g *SeedGroup) UnmarshalYAML(value *yaml.Node) error {
	if value.Kind == yaml.ScalarNode {
		g.Name = value.Value
		return nil
	}
	type brut SeedGroup
	return value.Decode((*brut)(g))
}

type SeedUser struct {
	Username   string            `yaml:"username"`
	Email      string            `yaml:"email"`
	Password   string            `yaml:"password"`
	Name       string            `yaml:"name"`
	Attributes map[string]string `yaml:"attributes"`
	Groups     []string          `yaml:"groups"`
	Confirmed  *bool             `yaml:"confirmed"`
	Enabled    *bool             `yaml:"enabled"`
	TOTP       bool              `yaml:"totp"`
	TOTPSecret string            `yaml:"totpSecret"`
	Phone      string            `yaml:"phone"`
	SMS        bool              `yaml:"sms"`
}

func ChargerSeed(chemin string) (*Seed, error) {
	contenu, err := os.ReadFile(chemin)
	if err != nil {
		return nil, fmt.Errorf("seed illisible : %w", err)
	}
	return ParserSeed(contenu)
}

func ParserSeed(contenu []byte) (*Seed, error) {
	dec := yaml.NewDecoder(bytes.NewReader(contenu))
	dec.KnownFields(true)
	var seed Seed
	if err := dec.Decode(&seed); err != nil {
		return nil, fmt.Errorf("seed YAML invalide : %w", err)
	}
	return &seed, nil
}

type ResultatSeed struct {
	Pools, Clients, Groupes, Utilisateurs int
	SecretsGeneres                        []string // messages à journaliser une fois
}

// AppliquerSeed : idempotent, crée le manquant, préserve l'existant.
func (s *Service) AppliquerSeed(seed *Seed) (*ResultatSeed, error) {
	s.appliquerDefauts()
	if seed.Reset {
		if err := s.Stockage.Reset(); err != nil {
			return nil, err
		}
	}
	resultat := &ResultatSeed{}
	for _, sp := range seed.Pools {
		if sp.Name == "" {
			return nil, fmt.Errorf("seed : un pool sans nom")
		}
		region := sp.Region
		if region == "" {
			region = "eu-west-3"
		}
		poolID := sp.ID
		if poolID == "" {
			suffixe, err := s.identifiant(6)
			if err != nil {
				return nil, err
			}
			poolID = region + "_" + suffixe
		}
		politique := PolitiqueDefaut()
		if sp.PasswordPolicy != nil {
			politique = PolitiqueMotDePasse(*sp.PasswordPolicy)
			if politique.MinimumLength == 0 {
				politique.MinimumLength = 8
			}
		}
		mfa := strings.ToUpper(sp.MFA)
		if mfa == "" {
			mfa = "OPTIONAL"
		}
		if mfa != "OFF" && mfa != "OPTIONAL" && mfa != "ON" {
			return nil, fmt.Errorf("seed : mfa %q invalide pour le pool %s (OFF/OPTIONAL/ON)", sp.MFA, sp.Name)
		}
		pool, err := s.Stockage.GetPool(poolID)
		if err != nil {
			return nil, err
		}
		if pool == nil {
			// Retrouver un pool existant par nom pour l'idempotence sans ID imposé.
			pools, _ := s.Stockage.ListPools()
			for _, p := range pools {
				if p.Name == sp.Name {
					pool = p
					poolID = p.ID
					break
				}
			}
		}
		if pool == nil {
			pool = &Pool{ID: poolID, Name: sp.Name, Region: region, MFA: mfa,
				PasswordPolicy: politique, RequiredAttributes: sp.RequiredAttributes,
				PreventEnumeration: sp.PreventEnumeration,
				AliasAttributes:    sp.AliasAttributes, Tags: sp.Tags,
				DeviceTracking: sp.DeviceTracking, DeviceChallenge: sp.DeviceChallenge,
				SmsMFAEnabled: sp.SmsMFA, LambdaWebhooks: sp.LambdaWebhooks,
				HostedUICouleur: sp.HostedUICouleur, HostedUILogoURL: sp.HostedUILogoURL,
				CreatedAt: s.Horloge.Maintenant()}
			for _, ca := range sp.CustomAttributes {
				mutable := true
				if ca.Mutable != nil {
					mutable = *ca.Mutable
				}
				pool.CustomAttributes = append(pool.CustomAttributes, SchemaAttribut{
					Name: strings.TrimPrefix(ca.Name, "custom:"), DataType: ca.DataType,
					Mutable: mutable, MinLength: ca.MinLength, MaxLength: ca.MaxLength})
			}
			if err := s.Stockage.PutPool(pool); err != nil {
				return nil, err
			}
			resultat.Pools++
		}
		if _, _, err := s.ClePool(pool.ID); err != nil {
			return nil, err
		}
		for _, sc := range sp.Clients {
			if sc.Name == "" {
				return nil, fmt.Errorf("seed : un client sans nom dans le pool %s", sp.Name)
			}
			existants, _ := s.Stockage.ListClients(pool.ID)
			var client *Client
			for _, c := range existants {
				if (sc.ID != "" && c.ID == sc.ID) || c.Name == sc.Name {
					client = c
					break
				}
			}
			if client != nil {
				continue
			}
			clientID := sc.ID
			if clientID == "" {
				id, err := s.identifiant(19)
				if err != nil {
					return nil, err
				}
				clientID = strings.ReplaceAll(id, "-", "a")
				clientID = strings.ReplaceAll(clientID, "_", "b")
			}
			flows := sc.ExplicitAuthFlows
			if len(flows) == 0 {
				flows = []string{"ALLOW_USER_PASSWORD_AUTH", "ALLOW_REFRESH_TOKEN_AUTH", "ALLOW_USER_SRP_AUTH", "ALLOW_ADMIN_USER_PASSWORD_AUTH"}
			}
			client = &Client{ID: clientID, PoolID: pool.ID, Name: sc.Name, Flows: flows,
				AccessTTLMin: sc.AccessTokenValidityMin, IDTTLMin: sc.IDTokenValidityMin,
				RefreshTTLD:  sc.RefreshTokenValidityDays,
				CallbackURLs: sc.CallbackURLs, LogoutURLs: sc.LogoutURLs,
				AllowedOAuthFlows: sc.AllowedOAuthFlows, AllowedOAuthScopes: sc.AllowedOAuthScopes,
				SupportedIdentityProviders: sc.SupportedIdentityProviders,
				OAuthConsentement:          sc.OAuthConsentement}
			secret := sc.Secret
			if secret == "" && sc.GenerateSecret {
				genere, err := s.identifiant(36)
				if err != nil {
					return nil, err
				}
				secret = genere
				resultat.SecretsGeneres = append(resultat.SecretsGeneres,
					fmt.Sprintf("client %s (%s) secret généré, affiché une fois : %s", sc.Name, clientID, secret))
			}
			if secret != "" {
				enc, err := s.Chiffreur.Chiffrer(s.Alea, secret)
				if err != nil {
					return nil, err
				}
				client.SecretEnc = enc
			}
			if err := s.Stockage.PutClient(client); err != nil {
				return nil, err
			}
			resultat.Clients++
		}
		for _, sg := range sp.Groups {
			groupes, _ := s.Stockage.ListGroupes(pool.ID)
			trouve := false
			for _, g := range groupes {
				if g.Name == sg.Name {
					trouve = true
				}
			}
			if !trouve {
				if err := s.Stockage.PutGroupe(&Groupe{PoolID: pool.ID, Name: sg.Name,
					Description: sg.Description, Precedence: sg.Precedence}); err != nil {
					return nil, err
				}
				resultat.Groupes++
			}
		}
		for _, su := range sp.Users {
			username := NormaliserUsername(su.Username)
			if username == "" {
				username = NormaliserUsername(su.Email)
			}
			if username == "" || su.Password == "" {
				return nil, fmt.Errorf("seed : utilisateur sans email/username ou mot de passe dans le pool %s", sp.Name)
			}
			if err := ValiderPolitique(pool.PasswordPolicy, su.Password); err != nil {
				return nil, fmt.Errorf("seed : mot de passe de %s refusé par la politique du pool : %w", username, err)
			}
			for _, requis := range pool.RequiredAttributes {
				if su.Attributes[requis] == "" && !(requis == "email" && su.Email != "") && !(requis == "name" && su.Name != "") {
					return nil, fmt.Errorf("seed : attribut requis %s manquant pour %s", requis, username)
				}
			}
			existant, err := s.Stockage.GetUtilisateur(pool.ID, username)
			if err != nil {
				return nil, err
			}
			if existant != nil {
				continue // préserver l'existant, mots de passe modifiés inclus
			}
			sub, err := s.uuid()
			if err != nil {
				return nil, err
			}
			attributs := map[string]string{}
			for k, v := range su.Attributes {
				attributs[k] = v
			}
			if su.Email != "" {
				attributs["email"] = NormaliserUsername(su.Email)
			} else if strings.Contains(username, "@") {
				attributs["email"] = username
			}
			if su.Name != "" {
				attributs["name"] = su.Name
			}
			if su.Phone != "" {
				attributs["phone_number"] = su.Phone
				attributs["phone_number_verified"] = "true"
			}
			attributs["sub"] = sub
			confirme := true
			if su.Confirmed != nil {
				confirme = *su.Confirmed
			}
			active := true
			if su.Enabled != nil {
				active = *su.Enabled
			}
			statut := "CONFIRMED"
			if !confirme {
				statut = "UNCONFIRMED"
			}
			if confirme && attributs["email"] != "" {
				attributs["email_verified"] = "true"
			}
			maintenant := s.Horloge.Maintenant()
			u := &Utilisateur{Sub: sub, PoolID: pool.ID, Username: username, Status: statut,
				Enabled: active, Attributes: attributs, Groups: su.Groups,
				CreatedAt: maintenant, UpdatedAt: maintenant}
			if err := s.definirMotDePasse(u, su.Password); err != nil {
				return nil, err
			}
			if su.TOTP || su.TOTPSecret != "" {
				secret := su.TOTPSecret
				if secret == "" {
					secret, err = NouveauSecretTOTP(s.Alea)
					if err != nil {
						return nil, err
					}
					resultat.SecretsGeneres = append(resultat.SecretsGeneres,
						fmt.Sprintf("TOTP pré-enrôlé pour %s, secret affiché une fois : %s", username, secret))
				}
				enc, err := s.Chiffreur.Chiffrer(s.Alea, secret)
				if err != nil {
					return nil, err
				}
				u.TOTPSecretEnc = enc
				u.TOTPVerified = true
				u.TOTPEnabled = true
				u.TOTPPreferred = true
			}
			if su.SMS {
				u.SMSEnabled = true
				u.SMSPreferred = !u.TOTPEnabled
			}
			if err := s.Stockage.PutUtilisateur(u); err != nil {
				return nil, err
			}
			resultat.Utilisateurs++
		}
		for _, sidp := range sp.IdentityProviders {
			if existant, _ := s.DescribeIdentityProvider(pool.ID, sidp.Name); existant == nil {
				typ := sidp.Type
				if typ == "" {
					typ = "OIDC"
				}
				if _, err := s.CreateIdentityProvider(pool.ID, sidp.Name, typ,
					sidp.Details, sidp.AttributeMapping, nil); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, sip := range seed.IdentityPools {
		existants, _, _ := s.ListIdentityPools(60, "")
		trouve := false
		for _, ip := range existants {
			if ip.Name == sip.Name {
				trouve = true
			}
		}
		if trouve {
			continue
		}
		ip, err := s.CreateIdentityPool(sip.Name, sip.AllowUnauthenticated, nil)
		if err != nil {
			return nil, err
		}
		var regles []RegleRole
		for _, r := range sip.RoleRules {
			regles = append(regles, RegleRole{Claim: r.Claim, Value: r.Value, Role: r.Role})
		}
		if _, err := s.SetIdentityPoolRoles(ip.ID, sip.AuthenticatedRole, sip.UnauthenticatedRole, regles); err != nil {
			return nil, err
		}
	}
	return resultat, nil
}
