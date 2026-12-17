package protocole

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func serveurTest() http.Handler {
	ihm := fstest.MapFS{
		"index.html":        {Data: []byte("<html>ihm</html>")},
		"assets/app-abc.js": {Data: []byte("console.log(1)")},
	}
	return NouveauServeur(ihm)
}

func TestHealthz(t *testing.T) {
	rec := httptest.NewRecorder()
	serveurTest().ServeHTTP(rec, httptest.NewRequest("GET", "/healthz", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"status":"ok"`) {
		t.Fatalf("healthz = %d %s", rec.Code, rec.Body)
	}
}

func TestOperationInconnueFormatAWS(t *testing.T) {
	req := httptest.NewRequest("POST", "/", strings.NewReader(`{}`))
	req.Header.Set("X-Amz-Target", "AWSCognitoIdentityProviderService.SignUp")
	rec := httptest.NewRecorder()
	serveurTest().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("code = %d", rec.Code)
	}
	var corps map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &corps); err != nil {
		t.Fatal(err)
	}
	if corps["__type"] != "UnknownOperationException" || !strings.Contains(corps["message"], "SignUp") {
		t.Fatalf("corps = %v", corps)
	}
}

func TestIHMFallbackSPAEtCacheAssets(t *testing.T) {
	s := serveurTest()
	rec := httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/ui/utilisateurs", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "ihm") {
		t.Fatalf("fallback SPA = %d %s", rec.Code, rec.Body)
	}
	rec = httptest.NewRecorder()
	s.ServeHTTP(rec, httptest.NewRequest("GET", "/ui/assets/app-abc.js", nil))
	if cc := rec.Header().Get("Cache-Control"); !strings.Contains(cc, "immutable") {
		t.Fatalf("cache asset = %q", cc)
	}
}
