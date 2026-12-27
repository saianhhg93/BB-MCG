// FIX_84 Part C tests for class herb NPCs 1681-1686 (3260-3265), cap enforcement, concurrency, bag full, and end-to-end finish.
package npc

import (
	"context"
	"encoding/json"
	"sync"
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

type herbTestNotify struct {
	mu    sync.Mutex
	calls int
}

func (n *herbTestNotify) PushCollectQuestNpcStates(*rtmp.RPCContext, int64) {
	n.mu.Lock()
	n.calls++
	n.mu.Unlock()
}

func (n *herbTestNotify) PushNpcQuestStates(*rtmp.RPCContext, int64, []int) {}

type herbTestQuestRepo struct {
	domainquest.Repository
	mu     sync.Mutex
	active map[int]*domainquest.QuestProgress
	nextID int64
}

func newHerbTestQuestRepo(active ...*domainquest.QuestProgress) *herbTestQuestRepo {
	m := make(map[int]*domainquest.QuestProgress)
	for _, qp := range active {
		m[qp.QuestID] = qp
	}
	return &herbTestQuestRepo{active: m, nextID: 10}
}

func (r *herbTestQuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainquest.QuestProgress
	for _, qp := range r.active {
		if qp.Status == domainquest.QuestStatusActive {
			out = append(out, qp)
		}
	}
	return out, nil
}
func (r *herbTestQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.active[qid], nil
}
func (r *herbTestQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.nextID++
	qp.ID = r.nextID
	r.active[qp.QuestID] = qp
	return nil
}
func (r *herbTestQuestRepo) Update(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.active[qp.QuestID] = qp
	return nil
}
func (r *herbTestQuestRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	for k, qp := range r.active {
		if qp.ID == id {
			delete(r.active, k)
		}
	}
	return nil
}
func (r *herbTestQuestRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *herbTestQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

func newHerbTestHarness(t *testing.T, active ...*domainquest.QuestProgress) (*Handler, *appitem.Service, *memrepo.Items, *herbTestQuestRepo, *herbTestNotify, *rtmp.RPCContext, *fix66CaptureTransport) {
	t.Helper()
	gm := gamedata.NewManager(nil, zap.NewNop())
	var itemRaws, npcRaws, qRaws []json.RawMessage
	for id := 3260; id <= 3265; id++ {
		b, _ := json.Marshal(models.ItemTemplateTemplate{ID: int64(id), Name: "Duoc Lieu", Kind: 5, StackMax: 99999})
		itemRaws = append(itemRaws, b)
	}
	for i, mapID := range []int{12, 13, 11, 32, 39, 25} {
		b, _ := json.Marshal(models.NpcTemplate{ID: int64(1681 + i), Name: "NPC Duoc Lieu", Type: 1, PosMapID: float64(mapID)})
		npcRaws = append(npcRaws, b)
	}
	mRaw, _ := json.Marshal(models.NpcTemplate{ID: 310, Name: "Đạo Sư Bàn Địa", Type: 11, ClassID: 1, PosMapID: 12})
	npcRaws = append(npcRaws, mRaw)
	q6051, _ := json.Marshal(models.QuestTemplate{ID: 6051, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1})
	q6052, _ := json.Marshal(models.QuestTemplate{ID: 6052, Name: "Thu Thập Đặc Sản", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 20, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 1})
	qRaws = append(qRaws, q6051, q6052)
	_ = gm.GetCache().LoadTable(models.TableItemTemplate, itemRaws)
	_ = gm.GetCache().LoadTable(models.TableNpc, npcRaws)
	_ = gm.GetCache().LoadTable(models.TableQuest, qRaws)

	char := domainchar.NewCharacter(uuid.New(), "HerbHero", 1, 0)
	char.ID = 88
	char.Level = 50
	char.ClassID = 1
	char.MapID = 12
	charRepo := &fix66NPCCharRepo{c: char}
	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gm)

	qRepo := newHerbTestQuestRepo(active...)
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gm)
	qs.SetCharacterRepository(charRepo)
	qs.SetItemService(itemSvc)

	notify := &herbTestNotify{}
	h := &Handler{questService: qs, itemService: itemSvc, gameData: gm, questNotify: notify, logger: zap.NewNop()}
	tr := &fix66CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("88")
	conn.SetSceneInfo(12, 88)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "88", Connection: conn}
	return h, itemSvc, itemRepo, qRepo, notify, ctx, tr
}

func makeHerbQuest(qid int, targets ...int) *domainquest.QuestProgress {
	var objs []domainquest.Objective
	for _, tid := range targets {
		objs = append(objs, domainquest.Objective{Type: domainquest.ObjectiveCollectItem, Target: tid, Required: 2, ItemTableType: 29, Quality: -1})
	}
	return &domainquest.QuestProgress{ID: int64(qid), CharacterID: 88, QuestID: qid, Status: domainquest.QuestStatusActive, Objectives: objs}
}

