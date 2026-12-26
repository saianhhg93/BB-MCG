// FIX_65 Part A tests: soft catch difficulty formula (1-12), table cells, bounds, excess points, and SelfCatch display.
package combat

import (
	"context"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpassive "mcgame-server/internal/domain/classpassive"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type catchTestPetRepo struct {
	emptyPetRepoForE
	pets      []*domainpet.Pet
	nextID    int64
	saveErr   error
	saveCount int
}

func (r *catchTestPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	r.saveCount++
	if p.ID == 0 {
		r.nextID++
		p.ID = r.nextID
	}
	cp := *p
	for i, existing := range r.pets {
		if existing.ID == cp.ID {
			r.pets[i] = &cp
			return nil
		}
	}
	r.pets = append(r.pets, &cp)
	return nil
}

func (r *catchTestPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p)
		}
	}
	return out, nil
}

func (r *catchTestPetRepo) Count(_ context.Context, charID int64) (int, error) {
	n := 0
	for _, p := range r.pets {
		if p.CharacterID == charID {
			n++
		}
	}
	return n, nil
}

type stubPetCatchRateProvider struct {
	cfg PetCatchRateConfig
}

func (p stubPetCatchRateProvider) ExpMultiplier() float64            { return 1.0 }
func (p stubPetCatchRateProvider) DropMultiplier() float64           { return 1.0 }
func (p stubPetCatchRateProvider) GoldMultiplier() float64           { return 1.0 }
func (p stubPetCatchRateProvider) QuestDropMultiplier() int          { return 1 }
func (p stubPetCatchRateProvider) PetExpShareRatio() float64         { return 0.5 }
func (p stubPetCatchRateProvider) PetCatchRates() PetCatchRateConfig { return p.cfg }

func TestFIX64_9_1_Difficulty10TableAll36Cells(t *testing.T) {
	cfg := DefaultPetCatchRateConfig()
	cases := []struct {
		name   string
		charLv int
		creLv  int
		points int
		curHP  int
		want   int
	}{
		{"higher_pts0_full", 101, 100, 0, 1000, 30},
		{"higher_pts0_half", 101, 100, 0, 500, 63},
		{"higher_pts0_low", 101, 100, 0, 100, 89},
		{"higher_pts2_full", 101, 100, 2, 1000, 34},
		{"higher_pts2_half", 101, 100, 2, 500, 67},
		{"higher_pts2_low", 101, 100, 2, 100, 93},
		{"higher_pts3_full", 101, 100, 3, 1000, 36},
		{"higher_pts3_half", 101, 100, 3, 500, 69},
		{"higher_pts3_low", 101, 100, 3, 100, 95},
		{"higher_pts10_full", 101, 100, 10, 1000, 50},
		{"higher_pts10_half", 101, 100, 10, 500, 83},
		{"higher_pts10_low", 101, 100, 10, 100, 95},
		{"equal_pts0_full", 100, 100, 0, 1000, 16},
		{"equal_pts0_half", 100, 100, 0, 500, 49},
		{"equal_pts0_low", 100, 100, 0, 100, 75},
		{"equal_pts2_full", 100, 100, 2, 1000, 20},
		{"equal_pts2_half", 100, 100, 2, 500, 53},
		{"equal_pts2_low", 100, 100, 2, 100, 79},
		{"equal_pts3_full", 100, 100, 3, 1000, 22},
		{"equal_pts3_half", 100, 100, 3, 500, 55},
		{"equal_pts3_low", 100, 100, 3, 100, 81},
		{"equal_pts10_full", 100, 100, 10, 1000, 36},
		{"equal_pts10_half", 100, 100, 10, 500, 69},
		{"equal_pts10_low", 100, 100, 10, 100, 95},
		{"lower_pts0_full", 95, 100, 0, 1000, 5},
		{"lower_pts0_half", 95, 100, 0, 500, 18},
		{"lower_pts0_low", 95, 100, 0, 100, 44},
		{"lower_pts2_full", 95, 100, 2, 1000, 5},
		{"lower_pts2_half", 95, 100, 2, 500, 22},
		{"lower_pts2_low", 95, 100, 2, 100, 48},
		{"lower_pts3_full", 95, 100, 3, 1000, 5},
		{"lower_pts3_half", 95, 100, 3, 500, 24},
		{"lower_pts3_low", 95, 100, 3, 100, 50},
		{"lower_pts10_full", 95, 100, 10, 1000, 5},
		{"lower_pts10_half", 95, 100, 10, 500, 38},
		{"lower_pts10_low", 95, 100, 10, 100, 64},
	}
	for _, tc := range cases {
		got := calculateCatchRateDetailed(tc.charLv, tc.creLv, tc.curHP, 1000, cfg, 10, tc.points, 0, 0)
		if got != tc.want {
			t.Fatalf("%s: got %d, want %d", tc.name, got, tc.want)
		}
	}
}

