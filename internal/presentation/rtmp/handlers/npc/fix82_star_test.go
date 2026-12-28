// FIX_82: a Tinh Cung fight for a whole party, from the click of the leader to the shards of every member.
package npc_test

import (
	"context"
	"errors"
	"strconv"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	appstarinstance "mcgame-server/internal/application/starinstance"
	combatdomain "mcgame-server/internal/domain/combat"
	domainfeature "mcgame-server/internal/domain/statfeature"
	starhandler "mcgame-server/internal/presentation/rtmp/handlers/starinstance"

	"go.uber.org/zap"
)

type starStates struct {
	domainfeature.Repository
	rows map[int64]*domainfeature.CharacterFeatureState
}

func (s *starStates) ListCharacterFeatureStates(_ context.Context, id int64) ([]*domainfeature.CharacterFeatureState, error) {
	if st := s.rows[id]; st != nil {
		return []*domainfeature.CharacterFeatureState{st}, nil
	}
	return nil, nil
}

func (s *starStates) UpsertCharacterFeatureState(_ context.Context, st *domainfeature.CharacterFeatureState) error {
	s.rows[st.CharacterID] = st
	return nil
}

type brokenStart struct{ starhandler.BattleStarter }

func (brokenStart) StartStarBattle(context.Context, []int64, int, []appcombat.NPCTemplateData, bool, int, int) (*combatdomain.Battle, error) {
	return nil, errors.New("no battle")
}

type shardLog map[int64]map[int]int

func (l shardLog) GrantItem(_ context.Context, id int64, templateID, qty int) error {
	if l[id] == nil {
		l[id] = map[int]int{}
	}
	l[id][templateID] += qty
	return nil
}

func TestFix82_StarPalaceWholeParty(t *testing.T) {
	h := newDTHarness(t, []int64{1, 2, 3}, 9)
	svc := appstarinstance.NewService(h.charRepo, &starStates{rows: map[int64]*domainfeature.CharacterFeatureState{}}, nil, zap.NewNop())
	shards := shardLog{}
	svc.SetShardDelivery(shards, nil)
	h.combatH.SetStarInstanceService(svc)
	star := starhandler.NewHandler(svc, nil, h.charRepo, zap.NewNop())
	trip := &dungeonTrip{dtHarness: h, ids: []int64{1, 2, 3}}
	click := func(id int64) interface{} {
		res, err := star.ClickWarMap(h.ctx(id), []any{float64(5), float64(2)})
		if err != nil {
			t.Fatal(err)
		}
		return res.(map[string]any)["c"]
	}
	used := func(id int64) int {
		st, err := svc.GetWarMap(context.Background(), id)
		if err != nil {
			t.Fatal(err)
		}
		return st.DailyUsed
	}

	star.SetBattles(brokenStart{h.combatH}, h.gd)
	if click(1) != 0 || used(1) != 0 || used(2) != 0 || used(3) != 0 {
		t.Fatalf("a fight that did not start cost %d %d %d attempts", used(1), used(2), used(3))
	}
	star.SetBattles(h.combatH, h.gd)
	if click(2) != 0 {
		t.Fatal("a member who is not the leader started the fight")
	}
	h.charRepo.chars[1].CurrentHP = 0
	if click(1) != -2 {
		t.Fatal("a dead leader started the fight")
	}
	h.charRepo.chars[1].CurrentHP = 5000
	h.charRepo.chars[3].MapID = 14
	if click(1) != 1 {
		t.Fatal("fight refused")
	}
	if used(1) != 1 || used(2) != 1 || used(3) != 0 {
		t.Fatalf("attempts %d %d %d, the member on another map must not pay", used(1), used(2), used(3))
	}
	if len(trip.all(3, "onBattleStart")) != 0 {
		t.Fatal("the member on another map was pulled into the fight")
	}
	battle, err := h.combatSvc.GetPlayerBattle(2)
	if err != nil || battle == nil || battle.WarMapSid != 5 || battle.WarMapLevel != 2 {
		t.Fatalf("member 2 is not in the fight: %v", err)
	}
	for _, id := range []int64{1, 2} {
		starts := trip.all(id, "onBattleStart")
		if len(starts) != 1 || starts[0][0].(map[string]interface{})["bossFlag"] != true {
			t.Fatalf("player %d: battle start %v", id, starts)
		}
		if len(trip.all(id, "updateWarMapStatus")) != 1 {
			t.Fatalf("player %d does not see the used attempt", id)
		}
	}
	h.combatSvc.EndBattle(context.Background(), battle, combatdomain.SidePlayer)
	for _, id := range []int64{1, 2, 1, 2} {
		if _, err := h.combatH.EndBattle(h.ctx(id), []interface{}{battle.ID}); err != nil {
			t.Fatal(err)
		}
	}
	if shards[1][3320] != 4 || shards[2][3320] != 4 || shards[3] != nil {
		t.Fatalf("shards %v", shards)
	}
}

func TestFix82_StarMessengerOpensTheMap(t *testing.T) {
	h := newDTHarness(t, []int64{1}, 30)
	trip := &dungeonTrip{dtHarness: h, ids: []int64{1}}
	trip.script(1, "enter_zodiac_palace")
	if len(trip.all(1, "openStarInsMap")) != 1 {
		t.Fatalf("player %s got no star map", strconv.Itoa(1))
	}
}
