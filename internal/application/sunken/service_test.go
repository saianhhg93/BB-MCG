// Unit tests for Sunken City service covering H5 {f, e} enter contract, leave, and mcbeans award.
package sunken

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sunkenTestRepo struct {
	runs []domainpk.SunkenRunRecord
}

func (r *sunkenTestRepo) UpsertSunkenRun(_ context.Context, run domainpk.SunkenRunRecord) (int64, error) {
	run.RunID = int64(len(r.runs) + 1)
	r.runs = append(r.runs, run)
	return run.RunID, nil
}
func (r *sunkenTestRepo) ListSunkenRanks(context.Context, string, int) ([]domainpk.SunkenRunRecord, error) {
	return r.runs, nil
}

type sunkenCharStore struct {
	c *domainchar.Character
}

func (s *sunkenCharStore) FindByID(context.Context, int64) (*domainchar.Character, error) { return s.c, nil }
func (s *sunkenCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.c = c
	return nil
}
func (s *sunkenCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }

type sunkenFeatRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *sunkenFeatRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *sunkenFeatRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error { return nil }
func (r *sunkenFeatRepo) ListCharacterFeatureStates(context.Context, int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *sunkenFeatRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	r.states[st.FeatureKey] = st
	return nil
}
func (r *sunkenFeatRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *sunkenFeatRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *sunkenFeatRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *sunkenFeatRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

func TestSunkenEnterLeaveAndTopAward(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "SunkenDiver", 1, 0)
	c.ID, c.Level = 55, 80
	repo := &sunkenTestRepo{}
	svc := NewService(repo, &sunkenCharStore{c: c}, &sunkenFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}, nil, zap.NewNop())
	ctx := context.Background()

	res, stateDTO := svc.Enter(ctx, 55, []int64{55, 56, 57})
	if res["f"] != true || stateDTO == nil || stateDTO["stage"] != 1 {
		t.Fatalf("SunkenEnter failed: res=%#v state=%#v", res, stateDTO)
	}
	data := svc.GetData(ctx, 55, []int64{55})
	if data["cfg"] == nil || data["top"] == nil {
		t.Fatalf("SunkenGetData missing required blocks: %#v", data)
	}
	if _, ok := svc.TakeTopAward(ctx, 55); ok {
		t.Fatalf("expected TakeTopAward rejected before CompleteRun")
	}
	if err := svc.CompleteRun(ctx, 55); err != nil {
		t.Fatalf("CompleteRun failed: %v", err)
	}
	if _, ok := svc.TakeTopAward(ctx, 55); !ok || c.MCBeans != SunkenBonusBeans {
		t.Fatalf("TakeTopAward failed: ok=%v mcbeans=%d", ok, c.MCBeans)
	}
	if !svc.Leave(ctx, 55) {
		t.Fatalf("Leave failed")
	}
}

func TestSunkenLifecycleValidationAndTimeout(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "SunkenSolo", 1, 0)
	c.ID, c.Level = 77, 80
	svc := NewService(&sunkenTestRepo{}, &sunkenCharStore{c: c}, &sunkenFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}, nil, zap.NewNop())

	start := time.Date(2026, 10, 7, 10, 0, 0, 0, gametime.ICT)
	svc.nowFn = func() time.Time { return start }

	if res, _ := svc.Enter(ctx, 77, nil); res["f"] != false {
		t.Fatalf("expected solo empty Enter rejected, got %#v", res)
	}
	if res, _ := svc.Enter(ctx, 77, []int64{77}); res["f"] != false {
		t.Fatalf("expected single-player Enter rejected, got %#v", res)
	}
	if res, _ := svc.Enter(ctx, 77, []int64{77, 78, 79, 80, 81, 82}); res["f"] != false {
		t.Fatalf("expected oversized 6-player Enter rejected, got %#v", res)
	}

	if res, _ := svc.Enter(ctx, 77, []int64{77, 78, 79}); res["f"] != true {
		t.Fatalf("expected 3-player Enter accepted, got %#v", res)
	}
	if expired := svc.ExpireTimedOutRuns(ctx, start.Add(60*time.Minute)); len(expired) != 0 {
		t.Fatalf("expected 0 expired at 60m, got %v", expired)
	}
	if expired := svc.ExpireTimedOutRuns(ctx, start.Add(121*time.Minute)); len(expired) != 1 || expired[0] != 77 {
		t.Fatalf("expected char 77 expired after 121m, got %v", expired)
	}
}
