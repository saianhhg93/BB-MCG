// Unit tests for Phase 5 instance systems: Dota, Trials, Nine Floor, HMT (omitting awd key), and DXD.
package instance

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type instCharRepo struct {
	c *domainchar.Character
}

func (r *instCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) { return r.c, nil }
func (r *instCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}
func (r *instCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }

type instFeatureRepo struct {
	states map[string]*domainfeature.CharacterFeatureState
}

func (r *instFeatureRepo) GetCharacterProgression(context.Context, int64) (*domainfeature.CharacterProgression, error) {
	return nil, nil
}
func (r *instFeatureRepo) UpsertCharacterSoulProgression(context.Context, int64, int, int64) error { return nil }
func (r *instFeatureRepo) ListCharacterFeatureStates(_ context.Context, _ int64) ([]*domainfeature.CharacterFeatureState, error) {
	var out []*domainfeature.CharacterFeatureState
	for _, st := range r.states {
		out = append(out, st)
	}
	return out, nil
}
func (r *instFeatureRepo) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	if r.states == nil {
		r.states = map[string]*domainfeature.CharacterFeatureState{}
	}
	r.states[st.FeatureKey] = st
	return nil
}
func (r *instFeatureRepo) ListPetFeatureStates(context.Context, int64) ([]*domainfeature.PetFeatureState, error) {
	return nil, nil
}
func (r *instFeatureRepo) UpsertPetFeatureState(context.Context, *domainfeature.PetFeatureState) error {
	return nil
}
func (r *instFeatureRepo) GetActiveMount(context.Context, int64) (*domainfeature.ActiveMount, error) {
	return nil, nil
}
func (r *instFeatureRepo) PPVEChallengeNextFloor(context.Context, int64, int, int, string) (*domainfeature.PPVEChallengeResult, error) {
	return nil, nil
}

type instItemGranter struct {
	granted map[int]int
}

func (g *instItemGranter) GrantItem(_ context.Context, _ int64, tid, qty int) error {
	g.granted[tid] += qty
	return nil
}

func TestInstanceModesContracts(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "InstHero", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind, c.Chivalry = 15, 135, 100, 500000, 1000
	feat := &instFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	items := &instItemGranter{granted: map[int]int{}}
	svc := NewService(feat, &instCharRepo{c: c}, items, zap.NewNop())
	ctx := context.Background()

	okDota, dotaData, _ := svc.DotaGotoMap(ctx, 15)
	if !okDota || dotaData["tData"] == nil {
		t.Fatalf("DotaGotoMap failed")
	}
	if _, _, ok := svc.DotaAttackNPC(ctx, 15, 1001); !ok {
		t.Fatalf("DotaAttackNPC failed")
	}

	mapID, _, _, started := svc.TrialsStart(ctx, 15, 1)
	if !started || mapID != 558 {
		t.Fatalf("TrialsStart expected map 558, got %d started=%v", mapID, started)
	}
	if _, ok := svc.TrialsFirstKillAwardTake(ctx, 15, 1); !ok || items.granted[4725] != 1 {
		t.Fatalf("TrialsFirstKillAwardTake failed: granted=%#v", items.granted)
	}
	if _, ok := svc.TrialsAwardTake(ctx, 15); !ok || items.granted[4730] != 1 {
		t.Fatalf("TrialsAwardTake failed: granted=%#v", items.granted)
	}

	if _, ok := svc.AttachNineFloorBoss(ctx, 15, 1); !ok {
		t.Fatalf("AttachNineFloorBoss failed")
	}
	if _, nineRes, ok := svc.GetNineBossAward(ctx, 15, 10, 1); !ok || c.Gold != 80 || nineRes["f"] != 1 {
		t.Fatalf("GetNineBossAward direct gold failed: gold=%d res=%#v", c.Gold, nineRes)
	}

	baseNow := time.Date(2026, 12, 18, 10, 0, 0, 0, time.FixedZone("ICT", 7*3600))
	curNow := baseNow
	svc.nowFn = func() time.Time { return curNow }

	_, hmtEntered, _ := svc.EnterHMTAdvRoom(ctx, 15, 2)
	if _, hasAwd := hmtEntered["awd"]; hasAwd {
		t.Fatalf("awd must NOT be present immediately after EnterHMTAdvRoom")
	}
	curNow = baseNow.Add(15 * time.Minute)
	hmtEnded := svc.EndHMTRoom(ctx, c, 2)
	if _, hasAwd := hmtEnded["awd"]; !hasAwd {
		t.Fatalf("expected awd present after ending cultivation >= 10 min")
	}
	_, hmtAfter, claimed := svc.ClaimHMTAward(ctx, 15)
	if !claimed {
		t.Fatalf("expected HMT claim ok")
	}
	if _, stillHasAwd := hmtAfter["awd"]; stillHasAwd {
		t.Fatalf("awd key MUST be omitted after ClaimHMTAward")
	}

	beforeDXD := c.MoneyBind
	if _, ok, _ := svc.RegisterDXD(ctx, 15, false); !ok || c.MoneyBind != beforeDXD {
		t.Fatalf("DXD decline should not charge silver: before=%d after=%d", beforeDXD, c.MoneyBind)
	}
	if _, ok, _ := svc.RegisterDXD(ctx, 15, true); !ok || c.MoneyBind != beforeDXD-DXDRegisterSilver {
		t.Fatalf("DXD accept should deduct 300k silver, got MoneyBind=%d", c.MoneyBind)
	}
}
