// FIX_115 Part B tests: Phi Tặc (4671, order 2263, NPC 1143) and Hải Tặc (7667, order 4843, NPC 2167) start notice and loop-boss use.
package quest

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115QuestRepo struct {
	progress map[int]*domainquest.QuestProgress
}

func (r *fix115QuestRepo) Save(_ context.Context, p *domainquest.QuestProgress) error {
	r.progress[p.QuestID] = p
	return nil
}
func (r *fix115QuestRepo) FindByID(context.Context, int64) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *fix115QuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	return r.progress[qid], nil
}
func (r *fix115QuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	out := make([]*domainquest.QuestProgress, 0, len(r.progress))
	for _, qp := range r.progress {
		out = append(out, qp)
	}
	return out, nil
}
func (r *fix115QuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *fix115QuestRepo) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return r.FindActiveByCharacter(context.Background(), 0)
}
func (r *fix115QuestRepo) Update(_ context.Context, p *domainquest.QuestProgress) error {
	r.progress[p.QuestID] = p
	return nil
}
func (r *fix115QuestRepo) Delete(context.Context, int64) error { return nil }
func (r *fix115QuestRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *fix115QuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

type fix115LoopRepo struct {
	state *domainquest.LoopState
}

func (r *fix115LoopRepo) GetAll(context.Context, int64) ([]*domainquest.LoopState, error) {
	if r.state == nil {
		return nil, nil
	}
	return []*domainquest.LoopState{r.state}, nil
}
func (r *fix115LoopRepo) Upsert(_ context.Context, s *domainquest.LoopState) (*domainquest.LoopState, error) {
	r.state = s
	return s, nil
}
func (r *fix115LoopRepo) Deactivate(context.Context, int64, int) (bool, error) {
	if r.state == nil {
		return false, nil
	}
	r.state.Active = false
	return true, nil
}

type fix115QuestTransport struct {
	calls map[string][][]interface{}
}

func (t *fix115QuestTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	if t.calls == nil {
		t.calls = map[string][][]interface{}{}
	}
	t.calls[method] = append(t.calls[method], args)
	return nil
}

func (t *fix115QuestTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *fix115QuestTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix115QuestTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix115QuestTransport) Kind() string                                          { return "flash" }
func (t *fix115QuestTransport) Close() error                                          { return nil }
func (t *fix115QuestTransport) all(method string) [][]interface{}                     { return t.calls[method] }

func TestFix115_PhiTacStartItemNoticeHasNumericCountAndSuffix(t *testing.T) {
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)
	rawItems := []models.ItemTemplateTemplate{
		{ID: 2263, Name: "Lệnh Truy Bắt", Type: 508, Kind: 5, StackMax: 99},
		{ID: 4843, Name: "Mật Lệnh Hải Tặc", Type: 508, Kind: 5, StackMax: 99},
	}
	ib, _ := json.Marshal(rawItems)
	var iRows []json.RawMessage
	_ = json.Unmarshal(ib, &iRows)
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, iRows); err != nil {
		t.Fatalf("load items: %v", err)
	}

	char := domainchar.NewCharacter(uuid.New(), "QuestHero", 1, 0)
	char.ID = 91
	char.BagSlots = 60
	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)

	qRepo := &fix115QuestRepo{progress: map[int]*domainquest.QuestProgress{}}
	qSvc := appquest.NewService(qRepo, logger)
	h := NewHandler(qSvc, logger)
	h.SetItemService(itemSvc)
	h.SetGameDataManager(gd)

	for _, tc := range []struct {
		questID  int
		itemID   int
		wantName string
	}{
		{questID: 4671, itemID: 2263, wantName: "Lệnh Truy Bắt x"},
		{questID: 7667, itemID: 4843, wantName: "Mật Lệnh Hải Tặc x"},
	} {
		tr := &fix115QuestTransport{}
		conn := rtmp.NewConnection(1, nil, nil, logger)
		conn.SetTransport(tr)
		conn.SetCharacter(strconv.FormatInt(char.ID, 10))
		ctx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, CharacterID: strconv.FormatInt(char.ID, 10), ConnID: 1}

		h.grantQuestStartItems(ctx, char.ID, tc.questID)
		calls := tr.all("onAddItem")
		if len(calls) != 1 {
			t.Fatalf("quest %d: expected 1 onAddItem, got %v", tc.questID, calls)
		}
		notice := calls[0][0].(map[string]interface{})
		if s, ok := notice["s"].(int); !ok || s != 1 {
			t.Fatalf("quest %d: expected numeric s=1, got %T(%v)", tc.questID, notice["s"], notice["s"])
		}
		if notice["n"] != tc.wantName {
			t.Fatalf("quest %d: expected n=%q, got %q", tc.questID, tc.wantName, notice["n"])
		}
		if notice["i"] != tc.itemID {
			t.Fatalf("quest %d: expected item id %d, got %v", tc.questID, tc.itemID, notice["i"])
		}
	}
}

