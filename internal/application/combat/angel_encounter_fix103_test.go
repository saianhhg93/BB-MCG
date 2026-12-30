// FIX_103 Part A RED tests verifying Angel encounter roll triggers only on wild victories.
package combat

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domcombat "mcgame-server/internal/domain/combat"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type spyAngelRoller struct {
	calls   int
	charIDs []int64
	levels  []int
}

func (s *spyAngelRoller) OnWildBattleVictory(_ context.Context, charIDs []int64, levels []int) {
	s.calls++
	s.charIDs = append([]int64(nil), charIDs...)
	s.levels = append([]int(nil), levels...)
}

type noopBattleRepo struct{}

func (noopBattleRepo) GetByID(string) (*domcombat.Battle, error)          { return nil, nil }
func (noopBattleRepo) GetByParticipant(string) (*domcombat.Battle, error) { return nil, nil }
func (noopBattleRepo) Store(*domcombat.Battle) error                      { return nil }
func (noopBattleRepo) Remove(string) error                                { return nil }
func (noopBattleRepo) GetAllActive() []*domcombat.Battle                  { return nil }

type noopBattleLogRepo struct{}

func (noopBattleLogRepo) CreateInitial(context.Context, *domcombat.Battle) (int64, error) {
	return 0, nil
}
func (noopBattleLogRepo) Save(context.Context, *domcombat.Battle) error { return nil }
func (noopBattleLogRepo) FindByID(context.Context, int64) (*domcombat.BattleLog, error) {
	return nil, nil
}
func (noopBattleLogRepo) FindByParticipant(context.Context, string, int) ([]*domcombat.BattleLog, error) {
	return nil, nil
}
func (noopBattleLogRepo) FindRecent(context.Context, int) ([]*domcombat.BattleLog, error) {
	return nil, nil
}

func TestFIX103A_RollAngelOnlyOnWildVictory(t *testing.T) {
	charRepo := &tetDropCharRepo{chars: map[int64]*domainchar.Character{}}
	for _, tc := range []struct {
		id int64
		lv int
	}{{1, 25}, {2, 35}, {3, 55}} {
		c := domainchar.NewCharacter(uuid.New(), "Hero", 1, 0)
		c.ID = tc.id
		c.Level = tc.lv
		_ = charRepo.Create(context.Background(), c)
	}
	battleRepo := noopBattleRepo{}
	svc := NewService(battleRepo, noopBattleLogRepo{}, nil, charRepo, nil, nil, zap.NewNop())
	roller := &spyAngelRoller{}
	svc.SetAngelEncounterRoller(roller)

	makePartyBattle := func(bType domcombat.BattleType, wild bool, fled bool, boss *domcombat.BossContext) *domcombat.Battle {
		b := domcombat.NewBattle(bType, 40)
		b.IsWildEncounter = wild
		b.PlayerFled = fled
		b.BossCtx = boss
		for _, id := range []int64{1, 2, 3} {
			b.AddParticipant(&domcombat.Participant{
				ID: string(rune('a' + id)), Side: domcombat.SidePlayer,
				EntityType: domcombat.ParticipantTypeCharacter, EntityID: id, Level: 10, IsAlive: true,
			})
		}
		b.AddParticipant(&domcombat.Participant{
			ID: "e1", Side: domcombat.SideEnemy, IsNPC: true,
			EntityType: domcombat.ParticipantTypeCreature, EntityID: 43, IsAlive: false,
		})
		return b
	}

	bWildWin := makePartyBattle(domcombat.BattleTypePVE, true, false, nil)
	svc.EndBattle(context.Background(), bWildWin, domcombat.SidePlayer)
	if roller.calls != 1 || len(roller.charIDs) != 3 {
		t.Fatalf("expected 1 call with 3 party players, got calls=%d ids=%v", roller.calls, roller.charIDs)
	}
	if roller.levels[0] != 25 || roller.levels[1] != 35 || roller.levels[2] != 55 {
		t.Fatalf("expected resolved character levels [25 35 55], got %v", roller.levels)
	}

	roller.calls = 0
	svc.EndBattle(context.Background(), makePartyBattle(domcombat.BattleTypePVE, true, false, nil), domcombat.SideEnemy)
	svc.EndBattle(context.Background(), makePartyBattle(domcombat.BattleTypePVE, true, true, nil), domcombat.SidePlayer)
	svc.EndBattle(context.Background(), makePartyBattle(domcombat.BattleTypePVE, false, false, nil), domcombat.SidePlayer)
	svc.EndBattle(context.Background(), makePartyBattle(domcombat.BattleTypePVE, true, false, &domcombat.BossContext{Source: "schedule", BossNID: 100}), domcombat.SidePlayer)
	svc.EndBattle(context.Background(), makePartyBattle(domcombat.BattleTypePVE, true, false, &domcombat.BossContext{Source: "stage", StageKey: "maze"}), domcombat.SidePlayer)
	svc.EndBattle(context.Background(), makePartyBattle(domcombat.BattleTypePVP, true, false, nil), domcombat.SidePlayer)
	if roller.calls != 0 {
		t.Fatalf("non-wild / defeat / flee / boss / stage / PVP battles must not roll angel, got %d calls", roller.calls)
	}
}
