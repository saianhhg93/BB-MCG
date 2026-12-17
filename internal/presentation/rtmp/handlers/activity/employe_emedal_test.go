// Unit tests for Explorer Medal charge/gold RPCs (initEMPanel, levelUpEMedalByGold) and MWSJ employe handlers.
package activity

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	appexplorermedal "mcgame-server/internal/application/explorermedal"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func loadExplorerMedalTestGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	raw := []json.RawMessage{
		json.RawMessage(`{"id":1,"cost":100,"prop_type1":1,"prop_num1":50}`),
		json.RawMessage(`{"id":2,"cost":500,"prop_type1":1,"prop_num1":100}`),
		json.RawMessage(`{"id":3,"cost":1000,"prop_type1":1,"prop_num1":200}`),
	}
	if err := mgr.GetCache().LoadTable("TBL_EXPLORER_MEDAL", raw); err != nil {
		t.Fatalf("LoadTable: %v", err)
	}
	return mgr
}

func TestExplorerMedalChargePreservationAndGoldLevelUp(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "medal", 50, 0)
	char.ID = 90
	char.Gold = 1000

	featureRepo := &premiumHandlerStatFeatureRepo{}
	_ = featureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: 90,
		FeatureKey:  domainfeature.FeatureExplorerMedal,
		State:       map[string]interface{}{"info": "0|100|60"},
	})
	charRepo := &premiumHandlerCharacterRepo{char: char}

	svc := appexplorermedal.NewService(featureRepo, loadExplorerMedalTestGameData(t))
	svc.SetCharacterRepository(charRepo)

	h := NewHandler(nil, zap.NewNop())
	h.SetExplorerMedalService(svc)
	h.SetCharacterRepository(charRepo)

	rpcCtx := &rtmp.RPCContext{
		ConnID:      10,
		CharacterID: "90",
		Context:     ctx,
		Connection:  rtmp.NewConnection(10, &premiumStubNetConn{}, nil, zap.NewNop()),
	}

	initRes, err := h.InitEMPanel(rpcCtx, nil)
	if err != nil {
		t.Fatalf("InitEMPanel error = %v", err)
	}
	arr := initRes.([]interface{})
	if len(arr) != 4 || arr[0] != 0 || arr[2] != 100 || arr[3] != 60 {
		t.Fatalf("InitEMPanel = %v, want [0 propMap 100 60]", arr)
	}

	if _, err := h.LevelUpEMedal(rpcCtx, nil); err != nil {
		t.Fatalf("LevelUpEMedal error = %v", err)
	}
	lvl, score, charge, _ := svc.GetStateWithCharge(ctx, 90)
	if lvl != 1 || score != 100 || charge != 60 {
		t.Fatalf("after LevelUpEMedal got (%d,%d,%d), want (1,100,60)", lvl, score, charge)
	}

	if _, err := h.LevelUpEMedalByGold(rpcCtx, []interface{}{float64(90), float64(1)}); err != nil {
		t.Fatalf("LevelUpEMedalByGold error = %v", err)
	}
	lvl, _, charge, _ = svc.GetStateWithCharge(ctx, 90)
	if lvl != 2 || charge != 110 || charRepo.char.Gold != 500 {
		t.Fatalf("after gold upgrade lvl=%d charge=%d gold=%d, want 2, 110, 500", lvl, charge, charRepo.char.Gold)
	}
}

func TestEmployePanelAndStartProcess(t *testing.T) {
	ctx := context.Background()
	char := domainchar.NewCharacter(uuid.New(), "emp", 50, 0)
	char.ID = 91
	char.Gold = 500

	featureRepo := &premiumHandlerStatFeatureRepo{}
	charRepo := &premiumHandlerCharacterRepo{char: char}

	h := NewHandler(nil, zap.NewNop())
	h.SetStatFeatureRepository(featureRepo)
	h.SetCharacterRepository(charRepo)

	rpcCtx := &rtmp.RPCContext{
		ConnID:      11,
		CharacterID: "91",
		Context:     ctx,
		Connection:  rtmp.NewConnection(11, &premiumStubNetConn{}, nil, zap.NewNop()),
	}

	if _, err := h.OpenMWSJEmpolyePanel(rpcCtx, []interface{}{float64(91), float64(101)}); err != nil {
		t.Fatalf("OpenMWSJEmpolyePanel error = %v", err)
	}

	req := map[string]interface{}{"bid": float64(0), "count": float64(2), "level": float64(3)}
	if _, err := h.StartEmployeProcess(rpcCtx, []interface{}{float64(91), req}); err != nil {
		t.Fatalf("StartEmployeProcess error = %v", err)
	}
	if charRepo.char.Gold != 440 {
		t.Fatalf("Gold after hiring 2x lv3 NPCs = %d, want 440", charRepo.char.Gold)
	}

	today := time.Now().Format("20060102")
	st := featureRepo.characterState[91][featureKeyEmploye]
	if st == nil || st["date"] != today || st["count"] != 1 {
		t.Fatalf("expected employe_daily {date:%s count:1}, got %+v", today, st)
	}
}
