// On the field of Bang Hội Chiến every attack goes to the war, whatever the target's PK switch says; elsewhere nothing changes. A battle
// between two teams reaches the screen of everyone in it.
package pk

import (
	"context"
	"fmt"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type warProbe struct {
	seen   []string
	answer bool
}

func (p *warProbe) Attack(_ *rtmp.RPCContext, charID, targetID int64) bool {
	p.seen = append(p.seen, fmt.Sprint(charID, ">", targetID))
	return p.answer
}

func TestFix96_AttacksOnTheFieldGoToTheWar(t *testing.T) {
	h, probe := NewHandler(nil, nil, zap.NewNop()), &warProbe{answer: true}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(&pkSPTransport{})
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}
	call := func(mapID int) string {
		conn.SetSceneInfo(mapID, 1)
		res, err := h.PVPStartClient(ctx, []interface{}{float64(2)})
		if err != nil {
			t.Fatal(err)
		}
		return fmt.Sprint(res)
	}
	if got := call(54); got != "map[blocked:guild_war success:false]" {
		t.Fatal("without a war: ", got)
	}
	h.SetFieldWar(probe)
	if got := call(101); got != "map[blocked:treasure_hunt success:false]" || len(probe.seen) != 0 {
		t.Fatal(got, probe.seen)
	}
	if got := call(540); got != "map[blocked:mirage success:false]" || len(probe.seen) != 0 {
		t.Fatal(got, probe.seen)
	}
	if got := call(54); got != "map[success:true]" || fmt.Sprint(probe.seen) != "[1>2]" {
		t.Fatal(got, probe.seen)
	}
	probe.answer = false
	if got := call(54); got != "map[blocked:guild_war success:false]" {
		t.Fatal(got)
	}
	if got := call(9); got != "map[blocked:target_apvp_off success:false]" || len(probe.seen) != 2 {
		t.Fatal(got, probe.seen)
	}
}

func TestFix96_TeamBattleReachesEveryScreen(t *testing.T) {
	var chars []*domainchar.Character
	server := rtmp.NewServer(config.RTMPConfig{}, zap.NewNop(), rtmp.NewRPCDispatcher(zap.NewNop()))
	screens := map[int64]*pkSPTransport{}
	for id := int64(1); id <= 3; id++ {
		chars = append(chars, &domainchar.Character{ID: id, Name: "P", Level: 80, MaxHP: 100, CurrentHP: 100, MaxSP: 150, CurrentSP: 10})
		conn := server.AllocateConnection()
		screens[id] = &pkSPTransport{}
		conn.SetTransport(screens[id])
		conn.SetCharacter(fmt.Sprint(id))
		conn.SetSceneInfo(54, id)
	}
	h := NewHandler(nil, server, zap.NewNop())
	if _, err := h.StartTeamBattle(context.Background(), []int64{1}, []int64{3}, 54, 2); err == nil {
		t.Fatal("no combat service")
	}
	h.SetCombatService(appcombat.NewService(postgres.NewInMemoryBattleRepository(), nil, nil, memrepo.NewCharacters(chars...), nil, pkSPPetRepo{}, zap.NewNop()))
	battle, err := h.StartTeamBattle(context.Background(), []int64{1, 2}, []int64{3}, 54, 2)
	if err != nil || battle.MapID != 54 || battle.ChannelID != 2 {
		t.Fatal(battle, err)
	}
	for id, guest := range map[int64]bool{1: false, 2: false, 3: true} {
		seen := 0
		for _, c := range screens[id].calls {
			if c.method == "onBattleStart" && c.args[0].(map[string]interface{})["guest"] == guest {
				seen++
			}
		}
		if seen != 1 {
			t.Fatalf("player %d saw %d battle starts", id, seen)
		}
	}
	if _, err := h.StartTeamBattle(context.Background(), nil, []int64{3}, 54, 2); err == nil {
		t.Fatal("empty team")
	}
}

type arenaProbe struct{ warProbe }

func (p *arenaProbe) HeroBoard(context.Context) map[string]interface{} {
	return map[string]interface{}{"1": "hero"}
}

func TestFix99_AttacksInTheAchillesArena(t *testing.T) {
	h, probe := NewHandler(nil, nil, zap.NewNop()), &arenaProbe{warProbe{answer: true}}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(&pkSPTransport{})
	conn.SetSceneInfo(60, 1)
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn}
	call := func(rpc func(*rtmp.RPCContext, []interface{}) (interface{}, error), args ...interface{}) string {
		res, err := rpc(ctx, args)
		return fmt.Sprint(res, err)
	}
	if got := call(h.PVPStartClient, float64(2)) + call(h.GetCrossBattleRank); got != "map[blocked:achilles success:false] <nil>map[] <nil>" {
		t.Fatal("without an arena: ", got)
	}
	h.SetAchilles(probe)
	if got := call(h.PVPStartClient, float64(2)); got != "map[success:true] <nil>" {
		t.Fatal(got)
	}
	probe.answer = false
	if got := call(h.Assassinate, float64(3)); got != "map[blocked:achilles success:false] <nil>" || fmt.Sprint(probe.seen) != "[1>2 1>3]" {
		t.Fatal(got, probe.seen)
	}
	if got := call(h.GetCrossBattleRank); got != "map[1:hero] <nil>" {
		t.Fatal(got)
	}
	for _, args := range [][]interface{}{nil, {"x"}} {
		if _, err := h.Assassinate(ctx, args); err == nil {
			t.Fatal("accepted: ", args)
		}
	}
	ctx.CharacterID = ""
	if _, err := h.Assassinate(ctx, []interface{}{float64(3)}); err == nil || len(probe.seen) != 2 {
		t.Fatal("a stranger attacked")
	}
}
