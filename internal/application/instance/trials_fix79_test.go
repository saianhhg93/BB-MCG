// Part D (Thí Luyện) tests: enter+exit leaves kt empty, daily reset keeps weekly kt, lives/stars, timer expiry, D9 v=2 migration, and party atomicity.
package instance

import (
	"context"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type multiCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *multiCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *multiCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}
func (r *multiCharRepo) UpdatePosition(_ context.Context, id int64, pos domainchar.Position) error {
	if c := r.chars[id]; c != nil {
		c.MapID, c.PosX, c.PosY = pos.MapID, pos.X, pos.Y
	}
	return nil
}

func TestFIX79D_TrialsEnterExitDailyResetAndStars(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "TrialsHero", 1, 0)
	c.ID, c.Level, c.MapID = 60, 140, 9
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	itemRepo := newStageInstItemRepo(20)
	itemSvc := makeStageItemSvc(itemRepo)
	svc := NewService(feat, &multiCharRepo{chars: map[int64]*domainchar.Character{60: c}}, nil, zap.NewNop())
	svc.SetItemService(itemSvc)
	svc.SetSafePointResolver(func(mapID int) (int, int) { return 1725, 1725 })
	ict := time.FixedZone("ICT", 7*3600)
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, ict)
	svc.nowFn = func() time.Time { return now }

	if !TrialsOpen() {
		t.Fatal("TrialsOpen must be true in FIX_79 D")
	}

	if _, ok := svc.TrialsAwardTake(ctx, c.ID); ok {
		t.Fatal("weekly award must be rejected when no floor cleared this week")
	}

	targetMap, _, _, ok := svc.TrialsStart(ctx, c.ID, 1)
	if !ok || targetMap != 561 {
		t.Fatalf("floor 1 must enter map 561, got ok=%v map=%d", ok, targetMap)
	}
	svc.TrialsOut(ctx, c.ID)
	panelAfterExit := svc.TrialsPanelInit(ctx, c.ID)
	kt := panelAfterExit["kt"].(map[string]interface{})
	if len(kt) != 0 {
		t.Fatalf("enter+exit must leave kt empty, got %#v", kt)
	}
	if panelAfterExit["n"] != 1 {
		t.Fatalf("enter+exit must still consume 1 attempt, got n=%v", panelAfterExit["n"])
	}
	if _, ok := svc.TrialsFirstKillAwardTake(ctx, c.ID, 1); ok {
		t.Fatal("first-kill award must be rejected when kt is empty")
	}

	for i := 0; i < 4; i++ {
		if _, _, _, ok := svc.TrialsStart(ctx, c.ID, 1); !ok {
			t.Fatalf("attempt %d should succeed", i+2)
		}
		svc.TrialsOut(ctx, c.ID)
	}
	if _, _, _, ok := svc.TrialsStart(ctx, c.ID, 1); ok {
		t.Fatal("6th attempt same day must be rejected")
	}

	_, _, _, _ = svc.TrialsStart(ctx, c.ID, 1)
	now = now.AddDate(0, 0, 1)
	pNextDay := svc.TrialsPanelInit(ctx, c.ID)
	if pNextDay["n"] != 0 {
		t.Fatalf("next ICT day must reset n to 0, got %v", pNextDay["n"])
	}

	_, _, _, ok = svc.TrialsStart(ctx, c.ID, 1)
	if !ok {
		t.Fatal("should enter floor 1 after daily reset")
	}
	svc.OnTrialsBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "t1", StageKey: stagerun.StageTrials, StageFloor: 1, PlayerIDs: []int64{c.ID}, Won: false, EndedAt: now})
	hud := svc.TrialsTimerAward(ctx, c.ID)
	if hud["life"] != 2 {
		t.Fatalf("losing 1 battle should reduce life to 2, got %#v", hud)
	}
	svc.OnTrialsBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "t2", StageKey: stagerun.StageTrials, StageFloor: 1, PlayerIDs: []int64{c.ID}, Won: true, EndedAt: now})
	pWin := svc.TrialsPanelInit(ctx, c.ID)
	sc := pWin["sc"].(map[string]interface{})
	if sc["1"] != 60 && sc["1"] != float64(60) {
		t.Fatalf("1 loss then win must give 2 stars (60), got %#v", sc)
	}

	now = now.AddDate(0, 0, 1)
	pSameWeek := svc.TrialsPanelInit(ctx, c.ID)
	if pSameWeek["n"] != 0 {
		t.Fatalf("expected daily reset next day, got n=%v", pSameWeek["n"])
	}
	if _, hasF1 := pSameWeek["kt"].(map[string]interface{})["1"]; !hasF1 {
		t.Fatalf("same week next day must preserve kt[1], got %#v", pSameWeek["kt"])
	}

	_, _, _, _ = svc.TrialsStart(ctx, c.ID, 1)
	svc.OnTrialsBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "t3", StageKey: stagerun.StageTrials, StageFloor: 1, PlayerIDs: []int64{c.ID}, Won: true, EndedAt: now})
	sc = svc.TrialsPanelInit(ctx, c.ID)["sc"].(map[string]interface{})
	if sc["1"] != 70 && sc["1"] != float64(70) {
		t.Fatalf("0-loss win must upgrade score to 70, got %#v", sc)
	}

	_, _, _, _ = svc.TrialsStart(ctx, c.ID, 1)
	for i := 0; i < 3; i++ {
		svc.OnTrialsBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "lose" + string(rune('a'+i)), StageKey: stagerun.StageTrials, StageFloor: 1, PlayerIDs: []int64{c.ID}, Won: false, EndedAt: now})
	}
	if num := svc.TrialsTimerAward(ctx, c.ID)["num"]; num != float64(0) {
		t.Fatalf("after 3 losses run must be cleared (num=0), got %v", num)
	}

	_, _, _, _ = svc.TrialsStart(ctx, c.ID, 2)
	expiredAt := now.Add(20 * time.Minute)
	svc.OnTrialsBattleEnd(ctx, appcombat.StageBattleResult{BattleID: "late", StageKey: stagerun.StageTrials, StageFloor: 2, PlayerIDs: []int64{c.ID}, Won: true, EndedAt: expiredAt})
	if _, cleared := svc.TrialsPanelInit(ctx, c.ID)["kt"].(map[string]interface{})["2"]; cleared {
		t.Fatal("win after endAt must NOT mark floor 2 cleared")
	}
}

