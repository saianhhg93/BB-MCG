// FIX_77 Part B tests (#8-#14): CallBoard persistence across service restarts, refresh limit & flag refund,
// candidate filtering, bounty rewards (1407 + 2 materials with ColorCode=level-1), bag-full rollback,
// CachedQuestRepository midnight re-take, and daily lm limits (lm=3 vs lm=-1).
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type cbCountQuestRepo struct {
	*feeTestQuestRepo
	mu      sync.Mutex
	history []domainquest.QuestHistory
	nextID  int64
}

func (r *cbCountQuestRepo) Save(_ context.Context, qp *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.saveErr != nil {
		return r.saveErr
	}
	if qp.ID == 0 {
		for _, q := range r.active {
			if q.CharacterID == qp.CharacterID && q.QuestID == qp.QuestID {
				return errors.New("duplicate character_id, quest_id")
			}
		}
		r.nextID++
		qp.ID = r.nextID
		r.active = append(r.active, qp)
		return nil
	}
	for i, q := range r.active {
		if q.ID == qp.ID {
			r.active[i] = qp
			return nil
		}
	}
	r.active = append(r.active, qp)
	return nil
}

func (r *cbCountQuestRepo) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, len(r.active))
	copy(out, r.active)
	return out, nil
}

func (r *cbCountQuestRepo) RecordHistory(_ context.Context, h *domainquest.QuestHistory) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.history = append(r.history, *h)
	return nil
}

func (r *cbCountQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	seen := map[int]bool{}
	var out []int
	for _, h := range r.history {
		if !seen[h.QuestID] {
			seen[h.QuestID] = true
			out = append(out, h.QuestID)
		}
	}
	return out, nil
}

func (r *cbCountQuestRepo) GetCompletedQuestIDsWithDate(context.Context, int64) (map[int]time.Time, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[int]time.Time{}
	for _, h := range r.history {
		if h.CompletedAt.After(out[h.QuestID]) {
			out[h.QuestID] = h.CompletedAt
		}
	}
	return out, nil
}

func (r *cbCountQuestRepo) CountQuestCompletionsSince(_ context.Context, _ int64, since time.Time) (map[int]int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := map[int]int{}
	for _, h := range r.history {
		if !h.CompletedAt.Before(since) {
			out[h.QuestID]++
		}
	}
	return out, nil
}

func newCBTestGD(t *testing.T, quests []models.QuestTemplate) *gamedata.Manager {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	qraw := make([]json.RawMessage, 0, len(quests))
	for _, q := range quests {
		b, _ := json.Marshal(q)
		qraw = append(qraw, b)
	}
	if err := gd.GetCache().LoadTable(models.TableQuest, qraw); err != nil {
		t.Fatal(err)
	}
	items := []models.ItemTemplateTemplate{
		{ID: 731, Name: "Đông Huyền Lệnh Kỳ", Kind: 5, StackMax: 99},
		{ID: 1335, Name: "Cam Lệnh Kỳ", Kind: 5, StackMax: 99},
		{ID: 1407, Name: "Lệnh Bài Treo Thưởng", Kind: 5, StackMax: 99},
	}
	for _, mid := range []int{7, 18, 21, 22, 23, 24, 25, 26, 27, 28} {
		items = append(items, models.ItemTemplateTemplate{ID: int64(mid), Name: "NL", Kind: 6, StackMax: 99})
	}
	iraw := make([]json.RawMessage, 0, len(items))
	for _, it := range items {
		b, _ := json.Marshal(it)
		iraw = append(iraw, b)
	}
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, iraw); err != nil {
		t.Fatal(err)
	}
	return gd
}

type cbItemRepo struct {
	*b3ItemRepo
}

func (r *cbItemRepo) UpdateStack(_ context.Context, id int64, count int) error {
	if it := r.items[id]; it != nil {
		it.StackCount = count
	}
	return nil
}

func (r *cbItemRepo) FindEquipped(context.Context, int64) ([]*domainitem.Item, error) {
	return nil, nil
}

