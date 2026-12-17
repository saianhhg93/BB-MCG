// Tests for fail-closed admin authentication and public/admin listener mux isolation.
package adminhttp

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"mcgame-server/internal/infrastructure/config"
)

func TestAdminAndPublicMuxIsolation_AndFailClosedAuth(t *testing.T) {
	srv := &Server{
		config: config.AdminHTTPConfig{
			Host:      "0.0.0.0",
			Port:      8080,
			AdminHost: "127.0.0.1",
			AdminPort: 8081,
			Secret:    "strong-secret-value",
		},
		environment: "production",
		logger:      zap.NewNop(),
	}

	publicHandler := srv.PublicHandler()
	adminHandler := srv.AdminHandler()

	adminRoutes := []struct {
		method string
		path   string
	}{
		{http.MethodGet, "/api/admin/players/sessions"},
		{http.MethodPost, "/api/admin/players/send-item"},
		{http.MethodPost, "/api/admin/players/action"},
		{http.MethodPost, "/api/admin/activities/broadcast"},
		{http.MethodPost, "/api/admin/gamedata/reload"},
	}

	for _, route := range adminRoutes {
		pubReq := httptest.NewRequest(route.method, route.path, nil)
		pubRec := httptest.NewRecorder()
		publicHandler.ServeHTTP(pubRec, pubReq)
		if pubRec.Code != http.StatusNotFound {
			t.Fatalf("public mux %s %s = %d, want 404", route.method, route.path, pubRec.Code)
		}

		unauthReq := httptest.NewRequest(route.method, route.path, nil)
		unauthRec := httptest.NewRecorder()
		adminHandler.ServeHTTP(unauthRec, unauthReq)
		if unauthRec.Code != http.StatusUnauthorized {
			t.Fatalf("admin mux unauth %s %s = %d, want 401", route.method, route.path, unauthRec.Code)
		}

		wrongReq := httptest.NewRequest(route.method, route.path, nil)
		wrongReq.Header.Set("X-Admin-Secret", "wrong-secret")
		wrongRec := httptest.NewRecorder()
		adminHandler.ServeHTTP(wrongRec, wrongReq)
		if wrongRec.Code != http.StatusUnauthorized {
			t.Fatalf("admin mux wrong secret %s %s = %d, want 401", route.method, route.path, wrongRec.Code)
		}
	}

	emptySecretSrv := &Server{
		config:      config.AdminHTTPConfig{Secret: ""},
		environment: "development",
		logger:      zap.NewNop(),
	}
	emptyReq := httptest.NewRequest(http.MethodGet, "/api/admin/players/sessions", nil)
	emptyRec := httptest.NewRecorder()
	emptySecretSrv.AdminHandler().ServeHTTP(emptyRec, emptyReq)
	if emptyRec.Code != http.StatusUnauthorized {
		t.Fatalf("empty secret request = %d, want 401", emptyRec.Code)
	}

	prodDefaultSecretSrv := &Server{
		config:      config.AdminHTTPConfig{Secret: "admin"},
		environment: "production",
		logger:      zap.NewNop(),
	}
	prodReq := httptest.NewRequest(http.MethodGet, "/api/admin/players/sessions", nil)
	prodReq.Header.Set("X-Admin-Secret", "admin")
	prodRec := httptest.NewRecorder()
	prodDefaultSecretSrv.AdminHandler().ServeHTTP(prodRec, prodReq)
	if prodRec.Code != http.StatusUnauthorized {
		t.Fatalf("production default secret request = %d, want 401", prodRec.Code)
	}
}
