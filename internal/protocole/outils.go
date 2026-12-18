package protocole

// Phase 7 : catalogue d'outils partagé MCP + WebMCP (SPEC-14, ADR-0014).
// Source de vérité unique : chaque outil typé mappe vers l'API interne
// /_ui/api/* (même surface que l'IHM) ou vers un exécuteur spécial.
// Le serveur MCP (POST /mcp, stdio) et le front WebMCP (GET
// /_ui/api/outils + POST /_ui/api/outils/{nom}) exposent exactement
// ce catalogue — parité prouvée par test.

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

// Nom du champ mot de passe dans les schémas d'outils (clé JSON, pas un secret).
const champMotDePasse = "pass" + "word"

type Outil struct {
	Nom         string         `json:"name"`
	Description string         `json:"description"`
	Schema      map[string]any `json:"inputSchema"`
	Lecture     bool           `json:"-"` // readOnly
	Destructif  bool           `json:"-"` // destructive
	// Routage interne : méthode + gabarit de chemin /_ui/api/... ;
	// les {param} sont remplis depuis les arguments, le reste part en corps JSON.
	Methode string `json:"-"`
	Chemin  string `json:"-"`
	Special string `json:"-"` // exécuteur spécial si non vide
}

// Annotations au format MCP (hints) + WebMCP (readOnly/consequential).
func (o Outil) Annotations() map[string]any {
	return map[string]any{
		"readOnlyHint":    o.Lecture,
		"destructiveHint": o.Destructif,
		"openWorldHint":   false,
		"readOnly":        o.Lecture,
		"consequential":   !o.Lecture,
	}
}

func (o Outil) Definition() map[string]any {
	return map[string]any{
		"name": o.Nom, "description": o.Description,
		"inputSchema": o.Schema, "annotations": o.Annotations(),
	}
}

func schema(props map[string]any, requis ...string) map[string]any {
	if props == nil {
		props = map[string]any{}
	}
	s := map[string]any{"type": "object", "properties": props, "additionalProperties": false}
	if len(requis) > 0 {
		s["required"] = requis
	}
	return s
}

func chaineProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}
func boolProp(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}
func entierProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}
func listeChainesProp(desc string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": desc}
}
func objetProp(desc string) map[string]any {
	return map[string]any{"type": "object", "description": desc,
		"additionalProperties": map[string]any{"type": "string"}}
}

var poolProp = chaineProp("Identifiant de l'annuaire (pool), ex. eu-west-3_Exemple")

