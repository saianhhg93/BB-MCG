// Regression tests for FIX_28 marriage NPC (852, 1281, 1282) click menus and script actions.
package npc

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appmarriage "mcgame-server/internal/application/marriage"
	domainchar "mcgame-server/internal/domain/character"
	domainmarriage "mcgame-server/internal/domain/marriage"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type captureCallbackTransport struct {
	calls []string
}

func (t *captureCallbackTransport) WriteCommand(_ context.Context, method string, _ []interface{}) error {
	t.calls = append(t.calls, method)
	return nil
}
func (t *captureCallbackTransport) WriteCommandSync(_ context.Context, method string, _ []interface{}) error {
	t.calls = append(t.calls, method)
	return nil
}
func (t *captureCallbackTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error {
	return nil
}
func (t *captureCallbackTransport) WriteError(_ context.Context, _ int64, _ error) error { return nil }
func (t *captureCallbackTransport) Kind() string                                         { return "mock" }
func (t *captureCallbackTransport) Close() error                                         { return nil }

type npcTestMarriageRepo struct {
	rec *domainmarriage.MarriageRecord
}

func (r *npcTestMarriageRepo) FindByPartner(context.Context, int64) (*domainmarriage.MarriageRecord, error) {
	return r.rec, nil
}
func (r *npcTestMarriageRepo) Create(context.Context, *domainmarriage.MarriageRecord) error { return nil }
func (r *npcTestMarriageRepo) ListRanks(context.Context, int, int) ([]*domainmarriage.CoupleRank, error) {
	return nil, nil
}
func (r *npcTestMarriageRepo) AddIntimacy(context.Context, int64, int) (int, error) { return 0, nil }
func (r *npcTestMarriageRepo) Divorce(context.Context, int64) (bool, error) {
	if r.rec == nil {
		return false, nil
	}
	r.rec = nil
	return true, nil
}
func (r *npcTestMarriageRepo) UpgradeRing(_ context.Context, _ int64, ringType int) (bool, error) {
	if r.rec == nil {
		return false, nil
	}
	r.rec.RingType = ringType
	return true, nil
}

func TestMarriageNPC_ClicksAndScripts(t *testing.T) {
	char := &domainchar.Character{ID: 1, Name: "Hero", Gender: 1, MoneyBind: 600000}
	charRepo := &npcHealCharacterRepo{char: char}
	charSvc := appchar.NewService(charRepo, zap.NewNop())
	mRepo := &npcTestMarriageRepo{rec: &domainmarriage.MarriageRecord{ID: 3, Partner1ID: 1, Partner2ID: 2, RingType: 1}}
	mSvc := appmarriage.NewService(charRepo, mRepo, nil, zap.NewNop())

	h := NewHandler(nil, charSvc, nil, infrartmp.NewSceneManager(), nil, zap.NewNop())
	h.SetMarriageService(mSvc)

	tr := &captureCallbackTransport{}
	conn := infrartmp.NewConnection(1, &questBattleStubNetConn{}, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn, ConnID: 1}

	for _, npcID := range []int{852, 1281, 1282} {
		if _, err := h.ClickNpc(ctx, []interface{}{float64(npcID)}); err != nil {
			t.Fatalf("ClickNpc(%d) error = %v", npcID, err)
		}
	}
	if _, err := h.NpcScript(ctx, []interface{}{"marriage_upgrade_ring"}); err != nil {
		t.Fatalf("marriage_upgrade_ring error = %v", err)
	}
	if _, err := h.NpcScript(ctx, []interface{}{"marriage_start_ceremony"}); err != nil {
		t.Fatalf("marriage_start_ceremony error = %v", err)
	}
	if _, err := h.NpcScript(ctx, []interface{}{"marriage_open_book_list"}); err != nil {
		t.Fatalf("marriage_open_book_list error = %v", err)
	}
	if _, err := h.NpcScript(ctx, []interface{}{"marriage_divorce"}); err != nil {
		t.Fatalf("marriage_divorce error = %v", err)
	}
	if len(tr.calls) < 7 {
		t.Fatalf("expected callbacks for clicks and scripts, got %v", tr.calls)
	}
}