func TestFIX65A_DifficultyBoundsExcessAndRateBonus(t *testing.T) {
	cfg := DefaultPetCatchRateConfig()
	if got := calculateCatchRateDetailed(100, 100, 100, 1000, cfg, 1, 0, 0, 0); got != 93 {
		t.Fatalf("diff 1 pts 0 equal lv at 10%% HP = %d, want 93", got)
	}
	if got := calculateCatchRateDetailed(100, 100, 100, 1000, cfg, 1, 1, 0, 0); got != 95 {
		t.Fatalf("diff 1 pts 1 equal lv at 10%% HP = %d, want 95", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, cfg, 12, 0, 0, 0); got != 85 {
		t.Fatalf("diff 12 pts 0 higher lv at 10%% HP = %d, want 85", got)
	}
	if got := calculateCatchRateDetailed(100, 100, 100, 1000, cfg, 12, 10, 0, 0); got != 91 {
		t.Fatalf("diff 12 pts 10 equal lv at 10%% HP = %d, want 91", got)
	}
	if got := calculateCatchRateDetailed(100, 100, 100, 1000, cfg, 12, 12, 0, 0); got != 95 {
		t.Fatalf("diff 12 pts 12 equal lv at 10%% HP = %d, want 95", got)
	}
	if got := calculateCatchRateDetailed(100, 100, 500, 1000, cfg, 12, 20, 0, 0); got != 69 {
		t.Fatalf("diff 12 pts 20 equal lv at 50%% HP = %d, want 69 (no excess bonus)", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 500, 1000, cfg, 10, 15, 0, 0); got != 83 {
		t.Fatalf("diff 10 pts 15 higher lv at 50%% HP = %d, want 83 (no excess bonus)", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 1000, 1000, cfg, 10, 0, 50, 0); got != 80 {
		t.Fatalf("itemRateBonus +50 higher lv diff 10 pts 0 full HP = %d, want 80", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 1000, 1000, cfg, 10, 0, 0, 12); got != 42 {
		t.Fatalf("guildRateBonus +12 higher lv diff 10 pts 0 full HP = %d, want 42", got)
	}
	if got := calculateCatchRateDetailed(150, 100, 100, 1000, cfg, 10, 10, 100, 0); got != 95 {
		t.Fatalf("cap check = %d, want 95", got)
	}
	if got := calculateCatchRateDetailed(100, 105, 1000, 1000, cfg, 12, 0, 0, 0); got != 5 {
		t.Fatalf("floor check = %d, want 5", got)
	}
}

func TestFIX64_9_1_LevelBoundariesAndBlockOver5(t *testing.T) {
	cfg := DefaultPetCatchRateConfig()
	if got := calculateCatchRateDetailed(101, 100, 1000, 1000, cfg, 10, 10, 0, 0); got != 50 {
		t.Fatalf("charLv=creLv+1 = %d, want 50", got)
	}
	if got := calculateCatchRateDetailed(100, 100, 1000, 1000, cfg, 10, 10, 0, 0); got != 36 {
		t.Fatalf("charLv=creLv = %d, want 36", got)
	}
	if got := calculateCatchRateDetailed(99, 100, 500, 1000, cfg, 10, 10, 0, 0); got != 38 {
		t.Fatalf("charLv=creLv-1 at 50%% HP = %d, want 38", got)
	}

	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":100,"catchable":10}`,
		},
	})
	rngCalled := false
	makeHandler := func(charLv int) *combatCatchHandler {
		ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 2, Level: charLv, PetMaxNum: 36}
		chars := memrepo.NewCharacters(ch)
		petsRepo := &catchTestPetRepo{}
		petSvc := apppet.NewService(petsRepo, zap.NewNop())
		petSvc.SetGameDataManager(gd)
		petSvc.SetCharacterRepository(chars)
		svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, nil, zap.NewNop())
		svc.SetGameDataManager(gd)
		svc.SetPetService(petSvc)
		svc.SetClassPassiveProvider(stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
			1: {PetCatchPoints: 10},
		}})
		return &combatCatchHandler{
			service: svc,
			rng: func(int) int {
				rngCalled = true
				return 99
			},
		}
	}

	res5 := makeHandler(95).AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 608,
		CreatureLevel:    100,
		CurrentHP:        500,
		MaxHP:            1000,
	})
	if res5.Success || res5.Rate != 38 || res5.Notice != "" || !rngCalled {
		t.Fatalf("charLv=creLv-5 got %+v rngCalled=%v, want Rate=38 empty notice", res5, rngCalled)
	}

	rngCalled = false
	res6 := makeHandler(94).AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 608,
		CreatureLevel:    100,
		CurrentHP:        500,
		MaxHP:            1000,
	})
	if res6.Success || res6.Rate != -1 || res6.Notice != "Pet cao hơn bạn 5 cấp, không thể bắt!" || rngCalled {
		t.Fatalf("charLv=creLv-6 got %+v rngCalled=%v, want blocked rate=-1", res6, rngCalled)
	}
}