func TestClassHerb_AllSixNPCs(t *testing.T) {
	h, itemSvc, _, _, _, ctx, _ := newHerbTestHarness(t,
		makeHerbQuest(6051, 3260, 3261, 3262),
		makeHerbQuest(6052, 3263, 3264, 3265),
	)
	for i := 0; i < 6; i++ {
		npcID := 1681 + i
		itemID := 3260 + i
		handled, err := h.tryHandleClassHerbNPCClick(ctx, 88, npcID)
		if !handled || err != nil {
			t.Fatalf("npc %d handled=%v err=%v", npcID, handled, err)
		}
		cnt, _ := itemSvc.CountCarriedItemsByTemplate(ctx.Context, 88, itemID, 29, -1)
		if cnt != 1 {
			t.Fatalf("npc %d expected 1 of item %d, got %d", npcID, itemID, cnt)
		}
	}
}

func TestClassHerb_NotBeyondNeed(t *testing.T) {
	h, itemSvc, _, _, _, ctx, _ := newHerbTestHarness(t, makeHerbQuest(6051, 3260))
	for i := 0; i < 5; i++ {
		_, _ = h.tryHandleClassHerbNPCClick(ctx, 88, 1681)
	}
	cnt, _ := itemSvc.CountCarriedItemsByTemplate(ctx.Context, 88, 3260, 29, -1)
	if cnt != 2 {
		t.Fatalf("sequential clicks: expected max 2, got %d", cnt)
	}

	h2, itemSvc2, _, _, _, ctx2, _ := newHerbTestHarness(t, makeHerbQuest(6051, 3260))
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = h2.tryHandleClassHerbNPCClick(ctx2, 88, 1681)
		}()
	}
	wg.Wait()
	cnt2, _ := itemSvc2.CountCarriedItemsByTemplate(ctx2.Context, 88, 3260, 29, -1)
	if cnt2 != 2 {
		t.Fatalf("concurrent clicks: expected max 2, got %d", cnt2)
	}
}

func TestClassHerb_NoQuest(t *testing.T) {
	h, itemSvc, _, _, _, ctx, tr := newHerbTestHarness(t)
	handled, err := h.tryHandleClassHerbNPCClick(ctx, 88, 1681)
	if !handled || err != nil {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	cnt, _ := itemSvc.CountCarriedItemsByTemplate(ctx.Context, 88, 3260, 29, -1)
	if cnt != 0 {
		t.Fatalf("expected 0 items without quest, got %d", cnt)
	}
	if call, ok := tr.find("onSystemMidMsg"); !ok || call.args[0] != "Bạn chưa cần dược liệu này." {
		t.Fatalf("expected no-quest notice, got %+v", tr.calls)
	}
}

func TestClassHerb_BagFull(t *testing.T) {
	h, itemSvc, itemRepo, _, _, ctx, tr := newHerbTestHarness(t, makeHerbQuest(6051, 3260))
	slots := itemSvc.GetSlotConfig().BagSlots
	for i := 0; i < slots; i++ {
		_ = itemRepo.Create(ctx.Context, &domainitem.Item{
			CharacterID: 88, TemplateID: 9999, ItemType: domainitem.ItemTypeConsumable,
			SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: 1,
		})
	}
	handled, err := h.tryHandleClassHerbNPCClick(ctx, 88, 1681)
	if !handled || err != nil {
		t.Fatalf("handled=%v err=%v", handled, err)
	}
	cnt, _ := itemSvc.CountCarriedItemsByTemplate(ctx.Context, 88, 3260, 29, -1)
	if cnt != 0 {
		t.Fatalf("expected 0 herbs on full bag, got %d", cnt)
	}
	if _, ok := tr.find("onSystemMidMsg"); !ok {
		t.Fatalf("expected bag full notice, got %+v", tr.calls)
	}
}

func TestClassHerb_EndToEnd(t *testing.T) {
	h, itemSvc, _, _, notify, ctx, _ := newHerbTestHarness(t, makeHerbQuest(6051, 3260, 3261, 3262))
	for _, npcID := range []int{1681, 1682, 1683} {
		for k := 0; k < 2; k++ {
			_, _ = h.tryHandleClassHerbNPCClick(ctx, 88, npcID)
		}
	}
	if notify.calls == 0 {
		t.Fatalf("expected PushCollectQuestNpcStates to be called")
	}
	_, _, err := h.questService.CompleteQuestWithChoice(ctx.Context, 88, 6051, 0)
	if err != nil {
		t.Fatalf("CompleteQuestWithChoice(6051) failed: %v", err)
	}
	for _, itemID := range []int{3260, 3261, 3262} {
		cnt, _ := itemSvc.CountCarriedItemsByTemplate(ctx.Context, 88, itemID, 29, -1)
		if cnt != 0 {
			t.Fatalf("expected item %d to be consumed, left %d", itemID, cnt)
		}
	}
}