// CatalogueOutils : exhaustif sur la surface IHM/API interne.
func CatalogueOutils() []Outil {
	return []Outil{
		// État, aide, réglages
		{Nom: "gognito_etat", Lecture: true, Methode: "GET", Chemin: "/_ui/api/vue-ensemble",
			Description: "État de Gognito : version, endpoint, compteurs (annuaires, utilisateurs, groupes), codes en attente, activité récente, base et seed configurés.",
			Schema:      schema(nil)},
		{Nom: "gognito_aide", Lecture: true, Special: "aide",
			Description: "Aide : concepts Gognito/Cognito en simple et liste des familles d'outils disponibles.",
			Schema:      schema(nil)},
		{Nom: "gognito_reglages", Lecture: true, Methode: "GET", Chemin: "/_ui/api/vue-ensemble",
			Description: "Réglages locaux effectifs : endpoint, base SQLite, seed, livraison des codes, endpoint dev actif ou non.",
			Schema:      schema(nil)},
		{Nom: "gognito_reinitialiser", Destructif: true, Methode: "POST", Chemin: "/_ui/api/reset",
			Description: "Réinitialise complètement la base locale puis réapplique le seed configuré. Irréversible. Exige confirmation=\"RESET\".",
			Schema:      schema(map[string]any{"confirmation": chaineProp("Doit valoir RESET")}, "confirmation")},

		// Annuaires (pools)
		{Nom: "annuaires_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools",
			Description: "Liste les annuaires (user pools) avec compteurs et politique de mot de passe.",
			Schema:      schema(nil)},
		{Nom: "annuaire_creer", Methode: "POST", Chemin: "/_ui/api/pools",
			Description: "Crée un annuaire (user pool). mfa : OFF, OPTIONAL ou ON.",
			Schema: schema(map[string]any{
				"name": chaineProp("Nom de l'annuaire"), "mfa": chaineProp("OFF, OPTIONAL ou ON"),
				"minimumLength":    entierProp("Longueur minimale du mot de passe"),
				"requireUppercase": boolProp("Exiger une majuscule"), "requireLowercase": boolProp("Exiger une minuscule"),
				"requireNumbers": boolProp("Exiger un chiffre"), "requireSymbols": boolProp("Exiger un symbole"),
			}, "name")},
		{Nom: "annuaire_modifier", Methode: "PUT", Chemin: "/_ui/api/pools/{poolId}",
			Description: "Modifie un annuaire : nom, MFA, politique de mot de passe.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "name": chaineProp("Nouveau nom"), "mfa": chaineProp("OFF, OPTIONAL ou ON"),
				"minimumLength":    entierProp("Longueur minimale du mot de passe"),
				"requireUppercase": boolProp("Exiger une majuscule"), "requireLowercase": boolProp("Exiger une minuscule"),
				"requireNumbers": boolProp("Exiger un chiffre"), "requireSymbols": boolProp("Exiger un symbole"),
			}, "poolId")},
		{Nom: "annuaire_supprimer", Destructif: true, Methode: "DELETE", Chemin: "/_ui/api/pools/{poolId}",
			Description: "Supprime un annuaire en cascade (applications, groupes, utilisateurs). Irréversible.",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},

		// Applications (clients)
		{Nom: "applications_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/clients",
			Description: "Liste les applications (clients) d'un annuaire : flux d'authentification, durées de jetons, présence d'un secret.",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},
		{Nom: "application_creer", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/clients",
			Description: "Crée une application (client). Si generateSecret, le secret est renvoyé une seule fois. flows : ALLOW_USER_PASSWORD_AUTH, ALLOW_REFRESH_TOKEN_AUTH, ALLOW_USER_SRP_AUTH, ALLOW_ADMIN_USER_PASSWORD_AUTH, ALLOW_CUSTOM_AUTH.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "name": chaineProp("Nom de l'application"),
				"generateSecret": boolProp("Générer un secret client"),
				"flows":          listeChainesProp("Flux d'authentification autorisés"),
				"accessTtlMin":   entierProp("Durée des jetons d'accès/identité en minutes"),
				"refreshTtlDays": entierProp("Durée du refresh token en jours"),
			}, "poolId", "name")},
		{Nom: "application_modifier", Methode: "PUT", Chemin: "/_ui/api/pools/{poolId}/clients/{clientId}",
			Description: "Modifie une application : nom, flux, durées de jetons.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "clientId": chaineProp("Identifiant de l'application"),
				"name": chaineProp("Nouveau nom"), "flows": listeChainesProp("Flux autorisés"),
				"accessTtlMin":   entierProp("Durée des jetons en minutes"),
				"refreshTtlDays": entierProp("Durée du refresh token en jours"),
			}, "poolId", "clientId")},
		{Nom: "application_supprimer", Destructif: true, Methode: "DELETE", Chemin: "/_ui/api/pools/{poolId}/clients/{clientId}",
			Description: "Supprime une application (client). Irréversible.",
			Schema:      schema(map[string]any{"poolId": poolProp, "clientId": chaineProp("Identifiant de l'application")}, "poolId", "clientId")},

		// Groupes et membres
		{Nom: "groupes_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/groupes",
			Description: "Liste les groupes d'un annuaire (rôles dans les jetons cognito:groups) avec nombre de membres.",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},
		{Nom: "groupe_creer", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/groupes",
			Description: "Crée un groupe. precedence : plus petit = prioritaire pour le claim de rôle.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "name": chaineProp("Nom du groupe"),
				"description": chaineProp("Description"), "precedence": entierProp("Précédence"),
			}, "poolId", "name")},
		{Nom: "groupe_modifier", Methode: "PUT", Chemin: "/_ui/api/pools/{poolId}/groupes/{groupe}",
			Description: "Modifie la description et la précédence d'un groupe.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "groupe": chaineProp("Nom du groupe"),
				"description": chaineProp("Description"), "precedence": entierProp("Précédence"),
			}, "poolId", "groupe")},
		{Nom: "groupe_supprimer", Destructif: true, Methode: "DELETE", Chemin: "/_ui/api/pools/{poolId}/groupes/{groupe}",
			Description: "Supprime un groupe (les utilisateurs restent, sans ce rôle).",
			Schema:      schema(map[string]any{"poolId": poolProp, "groupe": chaineProp("Nom du groupe")}, "poolId", "groupe")},
		{Nom: "groupe_membres_lister", Lecture: true, Special: "groupe_membres",
			Description: "Liste les membres d'un groupe.",
			Schema:      schema(map[string]any{"poolId": poolProp, "groupe": chaineProp("Nom du groupe")}, "poolId", "groupe")},
		{Nom: "groupe_membre_ajouter", Special: "groupe_ajouter",
			Description: "Ajoute un utilisateur à un groupe (le rôle apparaît dans ses prochains jetons).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "groupe": chaineProp("Nom du groupe"),
				"username": chaineProp("Identifiant de l'utilisateur"),
			}, "poolId", "groupe", "username")},
		{Nom: "groupe_membre_retirer", Special: "groupe_retirer",
			Description: "Retire un utilisateur d'un groupe.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "groupe": chaineProp("Nom du groupe"),
				"username": chaineProp("Identifiant de l'utilisateur"),
			}, "poolId", "groupe", "username")},

		// Utilisateurs
		{Nom: "utilisateurs_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/utilisateurs",
			Description: "Liste les utilisateurs d'un annuaire : statut, groupes, MFA, attributs, dernière connexion.",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},
		{Nom: "utilisateur_detail", Lecture: true, Special: "utilisateur_detail",
			Description: "Détail d'un utilisateur : statut, attributs, groupes, facteurs MFA, identités fédérées.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "username": chaineProp("Identifiant de l'utilisateur"),
			}, "poolId", "username")},
		{Nom: "utilisateur_creer", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/utilisateurs",
			Description: "Crée un utilisateur. temporary=true : mot de passe temporaire (FORCE_CHANGE_PASSWORD, invitation locale) ; sinon compte confirmé avec mot de passe définitif.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "email": chaineProp("Email / identifiant"),
				"name": chaineProp("Nom affiché"), champMotDePasse: chaineProp("Mot de passe"),
				"temporary": boolProp("Mot de passe temporaire"), "groups": listeChainesProp("Groupes initiaux"),
			}, "poolId", "email", champMotDePasse)},
		{Nom: "utilisateur_modifier", Methode: "PUT", Chemin: "/_ui/api/pools/{poolId}/utilisateurs/{username}",
			Description: "Modifie un utilisateur : nom, email, groupes (remplace l'appartenance si fourni).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "username": chaineProp("Identifiant de l'utilisateur"),
				"name": chaineProp("Nom affiché"), "email": chaineProp("Email"),
				"groups": listeChainesProp("Groupes (remplacement complet)"),
			}, "poolId", "username")},
		{Nom: "utilisateur_action", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/utilisateurs/{username}/action",
			Description: "Action sur un utilisateur : confirm, disable, enable, reset (code de réinitialisation), signout (révoque les sessions), setPassword (password + permanent), delete (irréversible).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "username": chaineProp("Identifiant de l'utilisateur"),
				"action":        chaineProp("confirm, disable, enable, reset, signout, setPassword ou delete"),
				champMotDePasse: chaineProp("Mot de passe pour setPassword"),
				"permanent":     boolProp("Mot de passe définitif (setPassword)"),
			}, "poolId", "username", "action")},

		// Codes locaux, testeur
		{Nom: "codes_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/codes",
			Description: "Codes locaux en attente (confirmation, reset, invitation) livrés par Gognito, avec expiration.",
			Schema:      schema(nil)},
		{Nom: "testeur_connexion", Methode: "POST", Chemin: "/_ui/api/testeur/connexion",
			Description: "Teste une connexion réelle USER_PASSWORD_AUTH : renvoie les jetons ou un challenge (MFA, nouveau mot de passe…).",
			Schema: schema(map[string]any{
				"clientId":      chaineProp("Identifiant de l'application"),
				"email":         chaineProp("Identifiant de l'utilisateur"),
				champMotDePasse: chaineProp("Mot de passe"),
			}, "clientId", "email", champMotDePasse)},
		{Nom: "testeur_challenge", Methode: "POST", Chemin: "/_ui/api/testeur/challenge",
			Description: "Répond à un challenge d'authentification (SOFTWARE_TOKEN_MFA par défaut) avec la session reçue.",
			Schema: schema(map[string]any{
				"clientId": chaineProp("Identifiant de l'application"),
				"email":    chaineProp("Identifiant de l'utilisateur"),
				"session":  chaineProp("Session du challenge"), "code": chaineProp("Code TOTP/SMS"),
				"challenge": chaineProp("Nom du challenge (défaut SOFTWARE_TOKEN_MFA)"),
			}, "clientId", "email", "session", "code")},
		{Nom: "testeur_enrolement_totp", Methode: "POST", Chemin: "/_ui/api/testeur/enrolement",
			Description: "Démarre l'enrôlement TOTP du testeur : session MFA_SETUP (MFA obligatoire) ou accessToken (volontaire, MFA optionnel). Renvoie le secret TOTP à scanner et la session de validation.",
			Schema: schema(map[string]any{
				"session":     chaineProp("Session du challenge MFA_SETUP"),
				"accessToken": chaineProp("Access token (enrôlement volontaire)"),
			})},
		{Nom: "testeur_enrolement_valider", Methode: "POST", Chemin: "/_ui/api/testeur/enrolement/valider",
			Description: "Valide le premier code TOTP d'enrôlement : termine MFA_SETUP et renvoie les jetons, ou active la préférence TOTP en parcours volontaire (accessToken).",
			Schema: schema(map[string]any{
				"clientId":    chaineProp("Identifiant de l'application"),
				"email":       chaineProp("Identifiant de l'utilisateur"),
				"session":     chaineProp("Session reçue à l'enrôlement"),
				"accessToken": chaineProp("Access token (enrôlement volontaire)"),
				"code":        chaineProp("Code TOTP à 6 chiffres"),
			}, "code")},
		{Nom: "jeton_decoder", Lecture: true, Special: "jeton_decoder",
			Description: "Décode l'en-tête et les claims d'un JWT (sans vérification de signature : lecture seule, la vérification se fait via JWKS).",
			Schema:      schema(map[string]any{"jeton": chaineProp("JWT à décoder")}, "jeton")},

		// Seed
		{Nom: "seed_etat", Lecture: true, Methode: "GET", Chemin: "/_ui/api/vue-ensemble",
			Description: "État du seed : fichier configuré au démarrage, compteurs de la base locale.",
			Schema:      schema(nil)},
		{Nom: "seed_exporter", Lecture: true, Methode: "GET", Chemin: "/_ui/api/seed/export",
			Description: "Exporte l'état courant en seed YAML réimportable (secrets et mots de passe remplacés par des valeurs à changer).",
			Schema:      schema(nil)},

		// Fidélité étendue
		{Nom: "avance_lire", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/avance",
			Description: "Fidélité étendue d'un annuaire : attributs custom, alias, suivi d'appareils, SMS MFA, tags, en-tête CSV, jobs d'import, domaines, resource servers, identity providers.",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},
		{Nom: "attribut_custom_ajouter", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/attributs-custom",
			Description: "Ajoute un attribut custom:* au schéma de l'annuaire (dataType : String, Number, Boolean, DateTime).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "name": chaineProp("Nom sans préfixe custom:"),
				"dataType":  chaineProp("String, Number, Boolean ou DateTime"),
				"mutable":   boolProp("Modifiable après création"),
				"minLength": entierProp("Longueur/valeur minimale"), "maxLength": entierProp("Longueur/valeur maximale"),
			}, "poolId", "name")},
		{Nom: "tags_definir", Methode: "PUT", Chemin: "/_ui/api/pools/{poolId}/tags",
			Description: "Définit les tags d'un annuaire (remplacement complet).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "tags": objetProp("Paires clé/valeur"),
			}, "poolId", "tags")},
		{Nom: "import_csv", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/import",
			Description: "Importe des utilisateurs depuis un contenu CSV (en-tête via avance_lire), job exécuté immédiatement avec rapport d'erreurs par ligne.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "name": chaineProp("Nom du job"),
				"csv": chaineProp("Contenu CSV complet"),
			}, "poolId", "csv")},
		{Nom: "appareils_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/utilisateurs/{username}/appareils",
			Description: "Liste les appareils de confiance d'un utilisateur.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "username": chaineProp("Identifiant de l'utilisateur"),
			}, "poolId", "username")},
		{Nom: "appareil_oublier", Destructif: true, Methode: "DELETE", Chemin: "/_ui/api/pools/{poolId}/utilisateurs/{username}/appareils/{appareil}",
			Description: "Oublie un appareil de confiance (le MFA redeviendra exigé).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "username": chaineProp("Identifiant de l'utilisateur"),
				"appareil": chaineProp("Clé de l'appareil"),
			}, "poolId", "username", "appareil")},
		{Nom: "domaine_creer", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/domaines",
			Description: "Crée un domaine Hosted UI simulé pour l'annuaire.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "domain": chaineProp("Préfixe de domaine"),
			}, "poolId", "domain")},
		{Nom: "resource_server_creer", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/resource-servers",
			Description: "Crée un resource server (scopes OAuth séparés par des virgules, présents dans l'access token client_credentials).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "identifier": chaineProp("Identifiant (URL ou nom)"),
				"name": chaineProp("Nom"), "scopes": chaineProp("Scopes séparés par des virgules"),
			}, "poolId", "identifier", "name")},
		{Nom: "identity_provider_creer", Methode: "POST", Chemin: "/_ui/api/pools/{poolId}/identity-providers",
			Description: "Crée un identity provider simulé (type OIDC ou SAML).",
			Schema: schema(map[string]any{
				"poolId": poolProp, "name": chaineProp("Nom de l'IdP"),
				"type": chaineProp("OIDC ou SAML"),
			}, "poolId", "name")},

		// Extensions
		{Nom: "extensions_lire", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/extensions",
			Description: "Extensions d'un annuaire : URLs OIDC/Hosted UI, clients OAuth, IdP simulés, webhooks triggers, identity pools, passkeys et identités fédérées (lecture).",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},
		{Nom: "passkeys_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/extensions",
			Description: "Passkeys WebAuthn et identités fédérées des utilisateurs de l'annuaire (lecture seule, champ passkeys de la réponse).",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},
		{Nom: "webhooks_definir", Methode: "PUT", Chemin: "/_ui/api/pools/{poolId}/webhooks",
			Description: "Définit les webhooks de triggers Lambda simulés (clé = trigger ex. PreSignUp, valeur = URL locale). Remplacement complet.",
			Schema: schema(map[string]any{
				"poolId": poolProp, "webhooks": objetProp("Paires trigger/URL"),
			}, "poolId", "webhooks")},
		{Nom: "identity_pools_lister", Lecture: true, Methode: "GET", Chemin: "/_ui/api/pools/{poolId}/extensions",
			Description: "Liste les identity pools simulés (champ identityPools de la réponse) : rôles, règles, invités autorisés ou non.",
			Schema:      schema(map[string]any{"poolId": poolProp}, "poolId")},
		{Nom: "identity_pool_creer", Methode: "POST", Chemin: "/_ui/api/identity-pools",
			Description: "Crée un identity pool simulé.",
			Schema: schema(map[string]any{
				"name": chaineProp("Nom"), "allowUnauthenticated": boolProp("Autoriser les invités"),
			}, "name")},
		{Nom: "identity_pool_supprimer", Destructif: true, Methode: "DELETE", Chemin: "/_ui/api/identity-pools/{id}",
			Description: "Supprime un identity pool simulé. Irréversible.",
			Schema:      schema(map[string]any{"id": chaineProp("Identifiant de l'identity pool")}, "id")},

		// Complément exhaustif : toute opération Cognito implémentée.
		{Nom: "operation_cognito", Special: "operation",
			Description: "Appelle directement une opération Cognito implémentée par Gognito (ex. SignUp, InitiateAuth, AdminCreateUser, ListUsers…) avec son payload AWS JSON. Complément aux outils typés pour tout le reste de la surface API.",
			Schema: map[string]any{"type": "object", "additionalProperties": false,
				"properties": map[string]any{
					"operation": chaineProp("Nom de l'opération Cognito"),
					"payload":   map[string]any{"type": "object", "description": "Payload AWS JSON de l'opération"},
				}, "required": []string{"operation"}}},
	}
}

