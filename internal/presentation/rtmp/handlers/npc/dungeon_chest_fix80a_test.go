// FIX_80A Part C tests: Floor 4 chests grant item 295, block OnProductReady, and unlock gate 1425 (Q1).
package npc

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap/zaptest"
)

type dtTestQuestRepo struct {
	progress  []*domainquest.QuestProgress
	completed []int
}

func (r *dtTestQuestRepo) Save(_ context.Context, p *domainquest.QuestProgress) error {
	r.progress = append(r.progress, p)
	return nil
}
func (r *dtTestQuestRepo) FindByID(context.Context, int64) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *dtTestQuestRepo) FindByCharacterAndQuest(_ context.Context, cid int64, qid int) (*domainquest.QuestProgress, error) {
	for _, p := range r.progress {
		if p != nil && p.CharacterID == cid && p.QuestID == qid {
			return p, nil
		}
	}
	return nil, nil
}
func (r *dtTestQuestRepo) FindActiveByCharacter(_ context.Context, cid int64) ([]*domainquest.QuestProgress, error) {
	var out []*domainquest.QuestProgress
	for _, p := range r.progress {
		if p != nil && p.CharacterID == cid && p.Status == 0 {
			out = append(out, p)
		}
	}
	return out, nil
}
func (r *dtTestQuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *dtTestQuestRepo) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return r.progress, nil
}
func (r *dtTestQuestRepo) Update(context.Context, *domainquest.QuestProgress) error { return nil }
func (r *dtTestQuestRepo) Delete(context.Context, int64) error                      { return nil }
func (r *dtTestQuestRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *dtTestQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return r.completed, nil
}

func TestDesertTreasureChests_Grant295AndRejectProductReady(t *testing.T) {
	logger := zaptest.NewLogger(t)
	charRepo := &dtTestCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "P1", Level: 60, MapID: 503},
	}}
	itemRepo := newDTTestItemRepo()
	itemSvc := appitem.NewService(itemRepo, logger)
	questRepo := &dtTestQuestRepo{
		progress: []*domainquest.QuestProgress{{CharacterID: 1, QuestID: 1462, Status: 0}},
	}
	gd := gamedata.NewManager(nil, logger)
	questSvc := appquest.NewService(questRepo, logger)
	questSvc.SetGameDataManager(gd)

	dRepo := &npcMemDungeonRepo{runs: make(map[int64]*dungeonrun.Run)}
	dSvc := dungeonrun.NewService(dRepo)
	spec, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	_, err := dSvc.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1})
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	h := NewHandler(nil, appchar.NewService(charRepo, logger), questSvc, infrartmp.NewSceneManager(), nil, logger)
	h.SetItemService(itemSvc)
	h.SetGameDataManager(gd)
	h.SetDungeonRunService(dSvc)

	conn := infrartmp.NewConnection(1, nil, nil, logger)
	conn.SetTransport(&spyNPCTransport{})
	conn.SetChannelID(1)
	conn.SetSceneInfo(503, 1)
	ctx := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	for _, chestNPC := range []int{195, 196, 197, 201, 202} {
		resp, err := h.OnProductReady(ctx, []interface{}{map[string]interface{}{"nid": float64(chestNPC), "gid": float64(1)}})
		if err != nil || resp != "e" {
			t.Fatalf("OnProductReady(%d) must be rejected with 'e', got resp=%v err=%v", chestNPC, resp, err)
		}
	}

	handled, err := h.tryHandleDesertTreasureChestClick(ctx, 1, 195)
	if !handled || err != nil {
		t.Fatalf("chest 195 click failed: handled=%v err=%v", handled, err)
	}
	if countBagTemplate(t, itemSvc, 1, 295) != 1 || countBagTemplate(t, itemSvc, 1, 2) != 0 {
		t.Fatalf("chest 195 must grant item 295 (got %d) and NOT item 2 (got %d)", countBagTemplate(t, itemSvc, 1, 295), countBagTemplate(t, itemSvc, 1, 2))
	}

	handled, err = h.tryHandleDesertTreasureChestClick(ctx, 1, 201)
	if !handled || err != nil {
		t.Fatalf("second chest click failed: handled=%v err=%v", handled, err)
	}
	if countBagTemplate(t, itemSvc, 1, 295) != 1 {
		t.Fatal("must not grant a duplicate 295 when player already holds one")
	}

	items, _ := itemSvc.GetInventory(context.Background(), 1)
	for _, it := range items {
		if it != nil && it.TemplateID == 295 {
			_ = itemRepo.Delete(context.Background(), it.ID)
		}
	}
	_, _ = h.tryHandleDesertTreasureChestClick(ctx, 1, 202)
	if countBagTemplate(t, itemSvc, 1, 295) != 1 {
		t.Fatal("player who lost 295 during 1462 must be able to claim it again")
	}
	_ = domainitem.SlotTypeBag
}
