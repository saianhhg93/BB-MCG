// Duel formation rules and the carving bonuses that only duelling pets receive.
package pet

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type duelPetRepo struct {
	domainpet.Repository
	pets []*domainpet.Pet
}

func (r *duelPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return r.pets, nil
}

func duelMember(id int64, tid, level int, growth float64, bound bool) *domainpet.Pet {
	p := &domainpet.Pet{ID: id, CharacterID: 1, TemplateID: tid, Level: level, GrowRate: growth, Property: map[string]interface{}{}}
	if bound {
		p.SetBinded(true)
	}
	return p
}

func seats(pairs ...interface{}) map[string]interface{} {
	conf := map[string]interface{}{}
	for i := 0; i < len(pairs); i += 2 {
		conf[pairs[i].(string)] = map[string]interface{}{"pid": float64(pairs[i+1].(int)), "cmdList": []interface{}{
			map[string]interface{}{"action": float64(-50), "id": "5345", "t": "54"},
		}}
	}
	return conf
}

func TestFix42DuelFormationRules(t *testing.T) {
	repo := &duelPetRepo{pets: []*domainpet.Pet{
		duelMember(1, 100, 60, 2.0, true), duelMember(2, 100, 60, 1.5, true), duelMember(3, 101, 60, 1.5, true),
		duelMember(4, 102, 60, 1.5, false), duelMember(5, 103, 70, 1.5, true), duelMember(6, 2277, 49, 2.0, true),
		duelMember(7, 2277, 55, 1.9, true),
	}}
	svc := NewService(repo, zap.NewNop())
	base := DuelRules{OwnerLevel: 60, Seats: 2, MinTopGrowth: 1.9}
	lead := DuelRules{OwnerLevel: 60, Seats: 3, LeadPetTIDs: []int{2277, 2278}}
	cases := []struct {
		name  string
		conf  map[string]interface{}
		rules DuelRules
		want  error
	}{
		{"empty", nil, base, ErrDuelEmpty},
		{"locked seat", seats("7", 1), base, ErrDuelSeat},
		{"foreign pet", seats("5", 99), base, ErrDuelPetMissing},
		{"unbound", seats("5", 4), base, ErrDuelPetUnbound},
		{"level", seats("5", 5), base, ErrDuelPetLevel},
		{"same kind", seats("5", 1, "6", 2), base, ErrDuelPetDuplicate},
		{"no purple", seats("5", 3), base, ErrDuelPurplePet},
		{"ok", seats("5", 1, "6", 3), base, nil},
		{"no lead", seats("5", 1), lead, ErrDuelLeadPet},
		{"weak lead", seats("5", 6), lead, ErrDuelLeadPet},
		{"lead", seats("5", 7, "6", 1), lead, nil},
	}
	for _, tc := range cases {
		if err := svc.CheckDuelFormation(context.Background(), 1, tc.conf, tc.rules); !errors.Is(err, tc.want) {
			t.Fatalf("%s: err = %v, want %v", tc.name, err, tc.want)
		}
	}
	team, err := svc.DuelTeam(context.Background(), 1, seats("5", 1, "8", 3))
	if err != nil || len(team) != 2 || team[1].Seat != 8 || len(team[0].Commands) != 1 || team[0].Commands[0].SkillID != 5345 || team[0].Commands[0].Target != 54 {
		t.Fatalf("team = %+v err = %v", team, err)
	}
	if team[0].Pet == repo.pets[0] {
		t.Fatal("duel must work on a copy")
	}
}

func TestFix42CarvingBonusesReachDuelPets(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	load := func(table string, row interface{}) {
		raw, _ := json.Marshal(row)
		if err := mgr.GetCache().LoadTable(table, []json.RawMessage{raw}); err != nil {
			t.Fatal(err)
		}
	}
	load(models.TableCarve, models.CarveTemplate{ID: 1102, P: 1, Pv: 40})
	load(models.TableCarveMaster, models.CarveMasterTemplate{ID: 2, P1: 1, Pv1: 5, P2: 2, Pv2: 7})
	feat := newPPVEFeatureRepo()
	seedPPVEState(feat, 1, &PPVEState{MasterLevel: 2, P: map[string]interface{}{"s0": map[string]interface{}{"0": float64(1102)}}})
	svc := NewService(&duelPetRepo{}, zap.NewNop())
	svc.SetStatFeatureRepository(feat)
	svc.SetGameDataManager(mgr)
	bonuses := svc.carveBonuses(context.Background(), 1)
	if bonuses.Flat[1] != 45 || bonuses.Flat[2] != 7 {
		t.Fatalf("bonuses = %+v", bonuses)
	}
	if other := svc.carveBonuses(context.Background(), 2); !other.IsZero() {
		t.Fatalf("no carving must give nothing: %+v", other)
	}
}

func TestFieldFormationUsesTenSeatsAndEightPets(t *testing.T) {
	repo := &duelPetRepo{}
	pairs := []interface{}{}
	for i := 1; i <= 9; i++ {
		repo.pets = append(repo.pets, duelMember(int64(i), 100+i, 90+i, 1.9, true))
		pairs = append(pairs, string(rune('0'+i)), i)
	}
	svc, ctx := NewService(repo, zap.NewNop()), context.Background()
	rules := DuelRules{OwnerLevel: 95, Seats: 8, FullField: true, MinTopGrowth: 1.9}
	if err := svc.CheckDuelFormation(ctx, 1, seats(pairs...), rules); !errors.Is(err, ErrDuelTooMany) {
		t.Fatalf("nine pets: %v", err)
	}
	eight := seats(append([]interface{}{"0", 1}, pairs[2:16]...)...)
	if err := svc.CheckDuelFormation(ctx, 1, eight, rules); err != nil {
		t.Fatal(err)
	}
	if team, err := svc.FieldTeam(ctx, 1, eight); err != nil || len(team) != 8 || team[0].Seat != 0 {
		t.Fatalf("team %v %v", team, err)
	}
	if roster, err := svc.FieldRoster(ctx, 1, 90); err != nil || len(roster) != 5 || roster[0].Level != 95 {
		t.Fatalf("roster %v %v", roster, err)
	}
}
