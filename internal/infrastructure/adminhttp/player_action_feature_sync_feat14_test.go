// Unit tests verifying executeSetFeatureState syncs live callbacks and stats when target character is online.
package adminhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"go.uber.org/zap"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

type captureAdminTransport struct {
	callbacks []string
}

func (t *captureAdminTransport) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	t.callbacks = append(t.callbacks, method)
	return nil
}
func (t *captureAdminTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *captureAdminTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error {
	return nil
}
func (t *captureAdminTransport) WriteError(_ context.Context, _ int64, _ error) error { return nil }
func (t *captureAdminTransport) Kind() string                                       { return "rtmp" }
func (t *captureAdminTransport) Close() error                                       { return nil }

type stubSessionProvider struct {
	conn *rtmp.Connection
}

func (s *stubSessionProvider) GetOnlineSessionSnapshots() []rtmp.OnlineSessionSnapshot { return nil }
func (s *stubSessionProvider) GetConnectionByCharacterID(charID string) *rtmp.Connection {
	if s.conn != nil && s.conn.GetSession().CharacterID == charID {
		return s.conn
	}
	return nil
}
func (s *stubSessionProvider) BroadcastToAll(string, interface{}) {}

type stubAdminStatRefresher struct {
	called bool
}

func (r *stubAdminStatRefresher) ApplyCharacterElementState(context.Context, *character.Character) {}
func (r *stubAdminStatRefresher) ApplyCharacterMakerSetState(context.Context, *character.Character) {
}
func (r *stubAdminStatRefresher) AggregateEquipmentStats(context.Context, int64) character.EquipmentStatBonuses {
	r.called = true
	return character.NewEquipmentStatBonuses()
}

func TestExecuteSetFeatureState_LiveSessionSyncAndStatRefresh(t *testing.T) {
	store := &fakeStatFeatureStore{}
	tr := &captureAdminTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("1")
	conn.SetTransport(tr)
	refresher := &stubAdminStatRefresher{}

	server := &Server{
		logger:           zap.NewNop(),
		statFeatureStore: store,
		sessionProvider:  &stubSessionProvider{conn: conn},
		statRefresher:    refresher,
	}

	char := newFeatureStateChar()
	char.ID = 1
	rec := httptest.NewRecorder()
	server.executeSetFeatureState(rec, context.Background(), char,
		json.RawMessage(`{"featureKey":"monster_heart","state":{"bag":{"ji":{"1920":{"itemId":1920,"n":3}}}}}`))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	var resp adminActionResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("unmarshal response: %v", err)
	}
	if resp.DeliveryMode != "live_session" {
		t.Fatalf("deliveryMode = %q, want live_session", resp.DeliveryMode)
	}
	if !refresher.called {
		t.Fatal("expected statRefresher to recompute character bonuses for monster_heart")
	}
	seen := map[string]bool{}
	for _, cb := range tr.callbacks {
		seen[cb] = true
	}
	for _, want := range []string{"updateMonsterHeartPanel", "onInitViewProp", "onUPP"} {
		if !seen[want] {
			t.Fatalf("missing callback %q in %v", want, tr.callbacks)
		}
	}
}
