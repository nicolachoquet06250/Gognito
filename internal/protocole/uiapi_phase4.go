package protocole

// API interne phase 4 : écran Extensions (Hosted UI/OIDC, IdP simulés,
// webhooks triggers, identity pools, passkeys).

import (
	"encoding/json"
	"net/http"
	"net/url"

	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

func (s *Serveur) uiExtensions(w http.ResponseWriter, r *http.Request) {
	poolID := r.PathValue("pool")
	pool, err := s.Service.Stockage.GetPool(poolID)
	if err != nil || pool == nil {
		http.Error(w, "pool introuvable", http.StatusNotFound)
		return
	}
	base := s.endpoint()
	clients, _ := s.Service.Stockage.ListClients(poolID)
	clientsOAuth := []map[string]any{}
	for _, c := range clients {
		clientsOAuth = append(clientsOAuth, map[string]any{
			"id": c.ID, "name": c.Name, "callbackUrls": listeOuVide(c.CallbackURLs),
			"logoutUrls": listeOuVide(c.LogoutURLs), "flows": listeOuVide(c.AllowedOAuthFlows),
			"scopes": listeOuVide(c.AllowedOAuthScopes), "consentement": c.OAuthConsentement,
			"loginUrl": base + "/login?client_id=" + url.QueryEscape(c.ID),
		})
	}
	idps, _, _ := s.Service.ListIdentityProviders(poolID, 60, "")
	idpsUI := []map[string]any{}
	for _, idp := range idps {
		entree := map[string]any{"name": idp.Name, "type": idp.Type}
		if idp.Type == "SAML" {
			entree["metadataUrl"] = base + "/saml/" + poolID + "/" + url.PathEscape(idp.Name) + "/metadata"
			entree["ssoUrl"] = base + "/saml/" + poolID + "/" + url.PathEscape(idp.Name) + "/sso"
		} else {
			entree["issuer"] = s.Service.EmetteurIdP(poolID, idp.Name)
			entree["discoveryUrl"] = base + "/idp/" + poolID + "/" + url.PathEscape(idp.Name) + "/.well-known/openid-configuration"
		}
		idpsUI = append(idpsUI, entree)
	}
	identityPools, _, _ := s.Service.ListIdentityPools(60, "")
	ipsUI := []map[string]any{}
	for _, ip := range identityPools {
		regles := []map[string]any{}
		for _, regle := range ip.RoleRules {
			regles = append(regles, map[string]any{
				"claim": regle.Claim, "value": regle.Value, "role": regle.Role})
		}
		ipsUI = append(ipsUI, map[string]any{
			"id": ip.ID, "name": ip.Name, "allowUnauthenticated": ip.AllowUnauthenticated,
			"authenticatedRole": ip.AuthenticatedRole, "unauthenticatedRole": ip.UnauthenticatedRole,
			"roleRules": regles})
	}
	utilisateurs, _ := s.Service.Stockage.ListUtilisateurs(poolID)
	passkeys := []map[string]any{}
	for _, u := range utilisateurs {
		creds, _ := s.Service.ListWebAuthnCredentials(u)
		for _, c := range creds {
			passkeys = append(passkeys, map[string]any{
				"username": u.Username, "credentialId": c.ID, "signCount": c.SignCount})
		}
		if len(u.Identities) > 0 {
			for _, id := range u.Identities {
				passkeys = append(passkeys, map[string]any{
					"username": u.Username, "federated": id.ProviderName + "/" + id.UserID})
			}
		}
	}
	jsonUI(w, map[string]any{
		"discoveryUrl":      base + "/" + poolID + "/.well-known/openid-configuration",
		"authorizeUrl":      base + "/oauth2/authorize",
		"tokenUrl":          base + "/oauth2/token",
		"userInfoUrl":       base + "/oauth2/userInfo",
		"logoutUrl":         base + "/logout",
		"clients":           clientsOAuth,
		"identityProviders": idpsUI,
		"webhooks":          mapOuVide(pool.LambdaWebhooks),
		"identityPools":     ipsUI,
		"passkeys":          passkeys,
	})
}

func (s *Serveur) uiWebhooks(w http.ResponseWriter, r *http.Request) {
	poolID := r.PathValue("pool")
	pool, err := s.Service.Stockage.GetPool(poolID)
	if err != nil || pool == nil {
		http.Error(w, "pool introuvable", http.StatusNotFound)
		return
	}
	var req struct {
		Webhooks map[string]string `json:"webhooks"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}
	pool.LambdaWebhooks = req.Webhooks
	if err := s.Service.Stockage.PutPool(pool); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	jsonUI(w, map[string]any{"webhooks": mapOuVide(pool.LambdaWebhooks)})
}

func (s *Serveur) uiCreerIdentityPool(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name                 string `json:"name"`
		AllowUnauthenticated bool   `json:"allowUnauthenticated"`
	}
	if json.NewDecoder(r.Body).Decode(&req) != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return
	}
	ip, err := s.Service.CreateIdentityPool(req.Name, req.AllowUnauthenticated, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	jsonUI(w, map[string]any{"id": ip.ID, "name": ip.Name})
}

func (s *Serveur) uiSupprimerIdentityPool(w http.ResponseWriter, r *http.Request) {
	if err := s.Service.DeleteIdentityPool(r.PathValue("id")); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	jsonUI(w, map[string]any{"deleted": true})
}

var _ = domaine.ErrInvalidParam