func TestFix115_PhiTacAndHaiTacSummonAndRefusal(t *testing.T) {
	logger := zap.NewNop()
	for _, tc := range []struct {
		questID int
		itemID  int
		npcID   int
		monster int
	}{
		{questID: 4671, itemID: 2263, npcID: 1143, monster: 775},
		{questID: 7667, itemID: 4843, npcID: 2167, monster: 477},
	} {
		qRepo := &fix115QuestRepo{progress: map[int]*domainquest.QuestProgress{}}
		lRepo := &fix115LoopRepo{}
		qSvc := appquest.NewService(qRepo, logger)
		qSvc.SetLoopRepository(lRepo)

		if _, err := qSvc.SummonLoopBoss(context.Background(), 91, tc.itemID, 3, 100, 100); err == nil {
			t.Fatalf("quest %d: expected refusal without active quest", tc.questID)
		}

		lRepo.state = &domainquest.LoopState{CharacterID: 91, LoopID: 4, Active: true, ActiveQuestID: tc.questID}
		qRepo.progress[tc.questID] = domainquest.NewQuestProgress(91, tc.questID, []domainquest.Objective{
			{Type: domainquest.ObjectiveKillMonster, Target: tc.monster, Required: 1, Current: 0},
		})
		summon, err := qSvc.SummonLoopBoss(context.Background(), 91, tc.itemID, 3, 100, 100)
		if err != nil || summon == nil || summon.NpcID != tc.npcID {
			t.Fatalf("quest %d: expected summon npc %d, got %+v err=%v", tc.questID, tc.npcID, summon, err)
		}

		qRepo.progress[tc.questID].Objectives[0].Current = 1
		if _, err := qSvc.SummonLoopBoss(context.Background(), 91, tc.itemID, 3, 100, 100); err == nil {
			t.Fatalf("quest %d: expected refusal after objective already complete", tc.questID)
		}
		_ = domainitem.SlotTypeQuestBag
	}
}