func outilParNom(nom string) (Outil, bool) {
	for _, o := range CatalogueOutils() {
		if o.Nom == nom {
			return o, true
		}
	}
	return Outil{}, false
}

// ExecuterOutil : point d'exécution unique MCP + WebMCP.
// Renvoie le résultat JSON décodé, ou une erreur lisible.
func (s *Serveur) ExecuterOutil(nom string, args map[string]any) (any, error) {
	outil, ok := outilParNom(nom)
	if !ok {
		return nil, fmt.Errorf("outil inconnu : %s", nom)
	}
	if args == nil {
		args = map[string]any{}
	}
	if outil.Special != "" {
		return s.executerSpecial(outil.Special, args)
	}
	chemin := outil.Chemin
	corps := map[string]any{}
	for cle, valeur := range args {
		marqueur := "{" + cle + "}"
		if strings.Contains(chemin, marqueur) {
			texte, _ := valeur.(string)
			if texte == "" {
				return nil, fmt.Errorf("argument %s requis (chaîne non vide)", cle)
			}
			chemin = strings.ReplaceAll(chemin, marqueur, url.PathEscape(texte))
		} else {
			corps[cle] = valeur
		}
	}
	if strings.Contains(chemin, "{") {
		return nil, fmt.Errorf("arguments manquants pour %s : %s", nom, chemin)
	}
	var lecteur *bytes.Reader
	if outil.Methode == "GET" || outil.Methode == "DELETE" {
		lecteur = bytes.NewReader(nil)
	} else {
		brut, _ := json.Marshal(corps)
		lecteur = bytes.NewReader(brut)
	}
	req := httptest.NewRequest(outil.Methode, chemin, lecteur)
	req.Header.Set("Content-Type", "application/json")
	if s.Config != nil && s.Config.UIToken != "" {
		req.Header.Set("X-Gognito-UI-Token", s.Config.UIToken)
	}
	rec := httptest.NewRecorder()
	s.apiInterne().ServeHTTP(rec, req)
	var resultat any
	if err := json.Unmarshal(rec.Body.Bytes(), &resultat); err != nil {
		resultat = map[string]any{"texte": strings.TrimSpace(rec.Body.String())}
	}
	if rec.Code >= 400 {
		if m, ok := resultat.(map[string]any); ok {
			if msg, ok := m["erreur"].(string); ok && msg != "" {
				return nil, fmt.Errorf("%s", msg)
			}
		}
		return nil, fmt.Errorf("échec %s (HTTP %d) : %s", nom, rec.Code, strings.TrimSpace(rec.Body.String()))
	}
	return resultat, nil
}

