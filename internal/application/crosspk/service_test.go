// Unit tests for Cross PK, Team Cross PK, Cross Contention linked-list DTO, awards, and F02 act grants.
package crosspk

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type crossTestRepo struct {
	teams  map[int64]domainpk.CrossPKTeamRecord
	points map[int]domainpk.CrossContentionPoint
}

func (r *crossTestRepo) UpsertCrossPKTeam(_ context.Context, team domainpk.CrossPKTeamRecord) (int64, error) {
	if team.TeamID == 0 {
		team.TeamID = int64(len(r.teams) + 1)
	}
	r.teams[team.TeamID] = team
	return team.TeamID, nil
}
func (r *crossTestRepo) AddCrossPKVotes(_ context.Context, _ string, teamID, delta int64) (int64, error) {
	t := r.teams[teamID]
	t.Votes += delta
	r.teams[teamID] = t
	return t.Votes, nil
}
func (r *crossTestRepo) ListCrossPKVotes(context.Context, string) ([]domainpk.CrossPKTeamRecord, error) {
	var out []domainpk.CrossPKTeamRecord
	for _, t := range r.teams {
		out = append(out, t)
	}
	return out, nil
}
func (r *crossTestRepo) UpsertCrossContentionPoint(_ context.Context, pt domainpk.CrossContentionPoint) error {
	r.points[pt.AreaID] = pt
	return nil
}
func (r *crossTestRepo) ListCrossContentionMap(context.Context, int) ([]domainpk.CrossContentionPoint, error) {
	var out []domainpk.CrossContentionPoint
	for _, p := range r.points {
		out = append(out, p)
	}
	return out, nil
}

type crossCharStore struct {
	c *domainchar.Character
}

func (s *crossCharStore) FindByID(context.Context, int64) (*domainchar.Character, error) { return s.c, nil }
func (s *crossCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.c = c
	return nil
}
func (s *crossCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }

type crossFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *crossFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *crossFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error { return nil }
func (r *crossFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *crossFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *crossFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *crossFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *crossFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *crossFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type crossItemMgr struct {
	bag     map[int]int
	granted map[int]int
}

func (m *crossItemMgr) GrantItem(_ context.Context, _ int64, tid, qty int) error {
	m.granted[tid] += qty
	return nil
}
func (m *crossItemMgr) ConsumeBagTemplate(_ context.Context, _ int64, tid, qty int) bool {
	if m.bag[tid] < qty {
		return false
	}
	m.bag[tid] -= qty
	return true
}

func TestCrossPKAndContentionLinkedList(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "CrossChampion", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 30, 110, 500, 400000
	repo := &crossTestRepo{teams: map[int64]domainpk.CrossPKTeamRecord{}, points: map[int]domainpk.CrossContentionPoint{}}
	feat := &crossFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	items := &crossItemMgr{bag: map[int]int{CrossPKMobaiItemCost: 1}, granted: map[int]int{}}

	svc := NewService(repo, &crossCharStore{c: c}, feat, items, zap.NewNop())
	ctx := context.Background()

	enrollRes := svc.EnrollTeam(ctx, 30, "Dragon")
	if enrollRes["flag"] != true {
		t.Fatalf("EnrollTeam failed: %#v", enrollRes)
	}
	if code, _, _ := svc.CrossPKMobai(ctx, 30, 0, 1); code != 0 || items.granted[3980] != 1 {
		t.Fatalf("CrossPKMobai tier 0 failed: code=%d granted=%#v", code, items.granted)
	}
	if code, _ := svc.TeamCrossPKMobai(ctx, 30, 0); code != 38 || c.MoneyBind != 200000 {
		t.Fatalf("TeamCrossPKMobai failed: code=%d MoneyBind=%d", code, c.MoneyBind)
	}
	if _, awRes := svc.ClaimTeamAward(ctx, 30, 6); awRes["flag"] != true || c.AchillesMedal != 10 {
		t.Fatalf("ClaimTeamAward failed: %#v cbM=%d", awRes, c.AchillesMedal)
	}

	_, _, singleState, fought := svc.FightContentionPoint(ctx, 30, 1, 5, true, false)
	if !fought || c.GroupPvpMedal != 10+ContentionWinActGrant {
		t.Fatalf("FightContentionPoint failed: fought=%v act=%d", fought, c.GroupPvpMedal)
	}
	mData := singleState["mData"].(map[string]interface{})
	area5 := mData["5"].(map[string]interface{})
	membersLL := area5["members"].(map[string]interface{})
	if membersLL["len"] != 1 || membersLL["head"].(map[string]interface{})["obj"] != int64(30) {
		t.Fatalf("expected linked-list members DTO, got %#v", membersLL)
	}
	if _, aw := svc.ClaimContentionAward(ctx, 30, "first", 88); aw["flag"] != true {
		t.Fatalf("ClaimContentionAward failed: %#v", aw)
	}
}
