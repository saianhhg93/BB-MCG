// FIX_78 Part A test (#1): verifies FinishQuest on Thần Tu loop (lid=7) sends exactly one
// onInitViewProp callback with the persisted spirituality value.
package quest

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX78A_SpiritualityLoopFinishSendsInitViewProp(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	l7, _ := json.Marshal(models.QuestLoopTemplate{ID: 7, Name: "Thần Tu", Num: 10, Refresh: 600, MinLevel: 1, MaxLevel: 160})
	q7001, _ := json.Marshal(models.QuestTemplate{ID: 7001, Name: "Thần Tu 1", Type: 7, SubType: "7-7", MinLevel: 1, MaxLevel: 160, Gender: 2})
	_ = gd.GetCache().LoadTable(models.TableQuestLoop, []json.RawMessage{l7})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q7001})

	c := domainchar.NewCharacter(uuid.New(), "SpiritLoop", 1, 0)
	c.ID, c.Level, c.BagSlots, c.Spirituality = 1, 100, 60, "0"
	charRepo := &r1CharRepo{c: c}
	itemSvc := appitem.NewService(&r1EmptyItemRepo{}, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	qs := appquest.NewService(&r1QuestRepo{}, zap.NewNop())
	qs.SetGameDataManager(gd)
	qs.SetCharacterRepository(charRepo)
	qs.SetLoopRepository(&r1LoopRepo{})

	h := NewHandler(qs, zap.NewNop())
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)

	tr := &notifyTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	rpcCtx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	if _, _, err := qs.TakeLoop(rpcCtx.Context, c.ID, 7); err != nil {
		t.Fatal(err)
	}
	res, err := h.FinishQuest(rpcCtx, []interface{}{float64(7001)})
	if err != nil {
		t.Fatalf("FinishQuest error: %v", err)
	}
	if m, ok := res.(map[string]interface{}); !ok || m["flag"] != true {
		t.Fatalf("FinishQuest failed: %#v", res)
	}
	initCalls := 0
	var gotSpirit interface{}
	for _, call := range tr.calls {
		if call.method == "onInitViewProp" && len(call.args) > 0 {
			initCalls++
			if props, ok := call.args[0].(map[string]interface{}); ok {
				gotSpirit = props["spirituality"]
			}
		}
	}
	if initCalls != 1 {
		t.Fatalf("expected 1 onInitViewProp after Thần Tu round, got %d", initCalls)
	}
	if gotSpirit != charRepo.c.Spirituality || gotSpirit != "6000" {
		t.Fatalf("onInitViewProp spirituality=%#v, db=%q, want 6000", gotSpirit, charRepo.c.Spirituality)
	}
}
