package protocole

// Opérations phase 3 — fidélité étendue (attributs, appareils, import,
// tags, domaines/resource servers/identity providers simulés).

import (
	"strings"

	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

var operationsPhase3 = map[string]bool{
	// Client
	"UpdateUserAttributes": true, "DeleteUserAttributes": true,
	"GetUserAttributeVerificationCode": true, "VerifyUserAttribute": true,
	"GetTokensFromRefreshToken": true,
	"ConfirmDevice":             true, "GetDevice": true, "ListDevices": true,
	"UpdateDeviceStatus": true, "ForgetDevice": true,
	// Admin
	"AddCustomAttributes": true, "AdminDeleteUserAttributes": true,
	"AdminGetDevice": true, "AdminListDevices": true,
	"AdminForgetDevice": true, "AdminUpdateDeviceStatus": true,
	"GetCSVHeader": true, "CreateUserImportJob": true,
	"DescribeUserImportJob": true, "StartUserImportJob": true,
	"StopUserImportJob": true, "ListUserImportJobs": true,
	"TagResource": true, "UntagResource": true, "ListTagsForResource": true,
	"CreateUserPoolDomain": true, "DescribeUserPoolDomain": true,
	"UpdateUserPoolDomain": true, "DeleteUserPoolDomain": true,
	"CreateResourceServer": true, "DescribeResourceServer": true,
	"UpdateResourceServer": true, "DeleteResourceServer": true,
	"ListResourceServers":    true,
	"CreateIdentityProvider": true, "DescribeIdentityProvider": true,
	"UpdateIdentityProvider": true, "DeleteIdentityProvider": true,
	"ListIdentityProviders": true,
}

func schemasDe(req map[string]any, cle string) []domaine.SchemaAttribut {
	var out []domaine.SchemaAttribut
	liste, _ := req[cle].([]any)
	for _, item := range liste {
		attr, _ := item.(map[string]any)
		if attr == nil {
			continue
		}
		schema := domaine.SchemaAttribut{
			Name:     chaine(attr, "Name"),
			DataType: chaine(attr, "AttributeDataType"),
			Mutable:  true,
			Required: booleen(attr, "Required"),
		}
		if v, ok := attr["Mutable"].(bool); ok {
			schema.Mutable = v
		}
		if contraintes, ok := attr["StringAttributeConstraints"].(map[string]any); ok {
			schema.MinLength = nombreChaine(contraintes, "MinLength")
			schema.MaxLength = nombreChaine(contraintes, "MaxLength")
		}
		if contraintes, ok := attr["NumberAttributeConstraints"].(map[string]any); ok {
			if v := chaine(contraintes, "MinValue"); v != "" {
				schema.MinValue = nombreFlottant(v)
				schema.HasMinValue = true
			}
			if v := chaine(contraintes, "MaxValue"); v != "" {
				schema.MaxValue = nombreFlottant(v)
				schema.HasMaxValue = true
			}
		}
		out = append(out, schema)
	}
	return out
}

func nombreChaine(m map[string]any, cle string) int {
	v := chaine(m, cle)
	n := 0
	for _, c := range v {
		if c < '0' || c > '9' {
			return 0
		}
		n = n*10 + int(c-'0')
	}
	return n
}

func nombreFlottant(v string) float64 {
	var n float64
	negatif := false
	parties := strings.SplitN(v, ".", 2)
	entier := parties[0]
	if strings.HasPrefix(entier, "-") {
		negatif = true
		entier = entier[1:]
	}
	for _, c := range entier {
		if c >= '0' && c <= '9' {
			n = n*10 + float64(c-'0')
		}
	}
	if len(parties) == 2 {
		frac, div := 0.0, 1.0
		for _, c := range parties[1] {
			if c >= '0' && c <= '9' {
				div *= 10
				frac = frac*10 + float64(c-'0')
			}
		}
		n += frac / div
	}
	if negatif {
		return -n
	}
	return n
}

func reponseSchema(schemas []domaine.SchemaAttribut) []map[string]any {
	out := []map[string]any{}
	for _, schema := range schemas {
		nom := schema.Name
		if !strings.HasPrefix(nom, "custom:") {
			nom = "custom:" + nom
		}
		entree := map[string]any{
			"Name": nom, "AttributeDataType": schema.DataType,
			"Mutable": schema.Mutable, "Required": schema.Required,
		}
		if schema.DataType == "String" || schema.DataType == "" {
			entree["StringAttributeConstraints"] = map[string]any{
				"MinLength": itoa(schema.MinLength), "MaxLength": itoa(schema.MaxLength)}
		}
		out = append(out, entree)
	}
	return out
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var chiffres []byte
	for n > 0 {
		chiffres = append([]byte{byte('0' + n%10)}, chiffres...)
		n /= 10
	}
	return string(chiffres)
}

func reponseAppareil(a *domaine.Appareil) map[string]any {
	attributs := []map[string]string{}
	for nom, valeur := range a.Attributes {
		attributs = append(attributs, map[string]string{"Name": nom, "Value": valeur})
	}
	return map[string]any{
		"DeviceKey": a.DeviceKey, "DeviceGroupKey": a.DeviceGroupKey,
		"DeviceName": a.DeviceName, "DeviceAttributes": attributs,
		"DeviceCreateDate":            epoch(a.CreatedAt),
		"DeviceLastModifiedDate":      epoch(a.LastModifiedAt),
		"DeviceLastAuthenticatedDate": epoch(a.LastAuthenticated),
		"DeviceRememberedStatus":      a.Status,
	}
}

func reponseJob(job *domaine.JobImport, url string) map[string]any {
	reponse := map[string]any{
		"JobId": job.ID, "UserPoolId": job.PoolID, "JobName": job.Name,
		"Status": job.Status, "CreationDate": epoch(job.CreatedAt),
		"ImportedUsers": job.Imported, "SkippedUsers": job.Skipped,
		"FailedUsers": job.Failed,
	}
	if !job.CompletionAt.IsZero() {
		reponse["CompletionDate"] = epoch(job.CompletionAt)
	}
	if job.RoleArn != "" {
		reponse["CloudWatchLogsRoleArn"] = job.RoleArn
	}
	if url != "" {
		reponse["PreSignedUrl"] = url
	}
	if len(job.Erreurs) > 0 {
		// Extension locale documentée : rapport d'erreurs par ligne.
		reponse["ErreursLocales"] = job.Erreurs
	}
	return reponse
}

func reponseDomaine(d *domaine.Domaine) map[string]any {
	return map[string]any{
		"Domain": d.Domain, "UserPoolId": d.PoolID, "Status": d.Status,
		"Version": d.Version, "CustomDomain": d.Custom,
		"CreationDate": epoch(d.CreatedAt), "LastModifiedDate": epoch(d.UpdatedAt),
	}
}

func reponseResourceServer(rs *domaine.ResourceServer) map[string]any {
	scopes := []map[string]any{}
	for _, scope := range rs.Scopes {
		scopes = append(scopes, map[string]any{
			"ScopeName": scope.Name, "ScopeDescription": scope.Description})
	}
	return map[string]any{
		"UserPoolId": rs.PoolID, "Identifier": rs.Identifier, "Name": rs.Name,
		"Scopes": scopes, "CreationDate": epoch(rs.CreatedAt),
		"LastModifiedDate": epoch(rs.UpdatedAt),
	}
}

func scopesDe(req map[string]any) []domaine.ScopeRS {
	var out []domaine.ScopeRS
	liste, _ := req["Scopes"].([]any)
	for _, item := range liste {
		scope, _ := item.(map[string]any)
		if scope != nil {
			out = append(out, domaine.ScopeRS{
				Name: chaine(scope, "ScopeName"), Description: chaine(scope, "ScopeDescription")})
		}
	}
	return out
}

func reponseIdP(idp *domaine.IdentityProvider) map[string]any {
	return map[string]any{
		"UserPoolId": idp.PoolID, "ProviderName": idp.Name,
		"ProviderType": idp.Type, "ProviderDetails": idp.Details,
		"AttributeMapping": idp.AttributeMapping,
		"IdpIdentifiers":   idp.IdpIdentifiers,
		"CreationDate":     epoch(idp.CreatedAt),
		"LastModifiedDate": epoch(idp.UpdatedAt),
	}
}

func reglagesMFADe(req map[string]any) domaine.ReglagesMFA {
	var r domaine.ReglagesMFA
	if reglages, ok := req["SoftwareTokenMfaSettings"].(map[string]any); ok {
		r.HasTOTP = true
		r.TOTPEnabled, _ = reglages["Enabled"].(bool)
		r.TOTPPreferred, _ = reglages["PreferredMfa"].(bool)
	}
	if reglages, ok := req["SMSMfaSettings"].(map[string]any); ok {
		r.HasSMS = true
		r.SMSEnabled, _ = reglages["Enabled"].(bool)
		r.SMSPreferred, _ = reglages["PreferredMfa"].(bool)
	}
	return r
}

func (s *Serveur) executerPhase3(operation string, req map[string]any) (map[string]any, error) {
	svc := s.Service
	poolID := chaine(req, "UserPoolId")
	access := chaine(req, "AccessToken")
	switch operation {
	case "UpdateUserAttributes":
		livraisons, err := svc.UpdateUserAttributes(access, attributsDe(req))
		if err != nil {
			return nil, err
		}
		if livraisons == nil {
			livraisons = []map[string]any{}
		}
		return map[string]any{"CodeDeliveryDetailsList": livraisons}, nil
	case "DeleteUserAttributes":
		return map[string]any{}, svc.DeleteUserAttributes(access, listeChaines(req, "UserAttributeNames"))
	case "GetUserAttributeVerificationCode":
		livraison, err := svc.GetUserAttributeVerificationCode(access, chaine(req, "AttributeName"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"CodeDeliveryDetails": livraison}, nil
	case "VerifyUserAttribute":
		return map[string]any{}, svc.VerifyUserAttribute(access,
			chaine(req, "AttributeName"), chaine(req, "Code"))
	case "GetTokensFromRefreshToken":
		res, err := svc.GetTokensFromRefreshToken(chaine(req, "ClientId"),
			chaine(req, "RefreshToken"), chaine(req, "SecretHash"))
		if err != nil {
			return nil, err
		}
		return reponseAuth(res), nil
	case "ConfirmDevice":
		var salt, verifier string
		if cfg, ok := req["DeviceSecretVerifierConfig"].(map[string]any); ok {
			salt, verifier = chaine(cfg, "Salt"), chaine(cfg, "PasswordVerifier")
		}
		necessaire, err := svc.ConfirmDevice(access, chaine(req, "DeviceKey"),
			chaine(req, "DeviceName"), salt, verifier, attributsDe(req))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserConfirmationNecessary": necessaire}, nil
	case "GetDevice":
		a, err := svc.GetDevice(access, chaine(req, "DeviceKey"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"Device": reponseAppareil(a)}, nil
	case "ListDevices":
		appareils, suivant, err := svc.ListDevices(access, nombre(req, "Limit"), chaine(req, "PaginationToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, a := range appareils {
			liste = append(liste, reponseAppareil(a))
		}
		reponse := map[string]any{"Devices": liste}
		if suivant != "" {
			reponse["PaginationToken"] = suivant
		}
		return reponse, nil
	case "UpdateDeviceStatus":
		return map[string]any{}, svc.UpdateDeviceStatus(access,
			chaine(req, "DeviceKey"), chaine(req, "DeviceRememberedStatus"))
	case "ForgetDevice":
		return map[string]any{}, svc.ForgetDevice(access, chaine(req, "DeviceKey"))
	case "AddCustomAttributes":
		schemas, err := svc.AddCustomAttributes(poolID, schemasDe(req, "CustomAttributes"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"CustomAttributes": reponseSchema(schemas)}, nil
	case "AdminDeleteUserAttributes":
		return map[string]any{}, svc.AdminDeleteUserAttributes(poolID,
			chaine(req, "Username"), listeChaines(req, "UserAttributeNames"))
	case "AdminGetDevice":
		a, err := svc.AdminGetDevice(poolID, chaine(req, "Username"), chaine(req, "DeviceKey"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"Device": reponseAppareil(a)}, nil
	case "AdminListDevices":
		appareils, suivant, err := svc.AdminListDevices(poolID, chaine(req, "Username"),
			nombre(req, "Limit"), chaine(req, "PaginationToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, a := range appareils {
			liste = append(liste, reponseAppareil(a))
		}
		reponse := map[string]any{"Devices": liste}
		if suivant != "" {
			reponse["PaginationToken"] = suivant
		}
		return reponse, nil
	case "AdminForgetDevice":
		return map[string]any{}, svc.AdminForgetDevice(poolID,
			chaine(req, "Username"), chaine(req, "DeviceKey"))
	case "AdminUpdateDeviceStatus":
		return map[string]any{}, svc.AdminUpdateDeviceStatus(poolID,
			chaine(req, "Username"), chaine(req, "DeviceKey"),
			chaine(req, "DeviceRememberedStatus"))
	case "GetCSVHeader":
		entetes, err := svc.GetCSVHeader(poolID)
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserPoolId": poolID, "CSVHeader": entetes}, nil
	case "CreateUserImportJob":
		job, url, err := svc.CreateUserImportJob(poolID, chaine(req, "JobName"),
			chaine(req, "CloudWatchLogsRoleArn"), chaine(req, "CsvContent"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserImportJob": reponseJob(job, url)}, nil
	case "DescribeUserImportJob":
		job, err := svc.DescribeUserImportJob(poolID, chaine(req, "JobId"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserImportJob": reponseJob(job, "")}, nil
	case "StartUserImportJob":
		job, err := svc.StartUserImportJob(poolID, chaine(req, "JobId"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserImportJob": reponseJob(job, "")}, nil
	case "StopUserImportJob":
		job, err := svc.StopUserImportJob(poolID, chaine(req, "JobId"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"UserImportJob": reponseJob(job, "")}, nil
	case "ListUserImportJobs":
		jobs, suivant, err := svc.ListUserImportJobs(poolID, nombre(req, "MaxResults"), chaine(req, "PaginationToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, job := range jobs {
			liste = append(liste, reponseJob(job, ""))
		}
		reponse := map[string]any{"UserImportJobs": liste}
		if suivant != "" {
			reponse["PaginationToken"] = suivant
		}
		return reponse, nil
	case "TagResource":
		tags := map[string]string{}
		if brut, ok := req["Tags"].(map[string]any); ok {
			for k, v := range brut {
				tags[k], _ = v.(string)
			}
		}
		return map[string]any{}, svc.TagResource(chaine(req, "ResourceArn"), tags)
	case "UntagResource":
		return map[string]any{}, svc.UntagResource(chaine(req, "ResourceArn"), listeChaines(req, "TagKeys"))
	case "ListTagsForResource":
		tags, err := svc.ListTagsForResource(chaine(req, "ResourceArn"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"Tags": tags}, nil
	case "CreateUserPoolDomain":
		d, err := svc.CreateUserPoolDomain(poolID, chaine(req, "Domain"),
			req["CustomDomainConfig"] != nil)
		if err != nil {
			return nil, err
		}
		return map[string]any{"DomainDescription": reponseDomaine(d)}, nil
	case "DescribeUserPoolDomain":
		d, err := svc.DescribeUserPoolDomain(chaine(req, "Domain"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"DomainDescription": reponseDomaine(d)}, nil
	case "UpdateUserPoolDomain":
		d, err := svc.UpdateUserPoolDomain(poolID, chaine(req, "Domain"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"DomainDescription": reponseDomaine(d)}, nil
	case "DeleteUserPoolDomain":
		return map[string]any{}, svc.DeleteUserPoolDomain(poolID, chaine(req, "Domain"))
	case "CreateResourceServer":
		rs, err := svc.CreateResourceServer(poolID, chaine(req, "Identifier"),
			chaine(req, "Name"), scopesDe(req))
		if err != nil {
			return nil, err
		}
		return map[string]any{"ResourceServer": reponseResourceServer(rs)}, nil
	case "DescribeResourceServer":
		rs, err := svc.DescribeResourceServer(poolID, chaine(req, "Identifier"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"ResourceServer": reponseResourceServer(rs)}, nil
	case "UpdateResourceServer":
		rs, err := svc.UpdateResourceServer(poolID, chaine(req, "Identifier"),
			chaine(req, "Name"), scopesDe(req))
		if err != nil {
			return nil, err
		}
		return map[string]any{"ResourceServer": reponseResourceServer(rs)}, nil
	case "DeleteResourceServer":
		return map[string]any{}, svc.DeleteResourceServer(poolID, chaine(req, "Identifier"))
	case "ListResourceServers":
		listeRS, suivant, err := svc.ListResourceServers(poolID, nombre(req, "MaxResults"), chaine(req, "NextToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, rs := range listeRS {
			liste = append(liste, reponseResourceServer(rs))
		}
		reponse := map[string]any{"ResourceServers": liste}
		if suivant != "" {
			reponse["NextToken"] = suivant
		}
		return reponse, nil
	case "CreateIdentityProvider":
		idp, err := svc.CreateIdentityProvider(poolID, chaine(req, "ProviderName"),
			chaine(req, "ProviderType"), paramsString(req, "ProviderDetails"),
			paramsString(req, "AttributeMapping"), listeChaines(req, "IdpIdentifiers"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"IdentityProvider": reponseIdP(idp)}, nil
	case "DescribeIdentityProvider":
		idp, err := svc.DescribeIdentityProvider(poolID, chaine(req, "ProviderName"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"IdentityProvider": reponseIdP(idp)}, nil
	case "UpdateIdentityProvider":
		idp, err := svc.UpdateIdentityProvider(poolID, chaine(req, "ProviderName"),
			paramsString(req, "ProviderDetails"), paramsString(req, "AttributeMapping"),
			listeChaines(req, "IdpIdentifiers"))
		if err != nil {
			return nil, err
		}
		return map[string]any{"IdentityProvider": reponseIdP(idp)}, nil
	case "DeleteIdentityProvider":
		return map[string]any{}, svc.DeleteIdentityProvider(poolID, chaine(req, "ProviderName"))
	case "ListIdentityProviders":
		idps, suivant, err := svc.ListIdentityProviders(poolID, nombre(req, "MaxResults"), chaine(req, "NextToken"))
		if err != nil {
			return nil, err
		}
		liste := []map[string]any{}
		for _, idp := range idps {
			liste = append(liste, reponseIdP(idp))
		}
		reponse := map[string]any{"Providers": liste}
		if suivant != "" {
			reponse["NextToken"] = suivant
		}
		return reponse, nil
	}
	return nil, domaine.Err("UnknownOperationException", "Opération "+operation+" non implémentée")
}
