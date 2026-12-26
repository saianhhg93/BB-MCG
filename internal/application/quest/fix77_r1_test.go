// FIX_77_R1 tests: N1 default RNG randomness/independence, N2 CallBoard issued-flag preventing free infinite refreshes,
// N5 TakeLoopWithFee rollback restoring previous loop state, and N6 CallBoard pet EXP rollback & slot revert.
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX77R1_N1_DefaultRollRandomness(t *testing.T) {
	svc := NewService(&feeTestQuestRepo{}, zap.NewNop())
	hits := 0
	const trials = 10000
	for i := 0; i < trials; i++ {
		if svc.roll(100) < 10 {
			hits++
		}
	}
	if hits < 700 || hits > 1300 {
		t.Fatalf("default roll(100)<10 hit %d/%d times, want in [700,1300]", hits, trials)
	}

	seenMats := make(map[int]bool, 10)
	seenPairs := make(map[[2]int]bool, 100)
	for i := 0; i < 2000; i++ {
		grants := rollCallBoardExtraGrants(4, svc.roll)
		var mats []int
		for _, g := range grants {
			if g.TemplateID == CallBoardTokenItemID {
				continue
			}
			seenMats[g.TemplateID] = true
			mats = append(mats, g.TemplateID)
		}
		if len(mats) == 2 {
			seenPairs[[2]int{mats[0], mats[1]}] = true
		}
	}
	for _, mid := range []int{7, 18, 21, 22, 23, 24, 25, 26, 27, 28} {
		if !seenMats[mid] {
			t.Fatalf("material %d never rolled in 2000 trials (seen=%d)", mid, len(seenMats))
		}
	}
	if len(seenPairs) < 50 {
		t.Fatalf("expected >= 50 distinct ordered material pairs in 2000 trials, got %d", len(seenPairs))
	}
}

func TestFIX77R1_N2_CallBoardNoFreeInfiniteRefresh(t *testing.T) {
	ctx := context.Background()
	quests := make([]models.QuestTemplate, 0, 15)
	for i := 1; i <= 15; i++ {
		quests = append(quests, models.QuestTemplate{
			ID:         int64(9300 + i),
			Name:       "CB",
			Type:       9,
			MinLevel:   1,
			MaxLevel:   160,
			Gender:     2,
			AwardExpRe: 100,
		})
	}
	gd := newCBTestGD(t, quests)
	feat := memrepo.NewFeatures()
	c := domainchar.NewCharacter(uuid.New(), "CBNoFree", 1, 0)
	c.ID, c.Level, c.BagSlots = 1, 50, 60
	qRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	iRepo := &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{
		1: {ID: 1, CharacterID: 1, TemplateID: 731, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 3},
	}}}
	itemSvc := appitem.NewService(iRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(&atCharRepo{c: c})

	tNow := time.Date(2026, 12, 27, 10, 0, 0, 0, gametime.ICT)
	newSvc := func() *Service {
		s := NewService(qRepo, zap.NewNop())
		s.SetGameDataManager(gd)
		s.SetCharacterRepository(&atCharRepo{c: c})
		s.SetItemService(itemSvc)
		s.SetFeatureStateRepository(feat)
		s.SetNowFunc(func() time.Time { return tNow })
		return s
	}

	svc := newSvc()
	list, err := svc.LoadCallBoard(ctx, c.ID)
	if err != nil || len(list) != 10 {
		t.Fatalf("initial LoadCallBoard got len=%d err=%v, want 10", len(list), err)
	}
	for _, q := range list {
		if _, err := svc.AcceptQuest(ctx, c.ID, int(q.ID), nil); err != nil {
			t.Fatalf("accept %d failed: %v", q.ID, err)
		}
		if err := svc.AbandonQuest(ctx, c.ID, int(q.ID)); err != nil {
			t.Fatalf("abandon %d failed: %v", q.ID, err)
		}
	}

	after, err := svc.LoadCallBoard(ctx, c.ID)
	if err != nil || len(after) != 0 {
		t.Fatalf("reopening emptied CallBoard must return 0 quests, got len=%d err=%v", len(after), err)
	}

	svc2 := newSvc()
	afterRestart, err := svc2.LoadCallBoard(ctx, c.ID)
	if err != nil || len(afterRestart) != 0 {
		t.Fatalf("reopening emptied CallBoard after restart must return 0 quests, got len=%d err=%v", len(afterRestart), err)
	}

	_, resp, err := svc2.RefreshCallBoard(ctx, c.ID, 0)
	if err != nil || resp["f"] != true {
		t.Fatalf("flag refresh must succeed: err=%v resp=%#v", err, resp)
	}
	data, _ := resp["data"].([]map[string]interface{})
	if len(data) != 10 {
		t.Fatalf("flag refresh expected 10 quests, got %d", len(data))
	}

	tNow = tNow.Add(24 * time.Hour)
	nextDay, err := svc2.LoadCallBoard(ctx, c.ID)
	if err != nil || len(nextDay) != 10 {
		t.Fatalf("next day LoadCallBoard must issue 10 free quests, got len=%d err=%v", len(nextDay), err)
	}
	_ = json.Marshal
	_ = errors.New
}

type r1FailCreateItemRepo struct {
	*cbItemRepo
	failTemplateID int
}

func (r *r1FailCreateItemRepo) Create(ctx context.Context, it *domainitem.Item) error {
	if r.failTemplateID > 0 && it != nil && it.TemplateID == r.failTemplateID {
		return errors.New("injected item create failure")
	}
	return r.cbItemRepo.Create(ctx, it)
}

