// Unit tests for /api/admin/gamedata/reload endpoint.
package adminhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"mcgame-server/internal/infrastructure/config"
)

type fakeGameDataReloader struct {
	tables  int
	records int
	err     error
	stats   map[string]int
	called  int
}

func (f *fakeGameDataReloader) ReloadAll(_ context.Context) (int, int, error) {
	f.called++
	return f.tables, f.records, f.err
}

func (f *fakeGameDataReloader) Stats() map[string]int {
	return f.stats
}

type fakeConfigReloader struct {
	err    error
	called int
}

func (f *fakeConfigReloader) Reload(_ context.Context) error {
	f.called++
	return f.err
}

func TestHandleGameDataReload_AuthAndSuccess(t *testing.T) {
	gd := &fakeGameDataReloader{tables: 86, records: 120000, stats: map[string]int{"items": 6568}}
	cfgReloader := &fakeConfigReloader{}
	hookCalled := 0

	srv := &Server{
		config:           config.AdminHTTPConfig{Secret: "secret-123"},
		logger:           zap.NewNop(),
		gameDataReloader: gd,
		configReloader:   cfgReloader,
		onGameDataReload: func() { hookCalled++ },
	}

	reqUnauth := httptest.NewRequest(http.MethodPost, "/api/admin/gamedata/reload", nil)
	recUnauth := httptest.NewRecorder()
	srv.handleGameDataReload(recUnauth, reqUnauth)
	if recUnauth.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401", recUnauth.Code)
	}

	reqOK := httptest.NewRequest(http.MethodPost, "/api/admin/gamedata/reload", nil)
	reqOK.Header.Set("Authorization", "Bearer secret-123")
	recOK := httptest.NewRecorder()
	srv.handleGameDataReload(recOK, reqOK)
	if recOK.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", recOK.Code)
	}

	var resp gameDataReloadResponse
	if err := json.Unmarshal(recOK.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if !resp.OK || resp.TablesLoaded != 86 || resp.TotalRecords != 120000 || !resp.ConfigReloaded {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if gd.called != 1 || cfgReloader.called != 1 || hookCalled != 1 {
		t.Fatalf("call counts gd=%d cfg=%d hook=%d, want 1,1,1", gd.called, cfgReloader.called, hookCalled)
	}
}

func TestHandleGameDataReload_ErrorHandling(t *testing.T) {
	srv := &Server{
		config:           config.AdminHTTPConfig{Secret: "secret-123"},
		logger:           zap.NewNop(),
		gameDataReloader: &fakeGameDataReloader{err: errors.New("db down")},
	}
	req := httptest.NewRequest(http.MethodPost, "/api/admin/gamedata/reload", nil)
	req.Header.Set("X-Admin-Secret", "secret-123")
	rec := httptest.NewRecorder()
	srv.handleGameDataReload(rec, req)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", rec.Code)
	}
}
