package protocole

// API interne phase 3 : schéma custom, tags, import CSV, appareils,
// domaines/resource servers/identity providers simulés.

import (
	"encoding/json"
	"net/http"

	"github.com/nicolachoquet06250/Gognito/internal/domaine"
)

func (s *Serveur) uiAvance(w http.ResponseWriter, r *http.Request) {
	poolID := r.PathValue("pool")
	pool, err := s.Service.DescribeUserPool(poolID)
	if err != nil {
		erreurUI(w, err)
		return
	}
	jobs, _, _ := s.Service.ListUserImportJobs(poolID, 20, "")
	domaines, _ := s.Service.ListDomaines(poolID)
	resourceServers, _, _ := s.Service.ListResourceServers(poolID, 60, "")
	idps, _, _ := s.Service.ListIdentityProviders(poolID, 60, "")
	entetes, _ := s.Service.GetCSVHeader(poolID)
	jobsJSON := []map[string]any{}
	for _, job := range jobs {
		jobsJSON = append(jobsJSON, reponseJob(job, ""))
	}
	domainesJSON := []map[string]any{}
	for _, d := range domaines {
		domainesJSON = append(domainesJSON, reponseDomaine(d))
	}
	rsJSON := []map[string]any{}
	for _, rs := range resourceServers {
		rsJSON = append(rsJSON, reponseResourceServer(rs))
	}
	idpsJSON := []map[string]any{}
	for _, idp := range idps {
		idpsJSON = append(idpsJSON, reponseIdP(idp))
	}
	jsonUI(w, map[string]any{
		"customAttributes":  listeOuVide(pool.CustomAttributes),
		"tags":              mapOuVide(pool.Tags),
		"aliasAttributes":   listeOuVide(pool.AliasAttributes),
		"deviceTracking":    pool.DeviceTracking,
		"deviceChallenge":   pool.DeviceChallenge,
		"smsMfa":            pool.SmsMFAEnabled,
		"arn":               s.Service.ArnPool(pool),
		"csvHeader":         listeOuVide(entetes),
		"jobs":              jobsJSON,
		"domaines":          domainesJSON,
		"resourceServers":   rsJSON,
		"identityProviders": idpsJSON,
	})
}

func decoderCorpsUI(w http.ResponseWriter, r *http.Request, cible any) bool {
	if json.NewDecoder(r.Body).Decode(cible) != nil {
		http.Error(w, "JSON invalide", http.StatusBadRequest)
		return false
	}
	return true
}

func (s *Serveur) uiAjouterAttributCustom(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name      string `json:"name"`
		DataType  string `json:"dataType"`
		Mutable   bool   `json:"mutable"`
		MinLength int    `json:"minLength"`
		MaxLength int    `json:"maxLength"`
	}
	if !decoderCorpsUI(w, r, &req) {
		return
	}
	schemas, err := s.Service.AddCustomAttributes(r.PathValue("pool"), []domaine.SchemaAttribut{{
		Name: req.Name, DataType: req.DataType, Mutable: req.Mutable,
		MinLength: req.MinLength, MaxLength: req.MaxLength}})
	if err != nil {
		erreurUI(w, err)
		return
	}
	jsonUI(w, map[string]any{"customAttributes": listeOuVide(schemas)})
}

func (s *Serveur) uiTags(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Tags map[string]string `json:"tags"`
	}
	if !decoderCorpsUI(w, r, &req) {
		return
	}
	pool, err := s.Service.DescribeUserPool(r.PathValue("pool"))
	if err != nil {
		erreurUI(w, err)
		return
	}
	pool.Tags = req.Tags
	if err := s.Service.Stockage.PutPool(pool); err != nil {
		erreurUI(w, err)
		return
	}
	jsonUI(w, map[string]any{"tags": mapOuVide(pool.Tags)})
}

func (s *Serveur) uiImportCSV(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		CSV  string `json:"csv"`
	}
	if !decoderCorpsUI(w, r, &req) {
		return
	}
	if req.Name == "" {
		req.Name = "import-ihm"
	}
	job, _, err := s.Service.CreateUserImportJob(r.PathValue("pool"), req.Name, "", req.CSV)
	if err != nil {
		erreurUI(w, err)
		return
	}
	job, err = s.Service.StartUserImportJob(r.PathValue("pool"), job.ID)
	if err != nil {
		erreurUI(w, err)
		return
	}
	jsonUI(w, map[string]any{"job": reponseJob(job, "")})
}

func (s *Serveur) uiAppareils(w http.ResponseWriter, r *http.Request) {
	appareils, _, err := s.Service.AdminListDevices(
		r.PathValue("pool"), r.PathValue("utilisateur"), 60, "")
	if err != nil {
		erreurUI(w, err)
		return
	}
	liste := []map[string]any{}
	for _, a := range appareils {
		liste = append(liste, reponseAppareil(a))
	}
	jsonUI(w, map[string]any{"appareils": liste})
}

func (s *Serveur) uiOublierAppareil(w http.ResponseWriter, r *http.Request) {
	err := s.Service.AdminForgetDevice(r.PathValue("pool"),
		r.PathValue("utilisateur"), r.PathValue("appareil"))
	if err != nil {
		erreurUI(w, err)
		return
	}
	jsonUI(w, map[string]any{"ok": true})
}

func (s *Serveur) uiCreerDomaine(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Domain string `json:"domain"`
	}
	if !decoderCorpsUI(w, r, &req) {
		return
	}
	d, err := s.Service.CreateUserPoolDomain(r.PathValue("pool"), req.Domain, false)
	if err != nil {
		erreurUI(w, err)
		return
	}
	jsonUI(w, map[string]any{"domaine": reponseDomaine(d)})
}

func (s *Serveur) uiCreerResourceServer(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Identifier string `json:"identifier"`
		Name       string `json:"name"`
		Scopes     string `json:"scopes"` // séparés par des virgules
	}
	if !decoderCorpsUI(w, r, &req) {
		return
	}
	var scopes []domaine.ScopeRS
	for _, nom := range splitVirgules(req.Scopes) {
		scopes = append(scopes, domaine.ScopeRS{Name: nom})
	}
	rs, err := s.Service.CreateResourceServer(r.PathValue("pool"), req.Identifier, req.Name, scopes)
	if err != nil {
		erreurUI(w, err)
		return
	}
	jsonUI(w, map[string]any{"resourceServer": reponseResourceServer(rs)})
}

func (s *Serveur) uiCreerIdP(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
		Type string `json:"type"`
	}
	if !decoderCorpsUI(w, r, &req) {
		return
	}
	idp, err := s.Service.CreateIdentityProvider(r.PathValue("pool"), req.Name, req.Type, nil, nil, nil)
	if err != nil {
		erreurUI(w, err)
		return
	}
	jsonUI(w, map[string]any{"identityProvider": reponseIdP(idp)})
}

func splitVirgules(v string) []string {
	var out []string
	debut := 0
	for i := 0; i <= len(v); i++ {
		if i == len(v) || v[i] == ',' {
			partie := v[debut:i]
			for len(partie) > 0 && partie[0] == ' ' {
				partie = partie[1:]
			}
			for len(partie) > 0 && partie[len(partie)-1] == ' ' {
				partie = partie[:len(partie)-1]
			}
			if partie != "" {
				out = append(out, partie)
			}
			debut = i + 1
		}
	}
	return out
}
