// FIX_89 Part D tests: map exp_multi scaling for flagged dungeons (2.0/2.5), single pet EXP scaling,
// unchanged silver, map 576 untouched, double-EXP window stacking (4x/5x), and <=0 fallback.
package combat

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domcombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type expTestPetRepo struct {
	pets map[int64]*domainpet.Pet
}

func (r *expTestPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	cp := *p
	r.pets[p.ID] = &cp
	return nil
}
func (r *expTestPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	if p, ok := r.pets[id]; ok {
		cp := *p
		return &cp, nil
	}
	return nil, nil
}
func (r *expTestPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (r *expTestPetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (r *expTestPetRepo) Delete(context.Context, int64) error                  { return nil }
func (r *expTestPetRepo) Count(context.Context, int64) (int, error)            { return 0, nil }
func (r *expTestPetRepo) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (r *expTestPetRepo) ClearFollowing(context.Context, int64) error          { return nil }

func runMatDaoExpBattle(t *testing.T, mapID int, mapExpMulti float64, now time.Time, flagEnabled bool) (*domcombat.BattleResult, int64, int64) {
	t.Helper()
	char := domainchar.NewCharacter(uuid.New(), "ExpHero", 1, 0)
	char.ID = 1
	char.Level = 100
	char.Experience = 0
	char.MoneyBind = 0
	charRepo := &tetDropCharRepo{chars: map[int64]*domainchar.Character{1: char}}
	pet := &domainpet.Pet{ID: 10, CharacterID: 1, Level: 100, Experience: 0, MaxHP: 1000, CurrentHP: 1000, Life: 1000}
	petRepo := &expTestPetRepo{pets: map[int64]*domainpet.Pet{10: pet}}
	battleRepo := newTestBattleRepo()
	svc := NewService(battleRepo, &testBattleLogRepo{}, nil, charRepo, nil, petRepo, zap.NewNop())

	gd := gamedata.NewManager(nil, zap.NewNop())
	rawMaps, _ := json.Marshal([]models.MapTemplate{
		{ID: int64(mapID), Name: "M", ExpMulti: mapExpMulti},
	})
	var rows []json.RawMessage
	_ = json.Unmarshal(rawMaps, &rows)
	if err := gd.GetCache().LoadTable(models.TableMap, rows); err != nil {
		t.Fatalf("load map: %v", err)
	}
	svc.SetGameDataManager(gd)
	svc.SetNowFunc(func() time.Time { return now })
	svc.SetMapExpMultiEnabled(func(id int) bool { return flagEnabled && id == mapID })

	battle := domcombat.NewBattle(domcombat.BattleTypePVE, mapID)
	battle.AddParticipant(&domcombat.Participant{
		ID: "1", Name: "ExpHero", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypeCharacter,
		EntityID: 1, Level: 100, MaxHP: 1000, CurrentHP: 1000, IsAlive: true,
	})
	battle.AddParticipant(&domcombat.Participant{
		ID: "pet_10", Name: "Pet", Side: domcombat.SidePlayer, EntityType: domcombat.ParticipantTypePet,
		EntityID: 10, OwnerID: 1, Level: 100, MaxHP: 1000, CurrentHP: 1000, IsAlive: true,
	})
	battle.AddParticipant(&domcombat.Participant{
		ID: "npc_1", Name: "M", Side: domcombat.SideEnemy, IsNPC: true, EntityType: domcombat.ParticipantTypeCreature,
		EntityID: 448, Level: 100, MaxHP: 1000, CurrentHP: 0, IsAlive: false,
	})

	res := svc.EndBattle(context.Background(), battle, domcombat.SidePlayer)
	return res, petRepo.pets[10].Experience, charRepo.chars[1].MoneyBind
}

func TestMatDaoExp_MultipliersPetSilverAndDoubleWindow(t *testing.T) {
	normalTime := time.Date(2026, 12, 29, 10, 0, 0, 0, gametime.ICT)
	doubleTime := time.Date(2026, 12, 29, 21, 0, 0, 0, gametime.ICT)

	baseRes, basePetExp, baseSilver := runMatDaoExpBattle(t, 15, 1.0, normalTime, false)
	if baseRes.ExpReward != 1000 || basePetExp != 500 {
		t.Fatalf("baseline got exp=%d pet=%d, want 1000/500", baseRes.ExpReward, basePetExp)
	}

	f1Res, f1PetExp, f1Silver := runMatDaoExpBattle(t, 140106, 2.0, normalTime, true)
	if f1Res.ExpReward != 2000 || f1PetExp != 1000 || f1Silver != baseSilver {
		t.Fatalf("floor 1 got exp=%d pet=%d silver=%d, want 2000/1000/%d", f1Res.ExpReward, f1PetExp, f1Silver, baseSilver)
	}

	f2Res, f2PetExp, f2Silver := runMatDaoExpBattle(t, 140105, 2.0, normalTime, true)
	if f2Res.ExpReward != 2000 || f2PetExp != 1000 || f2Silver != baseSilver {
		t.Fatalf("floor 2 got exp=%d pet=%d silver=%d, want 2000/1000/%d", f2Res.ExpReward, f2PetExp, f2Silver, baseSilver)
	}

	f3Res, f3PetExp, f3Silver := runMatDaoExpBattle(t, 140104, 2.5, normalTime, true)
	if f3Res.ExpReward != 2500 || f3PetExp != 1250 || f3Silver != baseSilver {
		t.Fatalf("floor 3 got exp=%d pet=%d silver=%d, want 2500/1250/%d", f3Res.ExpReward, f3PetExp, f3Silver, baseSilver)
	}

	m576Res, m576PetExp, _ := runMatDaoExpBattle(t, 576, 2.0, normalTime, false)
	if m576Res.ExpReward != 1000 || m576PetExp != 500 {
		t.Fatalf("map 576 must stay untouched: exp=%d pet=%d, want 1000/500", m576Res.ExpReward, m576PetExp)
	}

	zeroRes, _, _ := runMatDaoExpBattle(t, 140106, 0, normalTime, true)
	negRes, _, _ := runMatDaoExpBattle(t, 140106, -1, normalTime, true)
	if zeroRes.ExpReward != 1000 || negRes.ExpReward != 1000 {
		t.Fatalf("exp_multi <= 0 must fall back to 1.0: zero=%d neg=%d", zeroRes.ExpReward, negRes.ExpReward)
	}

	d1Res, d1PetExp, _ := runMatDaoExpBattle(t, 140106, 2.0, doubleTime, true)
	if d1Res.ExpReward != 4000 || d1PetExp != 2000 {
		t.Fatalf("floor 1 in double-EXP window got exp=%d pet=%d, want 4000/2000", d1Res.ExpReward, d1PetExp)
	}

	d3Res, d3PetExp, _ := runMatDaoExpBattle(t, 140104, 2.5, doubleTime, true)
	if d3Res.ExpReward != 5000 || d3PetExp != 2500 {
		t.Fatalf("floor 3 in double-EXP window got exp=%d pet=%d, want 5000/2500", d3Res.ExpReward, d3PetExp)
	}
}
