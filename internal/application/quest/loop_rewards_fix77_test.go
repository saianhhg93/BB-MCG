// FIX_77 Part A tests (#1-#7): loop reward table, 10-round Trị An, Rèn Luyện Pet cap,
// Thần Tu spirituality, daily reset gating, 200-round fee, and full rollback including pet EXP and medals.
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix77LoopPetRepo struct {
	domainpet.Repository
	mu   sync.Mutex
	pets map[int64]*domainpet.Pet
}

func (r *fix77LoopPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainpet.Pet, 0, len(r.pets))
	for _, p := range r.pets {
		cp := *p
		out = append(out, &cp)
	}
	return out, nil
}

func (r *fix77LoopPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.pets[id]
	if p == nil {
		return nil, errors.New("pet not found")
	}
	cp := *p
	return &cp, nil
}

func (r *fix77LoopPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *p
	r.pets[cp.ID] = &cp
	return nil
}

func (r *fix77LoopPetRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.pets, id)
	return nil
}

type fix77MedalGranter struct {
	mu      sync.Mutex
	counts  map[int]int
	removed []int
}

func (m *fix77MedalGranter) AddMedalToBag(_ context.Context, _ int64, tid, count int) (int, int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.counts == nil {
		m.counts = map[int]int{}
	}
	m.counts[tid] += count
	return 100, m.counts[tid], nil
}

func (m *fix77MedalGranter) RemoveMedalFromBag(_ context.Context, _ int64, tid, count int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.removed = append(m.removed, tid)
	m.counts[tid] -= count
	if m.counts[tid] <= 0 {
		delete(m.counts, tid)
	}
	return nil
}

func newFIX77LoopEnv(t *testing.T, charLv int, loops []models.QuestLoopTemplate, quests []models.QuestTemplate) (*Service, *domainchar.Character, *fix77LoopPetRepo, *fakeLoopRepo, *feeTestQuestRepo, *fix77MedalGranter) {
	t.Helper()
	gd := newLoopTestManager(t, loops, quests)
	for _, it := range []models.ItemTemplateTemplate{
		{ID: 4837, Name: "Bảo Rương Thần Bí", Kind: 1, StackMax: 99},
		{ID: 2336, Name: "Kết Tinh Thần Tu", Kind: 5, StackMax: 99},
		{ID: 41, Name: "Bản Đồ Kho Báu", Kind: 5, StackMax: 99},
		{ID: 42, Name: "Bản Đồ Kho Báu Cao Cấp", Kind: 5, StackMax: 99},
		{ID: 6997, Name: "Hộp Nguyên Liệu Cấp 5", Kind: 5, StackMax: 99},
		{ID: 1662, Name: "Linh Hồn Thạch Đặc Cấp", Kind: 1, StackMax: 99},
		{ID: 408, Name: "Nội Đơn Huyền Thú", Kind: 5, StackMax: 99},
		{ID: 2582, Name: "Báo Chi Tấn Tiệp Cao Cấp", Kind: 5, StackMax: 99},
	} {
		b, _ := json.Marshal(it)
		_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{b})
	}
	m343, _ := json.Marshal(models.MedalTemplate{ID: 343, Name: "Ấn Chương Bất Khuất", Clevel: 100})
	_ = gd.GetCache().LoadTable(models.TableMedal, []json.RawMessage{m343})

	c := domainchar.NewCharacter(uuid.New(), "Loop77", 1, 0)
	c.ID, c.Level, c.BagSlots, c.Money = 1, charLv, 60, 500000
	loopRepo := newFakeLoopRepo()
	qRepo := &feeTestQuestRepo{}
	petRepo := &fix77LoopPetRepo{pets: map[int64]*domainpet.Pet{}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	itemRepo := &cbItemRepo{b3ItemRepo: &b3ItemRepo{items: map[int64]*domainitem.Item{}}}
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	medals := &fix77MedalGranter{}

	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})
	svc.SetLoopRepository(loopRepo)
	svc.SetPetService(petSvc)
	svc.SetItemService(itemSvc)
	svc.SetMedalGranter(medals)
	svc.SetRNGFunc(func(int) int { return 99 })
	return svc, c, petRepo, loopRepo, qRepo, medals
}