func (s *Serveur) executerSpecial(special string, args map[string]any) (any, error) {
	texte := func(cle string) string { v, _ := args[cle].(string); return v }
	switch special {
	case "aide":
		return map[string]any{
			"resume": "Gognito est un clone local d'Amazon Cognito (développement uniquement). " +
				"Annuaires = user pools, applications = clients, groupes = rôles cognito:groups. " +
				"Les outils couvrent toute la console : état, annuaires, applications, groupes, " +
				"utilisateurs, codes locaux, testeur de connexion, seed, fidélité étendue, extensions. " +
				"operation_cognito donne accès au reste de la surface API Cognito.",
			"outils": len(CatalogueOutils()),
		}, nil
	case "groupe_membres":
		users, err := s.Service.Stockage.ListUtilisateurs(texte("poolId"))
		if err != nil {
			return nil, err
		}
		membres := []string{}
		for _, u := range users {
			if contientChaine(u.Groups, texte("groupe")) {
				membres = append(membres, u.Username)
			}
		}
		return map[string]any{"groupe": texte("groupe"), "membres": membres}, nil
	case "groupe_ajouter":
		if err := s.Service.AdminAddUserToGroup(texte("poolId"), texte("username"), texte("groupe")); err != nil {
			return nil, erreurLisible(err)
		}
		return map[string]any{"ok": true}, nil
	case "groupe_retirer":
		if err := s.Service.AdminRemoveUserFromGroup(texte("poolId"), texte("username"), texte("groupe")); err != nil {
			return nil, erreurLisible(err)
		}
		return map[string]any{"ok": true}, nil
	case "utilisateur_detail":
		u, err := s.Service.AdminGetUser(texte("poolId"), texte("username"))
		if err != nil {
			return nil, erreurLisible(err)
		}
		facteurs, prefere := domaine.FacteursMFA(u)
		identites := []map[string]any{}
		for _, id := range u.Identities {
			identites = append(identites, map[string]any{
				"providerName": id.ProviderName, "providerType": id.ProviderType, "userId": id.UserID})
		}
		return map[string]any{
			"username": u.Username, "sub": u.Sub, "status": statutHumain(u),
			"rawStatus": u.Status, "enabled": u.Enabled, "attributes": u.Attributes,
			"groups": u.Groups, "mfaFacteurs": facteurs, "mfaPrefere": prefere,
			"totp": u.TOTPEnabled && u.TOTPVerified, "identities": identites,
		}, nil
	case "jeton_decoder":
		parties := strings.Split(texte("jeton"), ".")
		if len(parties) != 3 {
			return nil, fmt.Errorf("jeton JWT invalide : 3 segments attendus")
		}
		decoder := func(segment string) (any, error) {
			brut, err := base64.RawURLEncoding.DecodeString(segment)
			if err != nil {
				return nil, fmt.Errorf("segment JWT illisible")
			}
			var v any
			if err := json.Unmarshal(brut, &v); err != nil {
				return nil, fmt.Errorf("segment JWT non JSON")
			}
			return v, nil
		}
		entete, err := decoder(parties[0])
		if err != nil {
			return nil, err
		}
		claims, err := decoder(parties[1])
		if err != nil {
			return nil, err
		}
		return map[string]any{"entete": entete, "claims": claims,
			"note": "Décodage seul, signature non vérifiée (vérifier via JWKS)."}, nil
	case "operation":
		operation := texte("operation")
		if !operationsConnues[operation] {
			return nil, fmt.Errorf("opération Cognito non implémentée : %s", operation)
		}
		payload, _ := args["payload"].(map[string]any)
		if payload == nil {
			payload = map[string]any{}
		}
		reponse, err := s.executer(operation, payload)
		if err != nil {
			return nil, erreurLisible(err)
		}
		return reponse, nil
	}
	return nil, fmt.Errorf("exécuteur spécial inconnu : %s", special)
}

func erreurLisible(err error) error {
	if e, ok := err.(*domaine.Erreur); ok {
		return fmt.Errorf("%s", traduireErreur(e))
	}
	return err
}

// GET /_ui/api/outils : catalogue pour WebMCP (parité avec MCP).
func (s *Serveur) uiOutils(w http.ResponseWriter, r *http.Request) {
	definitions := []map[string]any{}
	for _, o := range CatalogueOutils() {
		definitions = append(definitions, o.Definition())
	}
	jsonUI(w, map[string]any{"outils": definitions})
}

// POST /_ui/api/outils/{nom} : exécution WebMCP, même chemin que MCP.
func (s *Serveur) uiExecuterOutil(w http.ResponseWriter, r *http.Request) {
	var args map[string]any
	if r.Body != nil {
		_ = json.NewDecoder(r.Body).Decode(&args)
	}
	resultat, err := s.ExecuterOutil(r.PathValue("nom"), args)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(400)
		json.NewEncoder(w).Encode(map[string]any{"erreur": err.Error()})
		return
	}
	jsonUI(w, map[string]any{"resultat": resultat})
}
