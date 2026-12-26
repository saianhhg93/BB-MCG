// FIX_75 Part D tests: catch pet visual text effects for success, normal miss,
// blocked rate=-1 reasons (uncatchable, level too high, pet bag full, save error), and invalid target.
package combat

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fix75CatchPetRepo struct {
	domainpet.Repository
	count   int
	saveErr error
}

func (r *fix75CatchPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	out := make([]*domainpet.Pet, r.count)
	for i := range out {
		out[i] = &domainpet.Pet{ID: int64(i + 1), CharacterID: 1}
	}
	return out, nil
}
func (r *fix75CatchPetRepo) Count(context.Context, int64) (int, error) {
	return r.count, nil
}
func (r *fix75CatchPetRepo) Create(_ context.Context, p *domainpet.Pet) error {
	if r.saveErr != nil {
		return r.saveErr
	}
	p.ID = 901
	return nil
}
func (r *fix75CatchPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	return r.Create(context.Background(), p)
}

func newFIX75CatchEnv(t *testing.T, catchable int, creLv int, charLv int, full bool, saveErr error, roll int) (*domaincombat.Participant, *domaincombat.Participant, *domaincombat.TurnProcessor) {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	creRow, _ := json.Marshal(models.CreatureTemplate{ID: 100, Name: "Slime", Catchable: float64(catchable), UseLv: float64(creLv)})
	if err := gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{creRow}); err != nil {
		t.Fatal(err)
	}
	charRepo := &expBookCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Level: charLv, PetMaxNum: 3},
	}}
	petCount := 0
	if full {
		petCount = 100
	}
	petRepo := &fix75CatchPetRepo{count: petCount, saveErr: saveErr}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetGameDataManager(gd)
	petSvc.SetCharacterRepository(charRepo)

	svc := NewService(newTestBattleRepo(), &testBattleLogRepo{}, nil, charRepo, nil, petRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetPetService(petSvc)
	ch := newCombatCatchHandler(svc).(*combatCatchHandler)
	ch.rng = func(int) int { return roll }

	b := domaincombat.NewBattle(domaincombat.BattleTypePVE, 1)
	b.Start()
	player := domaincombat.NewParticipant("1", "Hero", domaincombat.SidePlayer, false)
	player.EntityType, player.EntityID, player.Position, player.Level, player.Speed, player.IsAlive = domaincombat.ParticipantTypeCharacter, 1, 10, charLv, 100, true
	enemy := domaincombat.NewParticipant("e1", "Slime", domaincombat.SideEnemy, true)
	enemy.EntityType, enemy.EntityID, enemy.Position, enemy.Level, enemy.Speed = domaincombat.ParticipantTypeCreature, 100, 0, creLv, 10
	enemy.MaxHP, enemy.CurrentHP, enemy.IsAlive = 100, 10, true
	b.AddParticipant(player)
	b.AddParticipant(enemy)
	tp := domaincombat.NewTurnProcessor(b, nil)
	tp.SetCatchHandler(ch)
	return player, enemy, tp
}

func TestFIX75D_CatchVisualEffects(t *testing.T) {
	p, e, tp := newFIX75CatchEnv(t, 1, 10, 20, false, nil, 0)
	tp.SetCommand(&domaincombat.BattleCommand{ActorID: p.ID, TargetID: e.ID, ActionType: domaincombat.ClientActionCatch})
	res := tp.ProcessNextActor()
	if res.Actions[0].SkillEffID != 2080130010010 {
		t.Fatalf("success SkillEffID = %d, want 2080130010010 (state=%#v notices=%#v)", res.Actions[0].SkillEffID, res.Actions[0].SourceState, res.CatchNotices)
	}
	if len(res.Actions) < 2 || res.Actions[1].BehaviorID != 10160 {
		t.Fatalf("expected BehaviorID=10160 after catch success, got %+v", res.Actions)
	}

	p2, e2, tp2 := newFIX75CatchEnv(t, 1, 10, 20, false, nil, 99)
	tp2.SetCommand(&domaincombat.BattleCommand{ActorID: p2.ID, TargetID: e2.ID, ActionType: domaincombat.ClientActionCatch})
	res2 := tp2.ProcessNextActor()
	if res2.Actions[0].SkillEffID != 2080130010011 {
		t.Fatalf("normal miss SkillEffID = %d, want 2080130010011", res2.Actions[0].SkillEffID)
	}

	blocked := []struct {
		name      string
		catchable int
		creLv     int
		full      bool
		saveErr   error
	}{
		{"uncatchable", 0, 10, false, nil},
		{"level_too_high", 1, 30, false, nil},
		{"bag_full", 1, 10, true, nil},
		{"save_error", 1, 10, false, errors.New("db down")},
	}
	for _, tc := range blocked {
		pb, eb, tpb := newFIX75CatchEnv(t, tc.catchable, tc.creLv, 20, tc.full, tc.saveErr, 0)
		tpb.SetCommand(&domaincombat.BattleCommand{ActorID: pb.ID, TargetID: eb.ID, ActionType: domaincombat.ClientActionCatch})
		rb := tpb.ProcessNextActor()
		if rb.Actions[0].SkillEffID != 0 {
			t.Fatalf("%s: blocked catch must have SkillEffID=0, got %d", tc.name, rb.Actions[0].SkillEffID)
		}
	}

	pi, _, tpi := newFIX75CatchEnv(t, 1, 10, 20, false, nil, 0)
	tpi.SetCommand(&domaincombat.BattleCommand{ActorID: pi.ID, TargetID: "missing", ActionType: domaincombat.ClientActionCatch})
	ri := tpi.ProcessNextActor()
	if ri.Actions[0].SkillEffID != 0 {
		t.Fatalf("invalid target must have SkillEffID=0, got %d", ri.Actions[0].SkillEffID)
	}
}