func TestFIX64_9_1_RateTuningOverrideApplied(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":100,"catchable":10}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 2, Level: 105, PetMaxNum: 36}
	chars := memrepo.NewCharacters(ch)
	petsRepo := &catchTestPetRepo{}
	petSvc := apppet.NewService(petsRepo, zap.NewNop())
	petSvc.SetGameDataManager(gd)
	petSvc.SetCharacterRepository(chars)
	svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, nil, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetPetService(petSvc)
	svc.SetRateProvider(stubPetCatchRateProvider{cfg: PetCatchRateConfig{
		BaseHigher:     60,
		BaseEqual:      40,
		BaseLower:      10,
		MissingHPBonus: 20,
		DeficitPenalty: 3,
	}})

	handler := &combatCatchHandler{service: svc, rng: func(int) int { return 99 }}
	res := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 608,
		CreatureLevel:    100,
		CurrentHP:        500,
		MaxHP:            1000,
	})
	if res.Rate != 40 {
		t.Fatalf("override rate = %d, want 40 (60 + 10 - 10*3)", res.Rate)
	}
}

func TestFIX65A_AttemptCatchAllows1To12AndReturnsTotalPoints(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":100,"catchable":10}`,
			`{"id":342,"name":"Cây Mê Ảo","use_lv":50,"catchable":0}`,
			`{"id":612,"name":"Khó 12","use_lv":100,"catchable":12}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", ClassID: 2, Level: 150}
	chars := memrepo.NewCharacters(ch)
	petsRepo := &catchTestPetRepo{}
	petSvc := apppet.NewService(petsRepo, zap.NewNop())
	petSvc.SetGameDataManager(gd)
	svc := NewService(newTestBattleRepo(), nil, nil, chars, nil, nil, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetPetService(petSvc)
	svc.SetClassPassiveProvider(stubClassPassiveProvider{byChar: map[int64]domainpassive.CombatEffects{
		1: {PetCatchPoints: 3},
	}})

	handler := &combatCatchHandler{service: svc, rng: func(int) int { return 99 }}

	blocked := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 342,
		CreatureLevel:    50,
		CurrentHP:        100,
		MaxHP:            1000,
		ItemCatchPoints:  2,
	})
	if blocked.Success || blocked.SelfCatch != 5 {
		t.Fatalf("catchable=0 result = %+v, want Success=false SelfCatch=5", blocked)
	}

	res10 := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 608,
		CreatureLevel:    100,
		CurrentHP:        500,
		MaxHP:            1000,
		ItemCatchPoints:  2,
	})
	if res10.Success || res10.SelfCatch != 5 || res10.Rate != 73 {
		t.Fatalf("catchable=10 (pts 3+2=5) result = %+v, want Success=false SelfCatch=5 Rate=73", res10)
	}

	res10Low := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 608,
		CreatureLevel:    100,
		CurrentHP:        100,
		MaxHP:            1000,
		ItemCatchPoints:  2,
	})
	if res10Low.Success || res10Low.SelfCatch != 5 || res10Low.Rate != 95 {
		t.Fatalf("catchable=10 low HP (pts 3+2=5) result = %+v, want Success=false SelfCatch=5 Rate=95", res10Low)
	}

	res12 := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 612,
		CreatureLevel:    100,
		CurrentHP:        500,
		MaxHP:            1000,
		ItemCatchPoints:  10,
	})
	if res12.Success || res12.SelfCatch != 13 || res12.Rate != 83 {
		t.Fatalf("catchable=12 (pts 3+10=13) result = %+v, want Success=false SelfCatch=13 Rate=83", res12)
	}

	res12Low := handler.AttemptCatch(domaincombat.CatchRequest{
		ActorID:          "1",
		CreatureEntityID: 612,
		CreatureLevel:    100,
		CurrentHP:        100,
		MaxHP:            1000,
		ItemCatchPoints:  10,
	})
	if res12Low.Success || res12Low.SelfCatch != 13 || res12Low.Rate != 95 {
		t.Fatalf("catchable=12 low HP (pts 3+10=13) result = %+v, want Success=false SelfCatch=13 Rate=95", res12Low)
	}

	_ = context.Background()
}
