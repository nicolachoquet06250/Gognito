package protocole

// Phase 7 : serveur MCP intégré (SPEC-14, ADR-0014).
// Transport Streamable HTTP sur POST /mcp + mode stdio (`gognito -mcp`).
// JSON-RPC 2.0 : initialize, notifications/initialized, ping,
// tools/list, tools/call. Aucune dépendance externe.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
)

var versionsMCP = map[string]bool{
	"2024-11-05": true, "2025-03-26": true, "2025-06-18": true,
}

const versionMCPDefaut = "2025-03-26"

type requeteRPC struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params"`
}

// traiterRPC traite un message JSON-RPC ; renvoie nil pour les
// notifications (pas de réponse, HTTP 202 en Streamable HTTP).
func (s *Serveur) traiterRPC(brut []byte) []byte {
	var req requeteRPC
	if err := json.Unmarshal(brut, &req); err != nil {
		return reponseErreurRPC(nil, -32700, "Parse error")
	}
	notification := len(req.ID) == 0 || string(req.ID) == "null"
	repondre := func(resultat any) []byte {
		if notification {
			return nil
		}
		sortie, _ := json.Marshal(map[string]any{
			"jsonrpc": "2.0", "id": json.RawMessage(req.ID), "result": resultat})
		return sortie
	}
	erreur := func(code int, message string) []byte {
		if notification {
			return nil
		}
		return reponseErreurRPC(req.ID, code, message)
	}

	switch req.Method {
	case "initialize":
		var params struct {
			ProtocolVersion string `json:"protocolVersion"`
		}
		_ = json.Unmarshal(req.Params, &params)
		version := versionMCPDefaut
		if versionsMCP[params.ProtocolVersion] {
			version = params.ProtocolVersion
		}
		return repondre(map[string]any{
			"protocolVersion": version,
			"capabilities":    map[string]any{"tools": map[string]any{"listChanged": false}},
			"serverInfo":      map[string]any{"name": "gognito", "version": Version},
			"instructions": "Gognito : clone local d'Amazon Cognito (développement uniquement). " +
				"Les outils couvrent toute la console (annuaires, applications, groupes, " +
				"utilisateurs, codes, testeur, seed, fidélité étendue, extensions) ; " +
				"operation_cognito couvre le reste de la surface API.",
		})
	case "notifications/initialized", "notifications/cancelled":
		return nil
	case "ping":
		return repondre(map[string]any{})
	case "tools/list":
		outils := []map[string]any{}
		for _, o := range CatalogueOutils() {
			outils = append(outils, o.Definition())
		}
		return repondre(map[string]any{"tools": outils})
	case "tools/call":
		var params struct {
			Name      string         `json:"name"`
			Arguments map[string]any `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &params); err != nil || params.Name == "" {
			return erreur(-32602, "Invalid params: name requis")
		}
		if _, ok := outilParNom(params.Name); !ok {
			return erreur(-32602, "Outil inconnu : "+params.Name)
		}
		resultat, err := s.ExecuterOutil(params.Name, params.Arguments)
		if err != nil {
			return repondre(map[string]any{
				"content": []map[string]any{{"type": "text", "text": err.Error()}},
				"isError": true,
			})
		}
		texte, _ := json.Marshal(resultat)
		return repondre(map[string]any{
			"content":           []map[string]any{{"type": "text", "text": string(texte)}},
			"structuredContent": resultat,
			"isError":           false,
		})
	default:
		if strings.HasPrefix(req.Method, "notifications/") {
			return nil
		}
		return erreur(-32601, "Method not found: "+req.Method)
	}
}

func reponseErreurRPC(id json.RawMessage, code int, message string) []byte {
	if len(id) == 0 {
		id = json.RawMessage("null")
	}
	sortie, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0", "id": id,
		"error": map[string]any{"code": code, "message": message}})
	return sortie
}

// POST /mcp — Streamable HTTP : réponse JSON directe (pas de SSE,
// le serveur n'émet aucune notification spontanée).
func (s *Serveur) mcpHTTP(w http.ResponseWriter, r *http.Request) {
	if s.Config != nil && s.Config.UIToken != "" {
		jeton := r.Header.Get("X-Gognito-UI-Token")
		if jeton == "" {
			jeton = strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		}
		if jeton != s.Config.UIToken {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusUnauthorized)
			w.Write(reponseErreurRPC(nil, -32001, "Jeton requis (COGNITO_LOCAL_UI_TOKEN)"))
			return
		}
	}
	corps, err := io.ReadAll(io.LimitReader(r.Body, 4<<20))
	if err != nil || len(corps) == 0 {
		w.WriteHeader(http.StatusBadRequest)
		return
	}
	reponse := s.traiterRPC(corps)
	if reponse == nil {
		w.WriteHeader(http.StatusAccepted)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(reponse)
}

// MCPStdio : transport stdio (clients desktop), une requête JSON-RPC
// par ligne sur stdin, réponses sur stdout. Les logs doivent aller
// sur stderr (géré par main).
func (s *Serveur) MCPStdio(entree io.Reader, sortie io.Writer) error {
	scanner := bufio.NewScanner(entree)
	scanner.Buffer(make([]byte, 0, 64<<10), 4<<20)
	encodeur := bufio.NewWriter(sortie)
	defer encodeur.Flush()
	for scanner.Scan() {
		ligne := strings.TrimSpace(scanner.Text())
		if ligne == "" {
			continue
		}
		if reponse := s.traiterRPC([]byte(ligne)); reponse != nil {
			if _, err := fmt.Fprintf(encodeur, "%s\n", reponse); err != nil {
				return err
			}
			if err := encodeur.Flush(); err != nil {
				return err
			}
		}
	}
	return scanner.Err()
}