func TestFIX79D_TrialsD9MigrationRestartAndPartyAtomicity(t *testing.T) {
	ctx := context.Background()
	c1 := domainchar.NewCharacter(uuid.New(), "Lead", 1, 0)
	c1.ID, c1.Level, c1.MapID = 70, 140, 9
	c2 := domainchar.NewCharacter(uuid.New(), "NoTry", 1, 0)
	c2.ID, c2.Level, c2.MapID = 71, 140, 9
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeatureTrials: {
			CharacterID: 70,
			FeatureKey:  domainfeature.FeatureTrials,
			State: map[string]interface{}{
				"kt":    map[string]interface{}{"1": "11|21|1"},
				"sc":    map[string]interface{}{"1": 70},
				"nf":    3,
				"n":     4,
				"a":     map[string]interface{}{"1": 1},
				"at":    "11|21|1",
				"endAt": float64(9999999999999),
				"life":  2,
			},
		},
	}}
	svc := NewService(feat, &multiCharRepo{chars: map[int64]*domainchar.Character{70: c1, 71: c2}}, nil, zap.NewNop())
	p1 := svc.TrialsPanelInit(ctx, 70)
	if len(p1["kt"].(map[string]interface{})) != 0 || len(p1["sc"].(map[string]interface{})) != 0 || p1["n"] != 0 || p1["nf"] != 1 {
		t.Fatalf("D9 migration must clear kt/sc/n/nf: %#v", p1)
	}
	if _, hasA1 := p1["a"].(map[string]interface{})["1"]; !hasA1 || p1["at"] != "11|21|1" {
		t.Fatalf("D9 migration must preserve a and at: %#v", p1)
	}

	now := time.Date(2026, 12, 27, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	svc.nowFn = func() time.Time { return now }
	feat.states[domainfeature.FeatureTrials] = &domainfeature.CharacterFeatureState{
		CharacterID: 70, FeatureKey: domainfeature.FeatureTrials,
		State: map[string]interface{}{"v": 2, "day": "2026-12-27", "n": 0},
	}
	feat.states["71_trials"] = &domainfeature.CharacterFeatureState{
		CharacterID: 71, FeatureKey: domainfeature.FeatureTrials,
		State: map[string]interface{}{"v": 2, "day": "2026-12-27", "n": 5},
	}
	svc.stateStore = stagerun.NewStateStore(&multiFeatRepo{byChar: map[int64]map[string]*domainfeature.CharacterFeatureState{
		70: {domainfeature.FeatureTrials: {CharacterID: 70, FeatureKey: domainfeature.FeatureTrials, State: map[string]interface{}{"v": 2, "day": "2026-12-27", "n": 0}}},
		71: {domainfeature.FeatureTrials: {CharacterID: 71, FeatureKey: domainfeature.FeatureTrials, State: map[string]interface{}{"v": 2, "day": "2026-12-27", "n": 5}}},
	}})
	res, err := svc.EnterTrialsFloor(ctx, []*domainchar.Character{c1, c2}, 1, nil)
	if err != nil || res.OK {
		t.Fatalf("party with exhausted member must fail atomically: res=%+v err=%v", res, err)
	}
	if got := svc.TrialsPanelInit(ctx, 70)["n"]; got != 0 {
		t.Fatalf("leader must NOT lose attempt when member fails validation, got n=%v", got)
	}
}

type multiFeatRepo struct {
	byChar map[int64]map[string]*domainfeature.CharacterFeatureState
}

func (r *multiFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *multiFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error {
	return nil
}
func (r *multiFeatRepo) ListCharacterFeatureStates(_ context.Context, cid int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.byChar[cid] {
		out = append(out, st)
	}
	return out, nil
}
func (r *multiFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.byChar[st.CharacterID] == nil {
		r.byChar[st.CharacterID] = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.byChar[st.CharacterID][st.FeatureKey] = st
	return nil
}
func (r *multiFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *multiFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *multiFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *multiFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}