func TestFIX77A_RewardTableNumbers(t *testing.T) {
	for _, tc := range []struct {
		lv, r1Exp, r10Exp, r1Money, r10Money int64
	}{
		{30, 11657, 29143, 616, 1540},
		{70, 42743, 106857, 7474, 18686},
		{100, 74800, 187000, 27496, 68740},
		{160, 1080602, 2701505, 157650, 394125},
	} {
		r1 := CalcLoopRoundRewards(4, int(tc.lv), 1)
		r10 := CalcLoopRoundRewards(4, int(tc.lv), 10)
		if r1.CharExp != tc.r1Exp || r10.CharExp != tc.r10Exp || r1.Money != tc.r1Money || r10.Money != tc.r10Money {
			t.Fatalf("lv=%d got r1=(%d,%d) r10=(%d,%d) want (%d,%d)/(%d,%d)",
				tc.lv, r1.CharExp, r1.Money, r10.CharExp, r10.Money, tc.r1Exp, tc.r1Money, tc.r10Exp, tc.r10Money)
		}
	}
	for _, tc := range []struct {
		round int
		exp   int64
	}{
		{1, 87267},
		{9, 187000},
		{10, 78540},
		{19, 196350},
		{20, 82280},
		{200, 149600},
	} {
		got := CalcLoopRoundRewards(9, 100, tc.round).CharExp
		if got != tc.exp {
			t.Fatalf("loop9 lv=100 round=%d exp=%d want %d", tc.round, got, tc.exp)
		}
	}
}

