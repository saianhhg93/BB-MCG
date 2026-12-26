package quest

import (
	"context"
	"encoding/json"
	"testing"

	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type b2CharRepo struct {
	domainchar.Repository
	c *domainchar.Character
}

func (r *b2CharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}

type b2QuestRepo struct {
	domainquest.Repository
	saved []*domainquest.QuestProgress
}

func (r *b2QuestRepo) FindByCharacterAndQuest(context.Context, int64, int) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *b2QuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return r.saved, nil
}
func (r *b2QuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *b2QuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}
func (r *b2QuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.saved = append(r.saved, qp)
	return nil
}

func TestFIX66B2_TakeQuestRejectsType7And9AndTakeBuildQuestObjectArg(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q7, _ := json.Marshal(models.QuestTemplate{ID: 7001, Name: "Loop", Type: 7, Gender: 2})
	q9, _ := json.Marshal(models.QuestTemplate{ID: 7002, Name: "CB", Type: 9, Gender: 2})
	q1, _ := json.Marshal(models.QuestTemplate{ID: 7003, Name: "Build", Type: 1, Gender: 2})
	req, _ := json.Marshal(models.QuestRequireTemplate{ID: 1, Qid: 7003, Kind: 2, ItemID: 55, Num: 3})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q7, q9, q1})
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, []json.RawMessage{req})

	repo := &b2QuestRepo{}
	qs := appquest.NewService(repo, zap.NewNop())
	qs.SetGameDataManager(gd)
	c := domainchar.NewCharacter(uuid.New(), "Hero", 1, 0)
	c.ID, c.Level = 1, 120
	qs.SetCharacterRepository(&b2CharRepo{c: c})
	h := NewHandler(qs, zap.NewNop())
	tr := &notifyTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	for _, qid := range []int{7001, 7002} {
		res, err := h.TakeQuest(ctx, []interface{}{float64(qid), float64(100)})
		m, ok := res.(map[string]interface{})
		if err != nil || !ok || m["flag"] != false || m["info"] == "" {
			t.Fatalf("TakeQuest(%d) must reject with Vietnamese flag/info, got %#v err=%v", qid, res, err)
		}
	}

	fakeObj := []interface{}{map[string]interface{}{"type": float64(2), "target": float64(999), "current": float64(1), "required": float64(1)}}
	res, err := h.TakeBuildQuest(ctx, []interface{}{map[string]interface{}{"id": float64(7003), "nid": float64(100)}, fakeObj})
	if err != nil || res != nil {
		t.Fatalf("TakeBuildQuest object arg must return (nil, nil), got res=%#v err=%v", res, err)
	}
	if len(repo.saved) != 1 || len(repo.saved[0].Objectives) != 1 || repo.saved[0].Objectives[0].Target != 55 {
		t.Fatalf("TakeBuildQuest must ignore client fake objectives and use DB: %#v", repo.saved)
	}
}

func TestFIX66B2_TakeCBQuestCacheMissAndStableIndices(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	q1, _ := json.Marshal(models.QuestTemplate{ID: 8101, Name: "CB1", Type: 9, Gender: 2})
	q2, _ := json.Marshal(models.QuestTemplate{ID: 8102, Name: "CB2", Type: 9, Gender: 2})
	q3, _ := json.Marshal(models.QuestTemplate{ID: 8103, Name: "CB3", Type: 9, Gender: 2})
	r1, _ := json.Marshal(models.QuestRequireTemplate{ID: 1, Qid: 8101, Kind: 2, ItemID: 11, Num: 1})
	r2, _ := json.Marshal(models.QuestRequireTemplate{ID: 2, Qid: 8102, Kind: 2, ItemID: 12, Num: 2})
	r3, _ := json.Marshal(models.QuestRequireTemplate{ID: 3, Qid: 8103, Kind: 2, ItemID: 13, Num: 3})
	_ = gd.GetCache().LoadTable(models.TableQuest, []json.RawMessage{q1, q2, q3})
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, []json.RawMessage{r1, r2, r3})

	repo := &b2QuestRepo{}
	qs := appquest.NewService(repo, zap.NewNop())
	qs.SetGameDataManager(gd)
	c := domainchar.NewCharacter(uuid.New(), "Hero", 1, 0)
	c.ID, c.Level = 1, 120
	qs.SetCharacterRepository(&b2CharRepo{c: c})
	h := NewHandler(qs, zap.NewNop())
	tr := &notifyTestTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}

	missRes, err := h.TakeCBQuest(ctx, []interface{}{float64(0)})
	if err != nil || missRes.(map[string]interface{})["f"] != false {
		t.Fatalf("cache miss must return f=false, got %#v err=%v", missRes, err)
	}
	foundMsg := false
	for _, c := range tr.calls {
		if c.method == "onSystemMidMsg" && len(c.args) > 0 && c.args[0] == "Bảng treo thưởng đã đổi, hãy mở lại." {
			foundMsg = true
		}
	}
	if !foundMsg {
		t.Fatalf("cache miss must send onSystemMidMsg")
	}

	qs.SaveCallBoardSession(1, []int{8101, 8102, 8103})
	for _, idx := range []int{0, 2, 1} {
		res, err := h.TakeCBQuest(ctx, []interface{}{float64(idx)})
		m := res.(map[string]interface{})
		if err != nil || m["f"] != true || m["i"] != idx {
			t.Fatalf("TakeCBQuest(%d) failed: res=%#v err=%v", idx, res, err)
		}
	}
	if len(repo.saved) != 3 || repo.saved[0].QuestID != 8101 || repo.saved[1].QuestID != 8103 || repo.saved[2].QuestID != 8102 {
		t.Fatalf("unexpected accepted CB quest order: %#v", repo.saved)
	}
	if repo.saved[1].Objectives[0].Target != 13 || repo.saved[1].Objectives[0].Required != 3 {
		t.Fatalf("CB quest must use real quest_require objectives: %#v", repo.saved[1].Objectives)
	}
}