func TestFix115_R4_PhiTacAndHaiTacFullLoopFlow(t *testing.T) {
	logger := zap.NewNop()
	for _, tc := range []struct {
		questID  int
		itemID   int
		npcID    int
		monster  int
		wantName string
	}{
		{questID: 4671, itemID: 2263, npcID: 1143, monster: 775, wantName: "Lệnh Truy Bắt x"},
		{questID: 7667, itemID: 4843, npcID: 2167, monster: 477, wantName: "Mật Lệnh Hải Tặc x"},
	} {
		t.Run(strconv.Itoa(tc.questID), func(t *testing.T) {
			gd := gamedata.NewManager(nil, logger)
			rawItems := []models.ItemTemplateTemplate{
				{ID: int64(tc.itemID), Name: tc.wantName[:len(tc.wantName)-2], Type: 508, Kind: 5, StackMax: 99},
			}
			ib, _ := json.Marshal(rawItems)
			var iRows []json.RawMessage
			_ = json.Unmarshal(ib, &iRows)
			_ = gd.GetCache().LoadTable(models.TableItemTemplate, iRows)

			rawLoops := []models.QuestLoopTemplate{
				{ID: 4, Num: 10, MinLevel: 1, MaxLevel: 200, Name: "Trị An"},
			}
			lb, _ := json.Marshal(rawLoops)
			var lRows []json.RawMessage
			_ = json.Unmarshal(lb, &lRows)
			_ = gd.GetCache().LoadTable(models.TableQuestLoop, lRows)

			rawQuests := []models.QuestTemplate{
				{ID: int64(tc.questID), Name: "Phi Tặc Loop", Type: 7, SubType: "7-4", StartNPC: -1, FinishNPC: 277, MinLevel: 1, MaxLevel: 200, Gender: 2, ReqClass: "all"},
			}
			qb, _ := json.Marshal(rawQuests)
			var qRows []json.RawMessage
			_ = json.Unmarshal(qb, &qRows)
			_ = gd.GetCache().LoadTable(models.TableQuest, qRows)

			rawReq := []models.QuestRequireTemplate{
				{ID: int64(tc.questID * 10), Qid: float64(tc.questID), ItemID: float64(tc.monster), Num: 1, Type: 12, Kind: 2, Q: 1},
			}
			rqb, _ := json.Marshal(rawReq)
			var rqRows []json.RawMessage
			_ = json.Unmarshal(rqb, &rqRows)
			_ = gd.GetCache().LoadTable(models.TableQuestRequire, rqRows)

			char := domainchar.NewCharacter(uuid.New(), "LoopHero", 1, 0)
			char.ID = 92
			char.Level = 60
			char.BagSlots = 60
			charRepo := memrepo.NewCharacters(char)
			itemRepo := memrepo.NewItems()
			itemSvc := appitem.NewService(itemRepo, logger)
			itemSvc.SetGameDataManager(gd)
			itemSvc.SetCharacterRepository(charRepo)

			qRepo := &fix115QuestRepo{progress: map[int]*domainquest.QuestProgress{
				tc.questID: domainquest.NewQuestProgress(char.ID, tc.questID, []domainquest.Objective{
					{Type: domainquest.ObjectiveKillMonster, Target: tc.monster, Required: 1, Current: 0},
				}),
			}}
			lRepo := &fix115LoopRepo{state: &domainquest.LoopState{CharacterID: char.ID, LoopID: 4, Active: true, ActiveQuestID: tc.questID}}
			qSvc := appquest.NewService(qRepo, logger)
			qSvc.SetGameDataManager(gd)
			qSvc.SetCharacterRepository(charRepo)
			qSvc.SetItemService(itemSvc)
			qSvc.SetLoopRepository(lRepo)

			h := NewHandler(qSvc, logger)
			h.SetItemService(itemSvc)
			h.SetGameDataManager(gd)
			h.SetCharacterService(nil)

			tr := &fix115QuestTransport{}
			conn := rtmp.NewConnection(1, nil, nil, logger)
			conn.SetTransport(tr)
			conn.SetCharacter(strconv.FormatInt(char.ID, 10))
			ctx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, CharacterID: strconv.FormatInt(char.ID, 10), ConnID: 1}

			h.grantQuestStartItems(ctx, char.ID, tc.questID)
			addCalls := tr.all("onAddItem")
			if len(addCalls) != 1 {
				t.Fatalf("expected 1 onAddItem on start, got %v", addCalls)
			}
			notice := addCalls[0][0].(map[string]interface{})
			if notice["s"] != 1 || notice["n"] != tc.wantName {
				t.Fatalf("unexpected start notice: %+v", notice)
			}

			summon, err := qSvc.SummonLoopBoss(ctx.Context, char.ID, tc.itemID, 3, 100, 100)
			if err != nil || summon.NpcID != tc.npcID {
				t.Fatalf("SummonLoopBoss want npc %d, got %+v err=%v", tc.npcID, summon, err)
			}

			updated, err := qSvc.OnMonsterKilled(ctx.Context, char.ID, tc.monster)
			if err != nil || len(updated) != 1 || updated[0].Objectives[0].Current != 1 {
				t.Fatalf("OnMonsterKilled(%d) want 1/1, got %+v err=%v", tc.monster, updated, err)
			}
			qpAfterKill := qRepo.progress[tc.questID]
			if !qpAfterKill.CanComplete() {
				t.Fatalf("after kill CanComplete=false; status=%d obj=%+v", qpAfterKill.Status, qpAfterKill.Objectives)
			}

			_, rewards, err := qSvc.CompleteQuest(ctx.Context, char.ID, tc.questID)
			if err != nil {
				t.Fatalf("CompleteQuest(%d) err: %v", tc.questID, err)
			}
			if nextQP, ok := rewards["loopNextQuest"].(*domainquest.QuestProgress); ok && nextQP != nil {
				h.grantQuestStartItems(ctx, char.ID, nextQP.QuestID)
				if nextQP.QuestID == tc.questID && len(tr.all("onAddItem")) < 2 {
					t.Fatalf("next round rolling %d must grant a fresh order", tc.questID)
				}
			}
		})
	}
}