func TestFIX77A_TriAnPetTrainSpiritualityAndRollback(t *testing.T) {
	ctx := context.Background()
	loops := []models.QuestLoopTemplate{
		{ID: 4, Name: "Trị An", Num: 10, Refresh: 600, MinLevel: 30, MaxLevel: 160},
		{ID: 5, Name: "Rèn Luyện Pet", Num: 20, Refresh: 600, MinLevel: 50, MaxLevel: 160},
		{ID: 7, Name: "Thần Tu", Num: 10, Refresh: 600, MinLevel: 50, MaxLevel: 160},
		{ID: 9, Name: "200 Vòng", Num: 200, Refresh: 259200, MinLevel: 70, MaxLevel: 160},
	}
	quests := []models.QuestTemplate{
		{ID: 4001, Name: "TA1", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 5001, Name: "PT1", Type: 7, SubType: "7-5", MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 7001, Name: "TT1", Type: 7, SubType: "7-7", MinLevel: 1, MaxLevel: 160, Gender: 2},
		{ID: 9001, Name: "200-1", Type: 7, SubType: "7-9", MinLevel: 1, MaxLevel: 160, Gender: 2},
	}
	svc, c, petRepo, _, qRepo, medals := newFIX77LoopEnv(t, 100, loops, quests)
	t0 := time.Date(2026, 12, 26, 23, 59, 0, 0, gametime.ICT)
	svc.SetNowFunc(func() time.Time { return t0 })

	pet := &domainpet.Pet{ID: 1, CharacterID: c.ID, Level: 104, Experience: 0, IsFollowing: true}
	_ = petRepo.Save(ctx, pet)
	_, qp, err := svc.TakeLoop(ctx, c.ID, 5)
	if err != nil {
		t.Fatal(err)
	}
	c.Experience = 0
	_, resPT, err := svc.CompleteQuest(ctx, c.ID, qp.QuestID)
	if err != nil || c.Experience != 0 {
		t.Fatalf("pet train must give 0 char EXP: err=%v charExp=%d", err, c.Experience)
	}
	if p, _ := petRepo.FindByID(ctx, 1); p.Experience == 0 && p.Level == 104 {
		t.Fatalf("pet +4 levels must gain EXP: %+v", p)
	}
	_ = resPT
	pet.Level, pet.Experience = 105, 0
	_ = petRepo.Save(ctx, pet)
	_, qp2, _ := svc.CompleteQuest(ctx, c.ID, 5001)
	_ = qp2
	if p, _ := petRepo.FindByID(ctx, 1); p.Experience != 0 {
		t.Fatalf("pet +5 levels must NOT gain EXP: %+v", p)
	}

	petRepo.pets = map[int64]*domainpet.Pet{}
	c.Experience = 0
	_, _, err = svc.TakeLoop(ctx, c.ID, 7)
	if err != nil {
		t.Fatal(err)
	}
	_, resTT, err := svc.CompleteQuest(ctx, c.ID, 7001)
	if err != nil || c.Experience != 0 || c.Spirituality != "6000" {
		t.Fatalf("Thần Tu round 1: err=%v charExp=%d spirit=%q res=%#v", err, c.Experience, c.Spirituality, resTT)
	}

	_, _, _ = svc.CancelLoop(ctx, c.ID, 5)
	if ok, reason := svc.CanTakeLoop(ctx, c.ID, 5); ok || reason != MsgDailyLoopAlreadyTaken {
		t.Fatalf("daily loop must block same-day retake even after cancel: ok=%v reason=%q", ok, reason)
	}
	t0 = time.Date(2026, 12, 27, 0, 0, 30, 0, gametime.ICT)
	if ok, reason := svc.CanTakeLoop(ctx, c.ID, 5); !ok {
		t.Fatalf("daily loop must reset at 00:00 next day, got reason=%q", reason)
	}
	_, _, _ = svc.TakeLoop(ctx, c.ID, 5)
	_, _, _ = svc.CancelLoop(ctx, c.ID, 5)
	t0 = time.Date(2026, 12, 28, 0, 1, 0, 0, gametime.ICT)
	if ok, _ := svc.CanTakeLoop(ctx, c.ID, 5); !ok {
		t.Fatal("taken yesterday, cancelled today must allow immediate retake today")
	}
	if ok, _ := svc.CanTakeLoop(ctx, c.ID, 7); ok {
		_, _, _ = svc.TakeLoop(ctx, c.ID, 7)
		_, _, _ = svc.CancelLoop(ctx, c.ID, 7)
		t0 = t0.Add(599 * time.Second)
		if ok2, _ := svc.CanTakeLoop(ctx, c.ID, 7); ok2 {
			t.Fatal("Thần Tu must stay on 600s cooldown")
		}
		t0 = t0.Add(2 * time.Second)
		if ok3, _ := svc.CanTakeLoop(ctx, c.ID, 7); !ok3 {
			t.Fatal("Thần Tu must unlock after 600s")
		}
	}

	t0 = time.Date(2026, 12, 28, 10, 0, 0, 0, gametime.ICT)
	c.Money = 99999
	if _, _, err := svc.TakeLoop(ctx, c.ID, 9); err == nil {
		t.Fatal("loop 9 must reject when short by 1 silver")
	}
	c.Money = 200000
	var wg sync.WaitGroup
	var okMu sync.Mutex
	taken9 := 0
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := svc.TakeLoop(ctx, c.ID, 9); err == nil {
				okMu.Lock()
				taken9++
				okMu.Unlock()
			}
		}()
	}
	wg.Wait()
	if taken9 != 1 || c.Money != 100000 {
		t.Fatalf("concurrent TakeLoop(9) must charge once: taken=%d money=%d", taken9, c.Money)
	}
	_, _, _ = svc.CancelLoop(ctx, c.ID, 9)
	t0 = t0.Add(259199 * time.Second)
	if ok, _ := svc.CanTakeLoop(ctx, c.ID, 9); ok {
		t.Fatal("loop 9 must stay on 72h cooldown")
	}
	t0 = t0.Add(2 * time.Second)
	if ok, _ := svc.CanTakeLoop(ctx, c.ID, 9); !ok {
		t.Fatal("loop 9 must unlock after 72h")
	}

	pet2 := &domainpet.Pet{ID: 2, CharacterID: c.ID, Level: 50, Experience: 123, IsFollowing: true}
	_ = petRepo.Save(ctx, pet2)
	c.Experience, c.Money, c.Spirituality = 500, 1000, "0"
	_, _, err = svc.TakeLoop(ctx, c.ID, 4)
	if err != nil {
		t.Fatal(err)
	}
	prevFt := 9
	states, _ := svc.loopRepo.GetAll(ctx, c.ID)
	for _, st := range states {
		if st.LoopID == 4 {
			st.Ft = prevFt
			_, _ = svc.loopRepo.Upsert(ctx, st)
		}
	}
	origDelete := qRepo.active
	_ = origDelete
	delFailRepo := &fix77DeleteFailQuestRepo{feeTestQuestRepo: qRepo, failDelete: true}
	svc.questRepo = delFailRepo
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 4001); err == nil {
		t.Fatal("expected delete failure to trigger rollback")
	}
	gotChar, _ := svc.charRepo.FindByID(ctx, c.ID)
	if gotChar.Experience != 500 || gotChar.Money != 1000 {
		t.Fatalf("char stats not rolled back: exp=%d money=%d", gotChar.Experience, gotChar.Money)
	}
	if p2, _ := petRepo.FindByID(ctx, 2); p2.Experience != 123 {
		t.Fatalf("pet EXP not rolled back: %d want 123", p2.Experience)
	}
	if len(medals.counts) != 0 {
		t.Fatalf("medal not rolled back: %+v", medals.counts)
	}
	_ = gamedata.NewManager
}

type fix77DeleteFailQuestRepo struct {
	*feeTestQuestRepo
	failDelete bool
}

func (r *fix77DeleteFailQuestRepo) Delete(ctx context.Context, id int64) error {
	if r.failDelete {
		return errors.New("delete failed")
	}
	return nil
}