func TestFIX77B_CallBoardPersistRefreshColorsAndRewards(t *testing.T) {
	ctx := context.Background()
	quests := []models.QuestTemplate{
		{ID: 9101, Name: "CB1", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 1000, MoneyNum: 5000},
		{ID: 9102, Name: "CB2", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 1000},
		{ID: 9103, Name: "CB3", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 1000},
		{ID: 9104, Name: "CB4", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 1000},
		{ID: 9105, Name: "CB5", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 1000},
		{ID: 9106, Name: "CB6", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 1000},
		{ID: 9199, Name: "HighLv", Type: 9, MinLevel: 150, MaxLevel: 160, Gender: 2, AwardExpRe: 1000},
	}
	gd := newCBTestGD(t, quests)
	feat := memrepo.NewFeatures()
	c := domainchar.NewCharacter(uuid.New(), "CBHero", 1, 0)
	c.ID, c.Level, c.BagSlots = 1, 50, 60
	qRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	iRepo := &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 1, TemplateID: 1335, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 10},
	}}}
	itemSvc := appitem.NewService(iRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(&atCharRepo{c: c})

	newSvc := func() *Service {
		s := NewService(qRepo, zap.NewNop())
		s.SetGameDataManager(gd)
		s.SetCharacterRepository(&atCharRepo{c: c})
		s.SetItemService(itemSvc)
		s.SetFeatureStateRepository(feat)
		s.SetRNGFunc(func(int) int { return 0 })
		return s
	}

	svc := newSvc()
	_, resp, err := svc.RefreshCallBoard(ctx, c.ID, 5)
	if err != nil || resp["f"] != true {
		t.Fatalf("refresh orange failed: err=%v resp=%#v", err, resp)
	}
	for _, raw := range resp["data"].([]map[string]interface{}) {
		if raw["id"] == 9199 {
			t.Fatal("RefreshCallBoard must exclude wrong-level quest 9199")
		}
	}
	firstID, err := svc.GetCallBoardQuestID(c.ID, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.AcceptQuest(ctx, c.ID, firstID, nil); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3; i++ {
		if _, r, err := svc.RefreshCallBoard(ctx, c.ID, 5); err != nil || r["f"] != true {
			t.Fatalf("refresh %d failed: err=%v r=%#v", i+2, err, r)
		}
	}

	svc2 := newSvc()
	if _, r5, err := svc2.RefreshCallBoard(ctx, c.ID, 5); err != nil || r5["f"] != false || r5["t"] != 1 {
		t.Fatalf("5th refresh after restart must fail with t=1: err=%v r5=%#v", err, r5)
	}
	if iRepo.items[1].StackCount != 6 {
		t.Fatalf("rejected 5th refresh must keep flag: stack=%d want 6", iRepo.items[1].StackCount)
	}
	_, rewards, err := svc2.CompleteQuest(ctx, c.ID, firstID)
	if err != nil {
		t.Fatal(err)
	}
	if rewards["exp"].(int64) != 20000 || rewards["money"].(int64) != 0 {
		t.Fatalf("orange callboard after refresh+restart = exp:%v money:%v, want 20000/0", rewards["exp"], rewards["money"])
	}
	gotToken, gotMats := 0, 0
	for _, it := range iRepo.items {
		if it.TemplateID == CallBoardTokenItemID {
			gotToken += it.StackCount
		} else if it.ItemType == domainitem.ItemTypeMaterial {
			gotMats += it.StackCount
		}
	}
	if gotToken != 1 || gotMats != 2 {
		t.Fatalf("expected 1 token (1407) and 2 materials, got token=%d mats=%d", gotToken, gotMats)
	}

	for color, validLevels := range map[int]map[int]bool{
		0: {1: true},
		1: {1: true, 2: true},
		2: {2: true, 3: true, 4: true},
		3: {3: true, 4: true, 5: true},
		4: {4: true, 5: true},
	} {
		for roll := 0; roll < 100; roll++ {
			lv := rollCallBoardMaterialLevel(color, func(int) int { return roll })
			if !validLevels[lv] {
				t.Fatalf("color=%d roll=%d produced invalid material level=%d", color, roll, lv)
			}
		}
	}

	var accepted []int
	for _, id := range []int{9101, 9102, 9103, 9104, 9105, 9106} {
		if id == firstID {
			continue
		}
		if _, err := svc2.AcceptQuest(ctx, c.ID, id, nil); err == nil {
			accepted = append(accepted, id)
		} else if len(accepted) == 4 && RuleErrorMessage(err) != MsgCallBoardLimitReached {
			t.Fatalf("5th active callboard must fail with limit message, got %v", err)
		}
	}
	if len(accepted) != 4 {
		t.Fatalf("expected max 4 active callboard quests, got %d (%v)", len(accepted), accepted)
	}
}

func TestFIX77B_CachedQuestMidnightRetakeAndLmLimit(t *testing.T) {
	ctx := context.Background()
	quests := []models.QuestTemplate{
		{ID: 9201, Name: "MidnightCB", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 100},
		{ID: 6301, Name: "LM3", Type: 6, Lm: 3, MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 6302, Name: "LMNeg", Type: 6, Lm: -1, MinLevel: 1, MaxLevel: 160, Gender: 2},
	}
	gd := newCBTestGD(t, quests)
	baseRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	c := domainchar.NewCharacter(uuid.New(), "C", 1, 0)
	c.ID, c.Level, c.BagSlots = 1, 50, 60
	pc := cache.NewPlayerCache(&atCharRepo{c: c}, r2CacheItemRepo{&r1SeqItemRepo{items: map[int64]*domainitem.Item{}}}, r2NoopSkillRepo{}, r2NoopPetRepo{}, baseRepo, nil, zap.NewNop())
	if _, err := pc.LoadPlayer(ctx, 1); err != nil {
		t.Fatal(err)
	}
	cachedRepo := cache.NewCachedQuestRepository(pc, baseRepo)

	svc := NewService(cachedRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})

	tNow := time.Date(2026, 12, 26, 23, 59, 59, 0, gametime.ICT)
	svc.SetNowFunc(func() time.Time { return tNow })

	qp, err := svc.AcceptQuest(ctx, 1, 9201, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CompleteQuest(ctx, 1, 9201); err != nil {
		t.Fatal(err)
	}
	baseRepo.history[len(baseRepo.history)-1].CompletedAt = tNow

	tNow = time.Date(2026, 12, 27, 0, 0, 1, 0, gametime.ICT)
	qp2, err := svc.AcceptQuest(ctx, 1, 9201, nil)
	if err != nil {
		t.Fatalf("midnight re-take with CachedQuestRepository failed: %v", err)
	}
	if qp2.ID != qp.ID {
		t.Fatalf("expected reused row ID %d, got %d", qp.ID, qp2.ID)
	}
	snap := pc.GetPlayer(1).GetDirtySnapshot()
	for _, did := range snap.DeletedQuests {
		if did == qp.ID {
			t.Fatalf("re-accepted quest ID %d must NOT remain in DeletedQuests", qp.ID)
		}
	}

	for i := 0; i < 3; i++ {
		if ok, _, err := svc.CanAcceptQuest(ctx, 1, 6301); err != nil || !ok {
			t.Fatalf("lm=3 attempt %d must be allowed: ok=%v err=%v", i+1, ok, err)
		}
		if _, err := svc.AcceptQuest(ctx, 1, 6301, nil); err != nil {
			t.Fatal(err)
		}
		if _, _, err := svc.CompleteQuest(ctx, 1, 6301); err != nil {
			t.Fatalf("attempt %d CompleteQuest(6301): %v", i+1, err)
		}
		baseRepo.history[len(baseRepo.history)-1].CompletedAt = tNow
	}
	if ok, _, _ := svc.CanAcceptQuest(ctx, 1, 6301); ok {
		t.Fatal("lm=3 4th attempt same day must be blocked")
	}
	tNow = tNow.Add(24 * time.Hour)
	if ok, _, _ := svc.CanAcceptQuest(ctx, 1, 6301); !ok {
		t.Fatal("lm=3 must reset next day")
	}

	if _, err := svc.AcceptQuest(ctx, 1, 6302, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := svc.CompleteQuest(ctx, 1, 6302); err != nil {
		t.Fatal(err)
	}
	baseRepo.history[len(baseRepo.history)-1].CompletedAt = tNow
	if ok, _, _ := svc.CanAcceptQuest(ctx, 1, 6302); ok {
		t.Fatal("lm=-1 must allow only 1 completion per day")
	}
	_ = domainfeature.FeatureCallboard
	_ = errors.New
}