func TestFIX77R1_N5_TakeLoopGrantChildFailRestoresPreviousState(t *testing.T) {
	ctx := context.Background()
	loops := []models.QuestLoopTemplate{
		{ID: 4, Name: "Trị An", Num: 10, Refresh: 600, MinLevel: 30, MaxLevel: 160},
		{ID: 9, Name: "200 Vòng", Num: 200, Refresh: 259200, MinLevel: 70, MaxLevel: 160},
	}
	quests := []models.QuestTemplate{
		{ID: 4001, Name: "TA1", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 9001, Name: "200-1", Type: 7, SubType: "7-9", MinLevel: 1, MaxLevel: 160, Gender: 2},
	}
	svc, c, _, loopRepo, qRepo, _ := newFIX77LoopEnv(t, 100, loops, quests)
	t0 := time.Date(2026, 12, 27, 12, 0, 0, 0, gametime.ICT)
	svc.SetNowFunc(func() time.Time { return t0 })

	c.Money = 200000
	qRepo.saveErr = errors.New("grant child failed")
	if _, _, err := svc.TakeLoop(ctx, c.ID, 9); err == nil {
		t.Fatal("expected TakeLoop(9) failure when grantLoopChild fails")
	}
	if c.Money != 200000 {
		t.Fatalf("silver not refunded: got %d want 200000", c.Money)
	}
	if ok, reason := svc.CanTakeLoop(ctx, c.ID, 9); !ok {
		t.Fatalf("TakeLoop(9) failure must not lock 72h: reason=%q", reason)
	}

	expiredMs := t0.Add(-73 * time.Hour).UnixMilli()
	_, _ = loopRepo.Upsert(ctx, &domainquest.LoopState{CharacterID: c.ID, LoopID: 9, TakeDateMs: expiredMs, Active: false})
	if _, _, err := svc.TakeLoop(ctx, c.ID, 9); err == nil {
		t.Fatal("expected TakeLoop(9) failure with expired prior state")
	}
	if ok, reason := svc.CanTakeLoop(ctx, c.ID, 9); !ok || c.Money != 200000 {
		t.Fatalf("expected expired prior state restored & silver refunded: ok=%v reason=%q money=%d", ok, reason, c.Money)
	}

	if _, _, err := svc.TakeLoop(ctx, c.ID, 4); err == nil {
		t.Fatal("expected TakeLoop(4) failure when grantLoopChild fails")
	}
	if ok, reason := svc.CanTakeLoop(ctx, c.ID, 4); !ok {
		t.Fatalf("daily loop failure must not lock until tomorrow: reason=%q", reason)
	}
}

func TestFIX77R1_N6_CallBoardPetRollbackAndRevertTakenSlot(t *testing.T) {
	ctx := context.Background()
	quests := []models.QuestTemplate{
		{ID: 9401, Name: "CB1", Type: 9, MinLevel: 1, MaxLevel: 160, Gender: 2, AwardExpRe: 5000},
	}
	gd := newCBTestGD(t, quests)
	feat := memrepo.NewFeatures()
	c := domainchar.NewCharacter(uuid.New(), "CBFix6", 1, 0)
	c.ID, c.Level, c.BagSlots, c.Experience = 1, 50, 60, 100
	qRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	iRepo := &r1FailCreateItemRepo{
		cbItemRepo: &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{}}},
	}
	itemSvc := appitem.NewService(iRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(&atCharRepo{c: c})
	petRepo := &fix77LoopPetRepo{pets: map[int64]*domainpet.Pet{
		1: {ID: 1, CharacterID: c.ID, Level: 50, Experience: 77, IsFollowing: true},
	}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetItemService(itemSvc)
	svc.SetPetService(petSvc)
	svc.SetFeatureStateRepository(feat)
	svc.SetRNGFunc(func(int) int { return 0 })

	list, err := svc.LoadCallBoard(ctx, c.ID)
	if err != nil || len(list) != 1 {
		t.Fatalf("LoadCallBoard got %d err=%v", len(list), err)
	}

	qRepo.saveErr = errors.New("save failed")
	if _, err := svc.AcceptQuest(ctx, c.ID, 9401, nil); err == nil {
		t.Fatal("expected AcceptQuest save error")
	}
	if id, err := svc.GetCallBoardQuestID(c.ID, 1); err != nil || id != 9401 {
		t.Fatalf("failed AcceptQuest must revert Taken flag: id=%d err=%v (want 9401, nil)", id, err)
	}

	qRepo.saveErr = nil
	if _, err := svc.AcceptQuest(ctx, c.ID, 9401, nil); err != nil {
		t.Fatal(err)
	}
	iRepo.failTemplateID = CallBoardTokenItemID
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 9401); err == nil {
		t.Fatal("expected CompleteQuest failure on CallBoard token grant")
	}
	if p, _ := petRepo.FindByID(ctx, 1); p.Experience != 77 || p.Level != 50 {
		t.Fatalf("pet EXP not rolled back on CallBoard failure: got lv=%d exp=%d want 50/77", p.Level, p.Experience)
	}
	if gotC, _ := svc.charRepo.FindByID(ctx, c.ID); gotC.Experience != 100 {
		t.Fatalf("char EXP not rolled back: got %d want 100", gotC.Experience)
	}
	_ = pkgerrors.ErrNotFound
}
