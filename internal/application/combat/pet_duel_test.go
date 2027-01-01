// Automatic pet duels: seats and sides on the wire, the end marker, the round limit and fixed-seat targeting.
package combat

import (
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
)

func duelPet(id int64, level, apt int) *domainpet.Pet {
	p := &domainpet.Pet{
		ID: id, Name: "Pet", Level: level, GrowRate: 1.5,
		AptStrength: apt, AptStamina: apt, AptAgility: apt, AptIntelligence: apt, AptEnergy: apt,
		CreatureData: map[string]interface{}{"id": 1, "resCode": int64(12), "attStrength": 10, "attAgility": 10, "attStamina": 10, "attIntelligence": 10, "attEnergy": 10},
	}
	p.RecalculateStats()
	return p
}

func lastFrame(t *testing.T, result *petarena.DuelResult) map[string]interface{} {
	t.Helper()
	rounds := result.Replay.Rounds
	if len(rounds) == 0 {
		t.Fatal("no rounds")
	}
	frames, ok := rounds[len(rounds)-1].([]map[string]interface{})
	if !ok || len(frames) != 1 {
		t.Fatalf("last round = %v", rounds[len(rounds)-1])
	}
	return frames[0]
}

func TestFix42PetDuelStrongTeamWinsWithReplay(t *testing.T) {
	svc := &Service{}
	strong := []petarena.DuelUnit{{Pet: duelPet(1, 80, 3000), OwnerID: 5, Seat: 5}, {Pet: duelPet(2, 80, 3000), OwnerID: 5, Seat: 6}}
	weak := []petarena.DuelUnit{{Pet: duelPet(3, 5, 300), OwnerID: 6, Seat: 7}}
	strong[0].Pet.CurrentHP = 1

	result := svc.SimulatePetDuel(strong, weak, "d1")
	if !result.ChallengerWon || result.Unfinished {
		t.Fatalf("result = %+v", result)
	}
	if end := lastFrame(t, result); end["end"] != true || end["type"] != 0 || end["result"] != 1 {
		t.Fatalf("end marker = %v", end)
	}
	cList, _ := result.Replay.Start["cList"].(map[string]interface{})
	for _, seat := range []string{"15", "16", "7"} {
		if cList[seat] == nil {
			t.Fatalf("seat %s missing in cList %v", seat, result.Replay.Start["cList"])
		}
	}
	if result.Replay.Start["battleFieldId"] != "d1" || strong[0].Pet.CurrentHP != 1 {
		t.Fatal("duel id lost or the owner's pet was changed")
	}

	if lost := svc.SimulatePetDuel(weak, strong, "d2"); lost.ChallengerWon || lost.Unfinished || lastFrame(t, lost)["result"] != 0 {
		t.Fatalf("lost duel = %+v", lost)
	}
}

func TestFix42PetDuelStopsAtRoundLimit(t *testing.T) {
	svc := &Service{}
	guard := []petarena.DuelCommand{{Action: domaincombat.ClientActionDefend}}
	a := []petarena.DuelUnit{{Pet: duelPet(1, 20, 800), Seat: 5, Commands: guard}}
	b := []petarena.DuelUnit{{Pet: duelPet(2, 20, 800), Seat: 5, Commands: guard}}
	if result := svc.SimulatePetDuel(a, b, "d3"); result.ChallengerWon || !result.Unfinished {
		t.Fatalf("result = %+v", result)
	}
}

func TestFix42PetDuelTargetCodes(t *testing.T) {
	battle := domaincombat.NewBattle(domaincombat.BattleTypePVP, petDuelMapID)
	svc := &Service{}
	getter := NewGamedataSkillAdapter(nil)
	team := []petarena.DuelUnit{{Pet: duelPet(1, 30, 900), Seat: 5}, {Pet: duelPet(2, 60, 2500), Seat: 8}}
	svc.addPetDuelTeam(battle, getter, team, domaincombat.SideEnemy)
	weak, strong := battle.GetParticipant("pet_1"), battle.GetParticipant("pet_2")
	if weak == nil || strong == nil {
		t.Fatal("participants missing")
	}
	strong.CurrentHP = 1
	for code, want := range map[int]*domaincombat.Participant{petDuelTargetAttack: strong, petDuelTargetLowestHP: strong, petDuelTargetSeat: weak, petDuelTargetSeat + 3: strong} {
		if got := petDuelTarget(battle, domaincombat.SideEnemy, code); got != want {
			t.Fatalf("code %d picked %v", code, got.ID)
		}
	}
}

func TestEightAgainstEightFillsBothRows(t *testing.T) {
	svc := &Service{}
	team := func(first int64, owner int64) []petarena.DuelUnit {
		units := make([]petarena.DuelUnit, 0, 8)
		for i, seat := range []int{0, 1, 2, 3, 5, 6, 7, 9} {
			units = append(units, petarena.DuelUnit{Pet: duelPet(first+int64(i), 90, 1500), OwnerID: owner, Seat: seat})
		}
		return units
	}
	result := svc.SimulatePetDuel(team(1, 5), team(101, 6), "king")
	cList, _ := result.Replay.Start["cList"].(map[string]interface{})
	if len(cList) != 16 || cList["0"] == nil || cList["9"] == nil || cList["10"] == nil || cList["19"] == nil {
		t.Fatalf("seats %v", cList)
	}
	if len(result.Replay.Rounds) < 2 {
		t.Fatal("no rounds")
	}
	guard := []petarena.DuelCommand{{Action: domaincombat.ClientActionDefend}}
	a, b := team(1, 5), team(101, 6)
	for i := range a {
		a[i].Commands, b[i].Commands = guard, guard
	}
	if result := svc.SimulatePetDuel(a, b, "limit"); result.ChallengerWon || !result.Unfinished {
		t.Fatalf("after 24 rounds: %+v", result)
	}
}
