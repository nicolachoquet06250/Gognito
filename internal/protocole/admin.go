package protocole

import (
	"time"

	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

// Opérations d'administration phase 2 (SigV4 accepté, non vérifié — ADR-0009).

var operationsAdmin = map[string]bool{
	"CreateUserPool": true, "DescribeUserPool": true, "ListUserPools": true,
	"UpdateUserPool": true, "DeleteUserPool": true,
	"GetUserPoolMfaConfig": true, "SetUserPoolMfaConfig": true,
	"CreateUserPoolClient": true, "DescribeUserPoolClient": true,
	"ListUserPoolClients": true, "UpdateUserPoolClient": true,
	"DeleteUserPoolClient": true,
	"CreateGroup":          true, "GetGroup": true, "ListGroups": true,
	"UpdateGroup": true, "DeleteGroup": true,
	"AdminAddUserToGroup": true, "AdminRemoveUserFromGroup": true,
	"AdminListGroupsForUser": true, "ListUsersInGroup": true,
	"AdminCreateUser": true, "AdminGetUser": true,
	"AdminUpdateUserAttributes": true, "AdminDeleteUser": true,
	"AdminDisableUser": true, "AdminEnableUser": true,
	"AdminConfirmSignUp": true, "AdminSetUserPassword": true,
	"AdminResetUserPassword": true, "ListUsers": true,
	"AdminInitiateAuth": true, "AdminRespondToAuthChallenge": true,
	"AdminUserGlobalSignOut": true, "AdminSetUserMFAPreference": true,
}

func nombre(m map[string]any, cle string) int {
	v, _ := m[cle].(float64)
	return int(v)
}
func booleen(m map[string]any, cle string) bool {
	v, _ := m[cle].(bool)
	return v
}
func listeChaines(m map[string]any, cle string) []string {
	brut, _ := m[cle].([]any)
	var out []string
	for _, v := range brut {
		if s, ok := v.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
func epoch(t time.Time) float64 {
	if t.IsZero() {
		return 0
	}
	return float64(t.Unix())
}

func politiqueDepuis(req map[string]any) *domaine.PolitiqueMotDePasse {
	policies, _ := req["Policies"].(map[string]any)
	pp, _ := policies["PasswordPolicy"].(map[string]any)
	if pp == nil {
		return nil
	}
	return &domaine.PolitiqueMotDePasse{
		MinimumLength:    nombre(pp, "MinimumLength"),
		RequireUppercase: booleen(pp, "RequireUppercase"),
		RequireLowercase: booleen(pp, "RequireLowercase"),
		RequireNumbers:   booleen(pp, "RequireNumbers"),
		RequireSymbols:   booleen(pp, "RequireSymbols"),
	}
}

func optionsPool(req map[string]any) domaine.OptionsPool {
	o := domaine.OptionsPool{
		Name: chaine(req, "PoolName"), MFA: chaine(req, "MfaConfiguration"),
		Politique: politiqueDepuis(req),
	}
	if schema, ok := req["Schema"].([]any); ok {
		for _, item := range schema {
			attr, _ := item.(map[string]any)
			if booleen(attr, "Required") {
				o.RequiredAttributes = append(o.RequiredAttributes, chaine(attr, "Name"))
			}
		}
	}
	o.AutoVerifiedAttributes = listeChaines(req, "AutoVerifiedAttributes")
	o.UsernameAttributes = listeChaines(req, "UsernameAttributes")
	o.AliasAttributes = listeChaines(req, "AliasAttributes")
	if tags, ok := req["UserPoolTags"].(map[string]any); ok {
		o.Tags = map[string]string{}
		for k, v := range tags {
			o.Tags[k], _ = v.(string)
		}
	}
	for _, schema := range schemasDe(req, "Schema") {
		if len(schema.Name) > 7 && schema.Name[:7] == "custom:" {
			o.CustomAttributes = append(o.CustomAttributes, schema)
		}
	}
	if cfg, ok := req["DeviceConfiguration"].(map[string]any); ok {
		o.DeviceTracking = true
		o.DeviceChallenge = booleen(cfg, "ChallengeRequiredOnNewDevice")
		o.DeviceOnlyRemembered = booleen(cfg, "DeviceOnlyRememberedOnUserPrompt")
	}
	if req["SmsConfiguration"] != nil {
		o.SmsMFAEnabled = true
	}
	// LambdaConfig simulée par webhooks locaux (phase 4) : les valeurs
	// sont des URL http://localhost/... au lieu d'ARN Lambda.
	if lambda, ok := req["LambdaConfig"].(map[string]any); ok {
		o.LambdaWebhooks = map[string]string{}
		for cle, v := range lambda {
			if url, ok := v.(string); ok && url != "" {
				o.LambdaWebhooks[cle] = url
			}
		}
	}
	if v := nombre(req, "WebhookTimeoutMs"); v > 0 {
		o.WebhookTimeoutMs = v
	}
	o.HostedUILogoURL = chaine(req, "HostedUILogoURL")
	o.HostedUICouleur = chaine(req, "HostedUICouleur")
	if policies, ok := req["Policies"].(map[string]any); ok {
		if pp, ok := policies["PasswordPolicy"].(map[string]any); ok {
			o.TemporaryPasswordValidityDays = nombre(pp, "TemporaryPasswordValidityDays")
		}
	}
	return o
}

func reponsePool(p *domaine.Pool, utilisateurs int) map[string]any {
	schema := []map[string]any{}
	for _, requis := range p.RequiredAttributes {
		schema = append(schema, map[string]any{"Name": requis, "Required": true, "Mutable": true})
	}
	schema = append(schema, reponseSchema(p.CustomAttributes)...)
	return map[string]any{
		"Id": p.ID, "Name": p.Name, "Status": "Enabled",
		"Arn": "arn:aws:cognito-idp:" + p.Region + ":000000000000:userpool/" + p.ID,
		"Policies": map[string]any{"PasswordPolicy": map[string]any{
			"MinimumLength":                 p.PasswordPolicy.MinimumLength,
			"RequireUppercase":              p.PasswordPolicy.RequireUppercase,
			"RequireLowercase":              p.PasswordPolicy.RequireLowercase,
			"RequireNumbers":                p.PasswordPolicy.RequireNumbers,
			"RequireSymbols":                p.PasswordPolicy.RequireSymbols,
			"TemporaryPasswordValidityDays": max(p.TemporaryPasswordValidityDays, 7),
		}},
		"MfaConfiguration":       p.MFA,
		"EstimatedNumberOfUsers": utilisateurs,
		"CreationDate":           epoch(p.CreatedAt),
		"LastModifiedDate":       epoch(p.UpdatedAt),
		"SchemaAttributes":       schema,
		"AutoVerifiedAttributes": p.AutoVerifiedAttributes,
		"UsernameAttributes":     p.UsernameAttributes,
		"AliasAttributes":        p.AliasAttributes,
		"UserPoolTags":           p.Tags,
		"UsernameConfiguration":  map[string]any{"CaseSensitive": false},
		"LambdaConfig":           p.LambdaWebhooks,
	}
}

func reponseClient(c *domaine.Client, secret string) map[string]any {
	access, idTTL, refresh := c.AccessTTLMin, c.IDTTLMin, c.RefreshTTLD
	if access == 0 {
		access = 60
	}
	if idTTL == 0 {
		idTTL = 60
	}
	if refresh == 0 {
		refresh = 30
	}
	reponse := map[string]any{
		"UserPoolId": c.PoolID, "ClientId": c.ID, "ClientName": c.Name,
		"ExplicitAuthFlows":   c.Flows,
		"AccessTokenValidity": access, "IdTokenValidity": idTTL,
		"RefreshTokenValidity": refresh,
		"TokenValidityUnits": map[string]string{
			"AccessToken": "minutes", "IdToken": "minutes", "RefreshToken": "days"},
		"EnableTokenRevocation": true,
		"CreationDate":          epoch(c.CreatedAt), "LastModifiedDate": epoch(c.UpdatedAt),
	}
	if c.PreventUserExistenceErrors != "" {
		reponse["PreventUserExistenceErrors"] = c.PreventUserExistenceErrors
	}
	if c.RefreshTokenRotation {
		reponse["RefreshTokenRotation"] = map[string]any{"Feature": "ENABLED"}
	}
	if len(c.AllowedOAuthScopes) > 0 {
		reponse["AllowedOAuthScopes"] = c.AllowedOAuthScopes
	}
	if len(c.SupportedIdentityProviders) > 0 {
		reponse["SupportedIdentityProviders"] = c.SupportedIdentityProviders
	}
	if len(c.CallbackURLs) > 0 {
		reponse["CallbackURLs"] = c.CallbackURLs
	}
	if len(c.LogoutURLs) > 0 {
		reponse["LogoutURLs"] = c.LogoutURLs
	}
	if len(c.AllowedOAuthFlows) > 0 {
		reponse["AllowedOAuthFlows"] = c.AllowedOAuthFlows
		reponse["AllowedOAuthFlowsUserPoolClient"] = true
	}
	if c.OAuthConsentement {
		// Extension locale : consentement simulé activé.
		reponse["OAuthConsentement"] = true
	}
	if secret != "" {
		reponse["ClientSecret"] = secret
	}
	return reponse
}

func optionsClient(req map[string]any) domaine.OptionsClient {
	o := domaine.OptionsClient{
		Name: chaine(req, "ClientName"), GenerateSecret: booleen(req, "GenerateSecret"),
		Flows:                      listeChaines(req, "ExplicitAuthFlows"),
		AccessTTLMin:               nombre(req, "AccessTokenValidity"),
		IDTTLMin:                   nombre(req, "IdTokenValidity"),
		RefreshTTLD:                nombre(req, "RefreshTokenValidity"),
		PreventUserExistenceErrors: chaine(req, "PreventUserExistenceErrors"),
		AllowedOAuthScopes:         listeChaines(req, "AllowedOAuthScopes"),
		SupportedIdentityProviders: listeChaines(req, "SupportedIdentityProviders"),
		CallbackURLs:               listeChaines(req, "CallbackURLs"),
		LogoutURLs:                 listeChaines(req, "LogoutURLs"),
		AllowedOAuthFlows:          listeChaines(req, "AllowedOAuthFlows"),
	}
	if v, ok := req["OAuthConsentement"].(bool); ok {
		o.OAuthConsentement = &v
	}
	if rotation, ok := req["RefreshTokenRotation"].(map[string]any); ok {
		active := chaine(rotation, "Feature") == "ENABLED"
		o.RefreshTokenRotation = &active
	}
	return o
}

func reponseGroupe(g *domaine.Groupe) map[string]any {
	return map[string]any{
		"GroupName": g.Name, "UserPoolId": g.PoolID, "Description": g.Description,
		"Precedence":   g.Precedence,
		"CreationDate": epoch(g.CreatedAt), "LastModifiedDate": epoch(g.UpdatedAt),
	}
}

func reponseUtilisateurAdmin(u *domaine.Utilisateur) map[string]any {
	return map[string]any{
		"Username": u.Username, "Attributes": listeAttributs(u),
		"UserCreateDate": epoch(u.CreatedAt), "UserLastModifiedDate": epoch(u.UpdatedAt),
		"Enabled": u.Enabled, "UserStatus": u.Status,
	}
}

func paramsString(req map[string]any, cle string) map[string]string {
	params := map[string]string{}
	if brut, ok := req[cle].(map[string]any); ok {
		for k, v := range brut {
			params[k], _ = v.(string)
		}
	}
	return params
}

func (s *Serveur) executerAdmin(operation string, req map[string]any) (map[string]any, error) {
	svc := s.Service
	poolID := chaine(req, "UserPoolId")
	switch operation {
	case "CreateUserPool":
		pool, err := svc.CreateUserPool(optionsPool(req))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserPool": reponsePool(pool, 0)}, nil
	case "DescribeUserPool":
		pool, err := svc.DescribeUserPool(poolID)
		if err != nil {
			return nil, err
		}
		utilisateurs, _ := svc.Stockage.ListUtilisateurs(pool.ID)
		return map[string]any{"UserPool": reponsePool(pool, len(utilisateurs))}, nil
	case "ListUserPools":
		limite := nombre(req, "MaxResults")
		pools, suivant, err := svc.ListUserPools(limite, chaine(req, "NextToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, p := range pools {
			liste = append(liste, map[string]any{
				"Id": p.ID, "Name": p.Name, "Status": "Enabled",
				"CreationDate": epoch(p.CreatedAt), "LastModifiedDate": epoch(p.UpdatedAt),
			})
		}
		reponse := map[string]any{"UserPools": liste}
		if suivant != "" {
			reponse["NextToken"] = suivant
		}
		return reponse, nil
	case "UpdateUserPool":
		o := optionsPool(req)
		if o.Name == "" {
			o.Name = chaine(req, "PoolName")
		}
		_, err := svc.UpdateUserPool(poolID, o)
		return map[string]any{}, err
	case "DeleteUserPool":
		return map[string]any{}, svc.DeleteUserPool(poolID)
	case "GetUserPoolMfaConfig":
		pool, err := svc.DescribeUserPool(poolID)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"MfaConfiguration":              pool.MFA,
			"SoftwareTokenMfaConfiguration": map[string]any{"Enabled": pool.MFA != "OFF"},
			"SmsMfaConfiguration":           map[string]any{"SmsAuthenticationMessage": "Votre code Gognito : {####}"},
		}, nil
	case "SetUserPoolMfaConfig":
		mfa := chaine(req, "MfaConfiguration")
		if cfg, ok := req["SoftwareTokenMfaConfiguration"].(map[string]any); ok && mfa == "" {
			if booleen(cfg, "Enabled") {
				mfa = "OPTIONAL"
			} else {
				mfa = "OFF"
			}
		}
		pool, err := svc.SetUserPoolMfaConfig(poolID, mfa)
		if err != nil {
			return nil, err
		}
		return map[string]any{
			"MfaConfiguration":              pool.MFA,
			"SoftwareTokenMfaConfiguration": map[string]any{"Enabled": pool.MFA != "OFF"},
		}, nil
	case "CreateUserPoolClient":
		client, secret, err := svc.CreateUserPoolClient(poolID, optionsClient(req))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserPoolClient": reponseClient(client, secret)}, nil
	case "DescribeUserPoolClient":
		client, err := svc.DescribeUserPoolClient(poolID, chaine(req, "ClientId"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserPoolClient": reponseClient(client, "")}, nil
	case "ListUserPoolClients":
		clients, suivant, err := svc.ListUserPoolClients(poolID, nombre(req, "MaxResults"), chaine(req, "NextToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, c := range clients {
			liste = append(liste, map[string]any{
				"ClientId": c.ID, "UserPoolId": c.PoolID, "ClientName": c.Name})
		}
		reponse := map[string]any{"UserPoolClients": liste}
		if suivant != "" {
			reponse["NextToken"] = suivant
		}
		return reponse, nil
	case "UpdateUserPoolClient":
		client, err := svc.UpdateUserPoolClient(poolID, chaine(req, "ClientId"), optionsClient(req))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserPoolClient": reponseClient(client, "")}, nil
	case "DeleteUserPoolClient":
		return map[string]any{}, svc.DeleteUserPoolClient(poolID, chaine(req, "ClientId"))
	case "CreateGroup":
		g, err := svc.CreateGroup(poolID, chaine(req, "GroupName"), chaine(req, "Description"), nombre(req, "Precedence"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"Group": reponseGroupe(g)}, nil
	case "GetGroup":
		g, err := svc.GetGroup(poolID, chaine(req, "GroupName"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"Group": reponseGroupe(g)}, nil
	case "ListGroups":
		groupes, suivant, err := svc.ListGroups(poolID, nombre(req, "Limit"), chaine(req, "NextToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, g := range groupes {
			liste = append(liste, reponseGroupe(g))
		}
		reponse := map[string]any{"Groups": liste}
		if suivant != "" {
			reponse["NextToken"] = suivant
		}
		return reponse, nil
	case "UpdateGroup":
		var precedence *int
		if _, ok := req["Precedence"]; ok {
			v := nombre(req, "Precedence")
			precedence = &v
		}
		g, err := svc.UpdateGroup(poolID, chaine(req, "GroupName"), chaine(req, "Description"), precedence)
		if err != nil {
			return nil, err
		}
		return map[string]any{"Group": reponseGroupe(g)}, nil
	case "DeleteGroup":
		return map[string]any{}, svc.DeleteGroup(poolID, chaine(req, "GroupName"))
	case "AdminAddUserToGroup":
		return map[string]any{}, svc.AdminAddUserToGroup(poolID, chaine(req, "Username"), chaine(req, "GroupName"))
	case "AdminRemoveUserFromGroup":
		return map[string]any{}, svc.AdminRemoveUserFromGroup(poolID, chaine(req, "Username"), chaine(req, "GroupName"))
	case "AdminListGroupsForUser":
		groupes, suivant, err := svc.AdminListGroupsForUser(poolID, chaine(req, "Username"), nombre(req, "Limit"), chaine(req, "NextToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, g := range groupes {
			liste = append(liste, reponseGroupe(g))
		}
		reponse := map[string]any{"Groups": liste}
		if suivant != "" {
			reponse["NextToken"] = suivant
		}
		return reponse, nil
	case "ListUsersInGroup":
		utilisateurs, suivant, err := svc.ListUsersInGroup(poolID, chaine(req, "GroupName"), nombre(req, "Limit"), chaine(req, "NextToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, u := range utilisateurs {
			liste = append(liste, reponseUtilisateurAdmin(u))
		}
		reponse := map[string]any{"Users": liste}
		if suivant != "" {
			reponse["NextToken"] = suivant
		}
		return reponse, nil
	case "AdminCreateUser":
		u, err := svc.AdminCreateUser(poolID, domaine.OptionsAdminCreateUser{
			Username:           chaine(req, "Username"),
			TemporaryPassword:  chaine(req, "TemporaryPassword"),
			Attributes:         attributsDe(req),
			SuppressMessage:    chaine(req, "MessageAction") == "SUPPRESS",
			ForceAliasCreation: booleen(req, "ForceAliasCreation"),
		})
		if err != nil {
			return nil, err
		}
		s.mu.Lock()
		s.noterActivite("Utilisateur créé par l'admin : " + u.Username)
		s.mu.Unlock()
		return map[string]any{"User": reponseUtilisateurAdmin(u)}, nil
	case "AdminGetUser":
		u, err := svc.AdminGetUser(poolID, chaine(req, "Username"))
		if err != nil {
			return nil, err
		}
		reponse := reponseUtilisateurAdmin(u)
		reponse["Username"] = u.Username
		reponse["UserAttributes"] = reponse["Attributes"]
		delete(reponse, "Attributes")
		if liste, prefere := domaine.FacteursMFA(u); len(liste) > 0 {
			reponse["UserMFASettingList"] = liste
			if prefere != "" {
				reponse["PreferredMfaSetting"] = prefere
			}
		}
		return reponse, nil
	case "AdminUpdateUserAttributes":
		return map[string]any{}, svc.AdminUpdateUserAttributes(poolID, chaine(req, "Username"), attributsDe(req))
	case "AdminDeleteUser":
		return map[string]any{}, svc.AdminDeleteUser(poolID, chaine(req, "Username"))
	case "AdminDisableUser":
		return map[string]any{}, svc.AdminDisableUser(poolID, chaine(req, "Username"))
	case "AdminEnableUser":
		return map[string]any{}, svc.AdminEnableUser(poolID, chaine(req, "Username"))
	case "AdminConfirmSignUp":
		return map[string]any{}, svc.AdminConfirmSignUp(poolID, chaine(req, "Username"))
	case "AdminSetUserPassword":
		return map[string]any{}, svc.AdminSetUserPassword(poolID, chaine(req, "Username"),
			chaine(req, "Password"), booleen(req, "Permanent"))
	case "AdminResetUserPassword":
		livraison, err := svc.AdminResetUserPassword(poolID, chaine(req, "Username"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"CodeDeliveryDetails": livraison}, nil
	case "ListUsers":
		utilisateurs, suivant, err := svc.ListUsers(poolID, chaine(req, "Filter"),
			nombre(req, "Limit"), chaine(req, "PaginationToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, u := range utilisateurs {
			liste = append(liste, reponseUtilisateurAdmin(u))
		}
		reponse := map[string]any{"Users": liste}
		if suivant != "" {
			reponse["PaginationToken"] = suivant
		}
		return reponse, nil
	case "AdminInitiateAuth":
		res, err := svc.AdminInitiateAuth(poolID, chaine(req, "ClientId"),
			chaine(req, "AuthFlow"), paramsString(req, "AuthParameters"))
		if err != nil {
			return nil, err
		}
		return reponseAuth(res), nil
	case "AdminRespondToAuthChallenge":
		res, err := svc.AdminRespondToAuthChallenge(chaine(req, "ClientId"),
			chaine(req, "ChallengeName"), chaine(req, "Session"),
			paramsString(req, "ChallengeResponses"))
		if err != nil {
			return nil, err
		}
		return reponseAuth(res), nil
	case "AdminUserGlobalSignOut":
		return map[string]any{}, svc.AdminUserGlobalSignOut(poolID, chaine(req, "Username"))
	case "AdminSetUserMFAPreference":
		return map[string]any{}, svc.AdminSetUserMFAPreferenceComplet(poolID, chaine(req, "Username"), reglagesMFADe(req))
	}
	return nil, domaine.Err("UnknownOperationException", "Opération "+operation+" non implémentée")
}
