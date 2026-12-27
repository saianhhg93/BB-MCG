// FIX_84 Part B handler tests: finishing at own master map and blocking remote Visit finish.
package quest

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix84QuestMemCharRepo struct {
	domainchar.Repository
	c *domainchar.Character
}

func (r *fix84QuestMemCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	cp := *r.c
	return &cp, nil
}
func (r *fix84QuestMemCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.c = &cp
	return nil
}

type fix84QuestMemRepo struct {
	domainquest.Repository
	active map[int]*domainquest.QuestProgress
}

func (r *fix84QuestMemRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	var out []*domainquest.QuestProgress
	for _, qp := range r.active {
		if qp.Status == domainquest.QuestStatusActive {
			out = append(out, qp)
		}
	}
	return out, nil
}
func (r *fix84QuestMemRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	return r.active[qid], nil
}
func (r *fix84QuestMemRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.active[qp.QuestID] = qp
	return nil
}
func (r *fix84QuestMemRepo) Delete(_ context.Context, id int64) error {
	for k, qp := range r.active {
		if qp.ID == id {
			delete(r.active, k)
		}
	}
	return nil
}
func (r *fix84QuestMemRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *fix84QuestMemRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

func newFix84QuestHandler(t *testing.T, mapID int, qid int, finishNPC float64) (*Handler, *rtmp.RPCContext, *fix84QuestMemRepo) {
	t.Helper()
	gm := gamedata.NewManager(nil, zap.NewNop())
	m1, _ := json.Marshal(models.MapTemplate{ID: 32, Name: "Thiên Khung"})
	m2, _ := json.Marshal(models.MapTemplate{ID: 3, Name: "Xuất Vân Thôn"})
	_ = gm.GetCache().LoadTable(models.TableMap, []json.RawMessage{m1, m2})
	n1, _ := json.Marshal(models.NpcTemplate{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32})
	n2, _ := json.Marshal(models.NpcTemplate{ID: 231, Name: "NPC Làng", Type: 1, PosMapID: 3})
	_ = gm.GetCache().LoadTable(models.TableNpc, []json.RawMessage{n1, n2})
	q1, _ := json.Marshal(models.QuestTemplate{ID: int64(qid), Name: "Q", Type: 3, StartNPC: -1, FinishNPC: finishNPC, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1})
	_ = gm.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1})

	char := &domainchar.Character{ID: 55, Level: 40, ClassID: 4, MapID: mapID}
	charRepo := &fix84QuestMemCharRepo{c: char}
	qRepo := &fix84QuestMemRepo{active: map[int]*domainquest.QuestProgress{
		qid: {ID: 1, CharacterID: 55, QuestID: qid, Status: domainquest.QuestStatusActive},
	}}
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gm)
	qs.SetCharacterRepository(charRepo)

	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gm)

	h := NewHandler(qs, zap.NewNop())
	h.SetGameDataManager(gm)
	h.SetItemService(itemSvc)
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("55")
	conn.SetSceneInfo(mapID, 55)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "55", Connection: conn}
	return h, ctx, qRepo
}

func TestClassQuest_FinishAtOwnMaster(t *testing.T) {
	hWrong, ctxWrong, repoWrong := newFix84QuestHandler(t, 3, 6051, -1)
	res, err := hWrong.FinishQuest(ctxWrong, []interface{}{map[string]interface{}{"i": float64(6051), "n": float64(489)}})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	m := res.(map[string]interface{})
	if m["flag"] != false {
		t.Fatalf("expected finish at wrong map to be rejected, got %+v", m)
	}
	if repoWrong.active[6051] == nil {
		t.Fatalf("quest must remain active after rejected finish")
	}

	hOK, ctxOK, _ := newFix84QuestHandler(t, 32, 6051, -1)
	resOK, err := hOK.FinishQuest(ctxOK, []interface{}{map[string]interface{}{"i": float64(6051)}})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resOK.(map[string]interface{})["flag"] != true {
		t.Fatalf("expected finish at own master map to succeed, got %+v", resOK)
	}
}

func TestClassQuest_VisitCannotFinishRemotely(t *testing.T) {
	hWrong, ctxWrong, _ := newFix84QuestHandler(t, 32, 6001, 231)
	res, err := hWrong.FinishQuest(ctxWrong, []interface{}{map[string]interface{}{"i": float64(6001), "n": float64(231)}})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if res.(map[string]interface{})["flag"] != false {
		t.Fatalf("expected Visit quest remote finish to be rejected, got %+v", res)
	}

	hOK, ctxOK, _ := newFix84QuestHandler(t, 3, 6001, 231)
	resOK, err := hOK.FinishQuest(ctxOK, []interface{}{map[string]interface{}{"i": float64(6001)}})
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if resOK.(map[string]interface{})["flag"] != true {
		t.Fatalf("expected Visit quest finish on target NPC map to succeed, got %+v", resOK)
	}
}
