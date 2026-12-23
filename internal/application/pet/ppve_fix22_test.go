// Pet PVE challenge rules: saved formation only, turns, award row of the cleared floor, guardians and carving limits.
package pet

import (
	"context"
	"errors"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type stubPPVETeams struct {
	refuse error
	conf   map[string]interface{}
	rules  DuelRules
}

func (s *stubPPVETeams) CheckDuelFormation(_ context.Context, _ int64, conf map[string]interface{}, rules DuelRules) error {
	s.conf, s.rules = conf, rules
	if len(conf) == 0 {
		return ErrDuelEmpty
	}
	return s.refuse
}

func (s *stubPPVETeams) DuelTeam(_ context.Context, charID int64, _ map[string]interface{}) ([]petarena.DuelUnit, error) {
	return []petarena.DuelUnit{{Pet: &domainpet.Pet{ID: 9}, OwnerID: charID, Seat: 5}}, nil
}

type stubPetDuel struct {
	result    petarena.DuelResult
	guardians []petarena.DuelUnit
	fights    int
}

func (s *stubPetDuel) SimulatePetDuel(_, defender []petarena.DuelUnit, duelID string) *petarena.DuelResult {
	s.guardians = defender
	s.fights++
	result := s.result
	result.Replay = petarena.DuelReplay{Start: map[string]interface{}{"battleFieldId": duelID}, Rounds: []interface{}{"r"}}
	return &result
}

type ppveTowerRepo struct {
	*ppveFeatureRepo
	advanced int
}

func (r *ppveTowerRepo) PPVEChallengeNextFloor(ctx context.Context, charID int64, _, _ int, today string) (*domainfeature.PPVEChallengeResult, error) {
	r.advanced++
	state := decodePPVEState(r.states[charID][0].State)
	return &domainfeature.PPVEChallengeResult{NewFloor: state.PPVEFloor + 1, TodayFloor: state.PPVEFloor + 1, FreeTime: state.FreeTime - 1, LastResetDay: today}, nil
}

func newTowerForTest(state *PPVEState, duel petarena.DuelResult) (*PPVEService, *ppveTowerRepo, *stubPPVETeams, *stubPetDuel) {
	repo := &ppveTowerRepo{ppveFeatureRepo: newPPVEFeatureRepo()}
	chars := &ppveCharRepo{chars: map[int64]*domainchar.Character{1: {ID: 1, Level: 40, Gold: 500}}}
	svc := NewPPVEService(repo, chars, zap.NewNop())
	svc.SetGameData(&fakePPVEGameData{rows: map[int]*models.CarveAwardTemplate{
		5: {ID: 5, PayExchangeTime: 1}, 11: {ID: 11, Award: 37, ItemID: 4591, PayExchangeTime: 2}, 12: {ID: 12, FreeExchagne: 60},
	}})
	teams, duels := &stubPPVETeams{}, &stubPetDuel{result: duel}
	svc.SetDuelDependencies(teams, duels)
	state.LastResetDay, state.LastDailyDay = ppveToday(), ppveToday()
	seedPPVEState(repo.ppveFeatureRepo, 1, state)
	return svc, repo, teams, duels
}

func towerConfig() map[string]interface{} {
	return map[string]interface{}{"5": map[string]interface{}{"pid": float64(9), "pos": float64(5)}}
}

func TestFix42PPVEWinPaysFloorRowAndKeepsReplay(t *testing.T) {
	svc, repo, teams, duels := newTowerForTest(&PPVEState{PPVEFloor: 10, FreeTime: 3, KP: 4, PPVEConfig: towerConfig()}, petarena.DuelResult{ChallengerWon: true})
	res, err := svc.ChallengeNextFloor(context.Background(), 1)
	if err != nil {
		t.Fatal(err)
	}
	if !res.Won || res.FloorNum != 11 || res.State.KP != 41 || res.AwardItem != 4591 || res.State.FreeTime != 2 {
		t.Fatalf("result = %+v state = %+v", res, res.State)
	}
	if teams.rules.OwnerLevel != 40 || teams.rules.Seats != 5 || len(teams.conf) != 1 {
		t.Fatalf("formation check got %+v %+v", teams.rules, teams.conf)
	}
	if len(duels.guardians) != 1 || duels.guardians[0].Pet.Level != 11 {
		t.Fatalf("guardians = %+v", duels.guardians)
	}
	if start, rounds, ok := svc.GetReplay(res.ReplayID); !ok || start["battleFieldId"] != res.ReplayID || len(rounds) != 1 {
		t.Fatalf("replay missing: %v %v %v", start, rounds, ok)
	}
	if saved, _ := svc.LoadState(context.Background(), 1); saved.KP != 41 || repo.advanced != 1 {
		t.Fatalf("saved kp = %d advanced = %d", saved.KP, repo.advanced)
	}
}

func TestFix42PPVELossKeepsTurnAndFloor(t *testing.T) {
	svc, repo, _, _ := newTowerForTest(&PPVEState{PPVEFloor: 10, FreeTime: 3, PPVEConfig: towerConfig()}, petarena.DuelResult{Unfinished: true})
	res, err := svc.ChallengeNextFloor(context.Background(), 1)
	if err != nil || res.Won || !res.Unfinished || res.AwardItem != 0 || repo.advanced != 0 || res.State.FreeTime != 3 {
		t.Fatalf("loss: res=%+v err=%v advanced=%d", res, err, repo.advanced)
	}
}

func TestFix42PPVERefusesBeforeFighting(t *testing.T) {
	cases := []struct {
		state *PPVEState
		want  error
	}{
		{&PPVEState{FreeTime: 3}, ErrDuelEmpty},
		{&PPVEState{FreeTime: 0, PPVEConfig: towerConfig()}, ErrNoFreeChallenges},
		{&PPVEState{FreeTime: 3, PPVEFloor: PPVEMaxFloor, PPVEConfig: towerConfig()}, ErrAlreadyMaxFloor},
	}
	for _, tc := range cases {
		svc, _, _, duels := newTowerForTest(tc.state, petarena.DuelResult{ChallengerWon: true})
		if _, err := svc.ChallengeNextFloor(context.Background(), 1); !errors.Is(err, tc.want) || duels.fights != 0 {
			t.Fatalf("err = %v fights = %d, want %v without a fight", err, duels.fights, tc.want)
		}
	}
}

func TestFix42PPVESaveConfigChecksFormation(t *testing.T) {
	svc, _, teams, _ := newTowerForTest(&PPVEState{FreeTime: 3}, petarena.DuelResult{})
	teams.refuse = ErrDuelPetUnbound
	if _, err := svc.SaveConfig(context.Background(), 1, towerConfig()); !errors.Is(err, ErrDuelPetUnbound) {
		t.Fatalf("err = %v", err)
	}
	if saved, _ := svc.LoadState(context.Background(), 1); len(saved.PPVEConfig) != 0 {
		t.Fatalf("refused formation saved: %v", saved.PPVEConfig)
	}
}

func TestFix42PPVEGoldExchangeLimitFollowsFloor(t *testing.T) {
	svc, _, _, _ := newTowerForTest(&PPVEState{PPVEFloor: 4}, petarena.DuelResult{})
	if _, err := svc.ExchangeKPByGold(context.Background(), 1); !errors.Is(err, ErrPPVENoGoldExchange) {
		t.Fatalf("below floor 5: %v", err)
	}
	svc, _, _, _ = newTowerForTest(&PPVEState{PPVEFloor: 11}, petarena.DuelResult{})
	var wg sync.WaitGroup
	var mu sync.Mutex
	granted := 0
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, err := svc.ExchangeKPByGold(context.Background(), 1); err == nil {
				mu.Lock()
				granted++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	state, _ := svc.LoadState(context.Background(), 1)
	if granted != 2 || state.KP != 100 || svc.KPData(state)["gold4awardTimeDaily"] != 0 {
		t.Fatalf("granted = %d kp = %d left = %v", granted, state.KP, svc.KPData(state)["gold4awardTimeDaily"])
	}
}

func TestFix42PPVEGuardiansScaleWithFloor(t *testing.T) {
	svc := &PPVEService{}
	for floor, want := range map[int]int{1: 1, 30: 1, 31: 2, 121: 5, 150: 5} {
		team := svc.floorGuardians(floor)
		if len(team) != want {
			t.Fatalf("floor %d: %d guardians, want %d", floor, len(team), want)
		}
		seen := map[int]bool{}
		for _, unit := range team {
			if seen[unit.Seat] || unit.Seat < petarena.DuelFirstSeat || unit.Seat > petarena.DuelLastSeat {
				t.Fatalf("floor %d: bad seat %d", floor, unit.Seat)
			}
			seen[unit.Seat] = true
		}
	}
}

func TestFix42CarveIconLeadLimit(t *testing.T) {
	part := map[string]interface{}{"0": float64(1105), "1": float64(0)}
	svc, _, _, _ := newTowerForTest(&PPVEState{PPVEFloor: 20, KP: 1000, P: map[string]interface{}{"s0": part}}, petarena.DuelResult{})
	if _, err := svc.LevelUpPetIcon(context.Background(), 1, 0, 0); !errors.Is(err, ErrPPVEIconLead) {
		t.Fatalf("lead over an unlocked icon: %v", err)
	}
	if _, err := svc.LevelUpPetIcon(context.Background(), 1, 0, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.LevelUpPetIcon(context.Background(), 1, 0, 0); err != nil {
		t.Fatalf("after raising the lowest icon: %v", err)
	}
	svc, _, _, _ = newTowerForTest(&PPVEState{PPVEFloor: 3, KP: 1000, P: map[string]interface{}{"s0": part}}, petarena.DuelResult{})
	if _, err := svc.LevelUpPetIcon(context.Background(), 1, 0, 0); err != nil {
		t.Fatalf("locked icons must not count: %v", err)
	}
}
