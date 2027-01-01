// Wire contract of the pet arena RPCs on Flash and H5: callback names, payload fields, refusals and replay order.
package petarena

import (
	"reflect"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func formationArg() map[string]interface{} {
	return map[string]interface{}{"5": map[string]interface{}{"pid": float64(1), "pos": float64(5)}}
}

func TestArenaPointsShipUnderBothKeys(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "arena_hero", 1, 0)
	char.PetArenaPoint, char.PetArenaActPoint = 10, 25
	dto := char.ToDTO()
	if dto["paPnt"] != 10 || dto["petArenaPoint"] != 10 || dto["petPK"] != 25 || dto["petArenaActPoint"] != 25 {
		t.Fatalf("dto points: %v %v %v %v", dto["paPnt"], dto["petArenaPoint"], dto["petPK"], dto["petArenaActPoint"])
	}
}

func TestArenaRPCsAreRegistered(t *testing.T) {
	w := newArenaWorld()
	dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
	w.handler.RegisterHandlers(dispatcher)
	ctx := w.login("55", false)
	for _, rpc := range []string{
		"getPetArenaData", "getPetArenaDataActivity", "getPetArenaRank", "getPetArenaRankActivity", "getPetRankAward",
		"getPetRankAwardActivity", "getPetArenaSysMsg", "getPetArenaSysMsgActivity", "getPetArenaConf",
		"getPetArenaConfActivity", "getPetConf", "getLastPetArenaRank", "getLastPetArenaRankActivity",
		"getPetArenaActivityInfo", "clearArenaCD", "clearArenaCDActivity", "addPetFightNum", "addPetFightNumActivity",
	} {
		if _, err := dispatcher.Dispatch(ctx.Connection, rpc, nil); err != nil {
			t.Fatalf("%s: %v", rpc, err)
		}
	}
	for rpc, args := range map[string][]interface{}{
		"petArenaTicket": {"Team", formationArg()}, "petArenaTicketActivity": {"Team", formationArg()},
		"petFightConf": {formationArg(), 1.0, false}, "petFightResultActivity": {formationArg()},
		"replayPetFight": {"1"}, "replayPetPVEFight": {"x"}, "petArenaFight": {"66"}, "petArenaFightActivity": {"66"},
	} {
		if _, err := dispatcher.Dispatch(ctx.Connection, rpc, args); err != nil {
			t.Fatalf("%s: %v", rpc, err)
		}
	}
}

func TestArenaFlowFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		w := newArenaWorld()
		hero, rival := w.login("55", ws), w.login("66", ws)

		if _, err := w.handler.GetPetArenaData(hero, nil); err != nil {
			t.Fatal(err)
		}
		if cmd, ok := w.wires["55"].find("onGetEnemies"); !ok || cmd.args[0] != nil {
			t.Fatalf("ws=%v unregistered players need onGetEnemies(null): %v", ws, cmd.args)
		}
		if _, err := w.handler.PetArenaTicket(hero, []interface{}{"Team", formationArg()}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.handler.PetArenaTicket(rival, []interface{}{"Foe", formationArg()}); err != nil {
			t.Fatal(err)
		}
		if _, err := w.handler.PetArenaFight(hero, []interface{}{"66", []interface{}{0.0}}); err != nil {
			t.Fatal(err)
		}
		report, ok := w.wires["55"].find("onPetArenaFight")
		if !ok {
			t.Fatalf("ws=%v sent %v", ws, w.wires["55"].methods())
		}
		payload := report.args[0].(map[string]interface{})
		for key, want := range map[string]interface{}{"guest": false, "g_name": "Rival", "result": 1, "pnt": 20, "bid": "1", "today": 1, "maxCombo": 1} {
			if payload[key] != want {
				t.Fatalf("ws=%v %s = %v, want %v", ws, key, payload[key], want)
			}
		}
		if payload["cd"].(float64) <= 0 || len(payload["enemy"].([]map[string]interface{})) != 2 {
			t.Fatalf("ws=%v payload = %v", ws, payload)
		}
		assertAMF0(t, "fight", payload)
		guest, ok := w.wires["66"].find("onPetArenaFight")
		if row, _ := guest.args[0].(map[string]interface{}); !ok || row["guest"] != true || row["h_name"] != "Hero" || row["rank"] != 1 {
			t.Fatalf("ws=%v defender report = %v", ws, guest.args)
		}
		if !reflect.DeepEqual(w.tasks.ids, []string{"26"}) {
			t.Fatalf("diary tasks = %v", w.tasks.ids)
		}

		w.login("55", ws)
		hero.Connection = w.online["55"]
		if ok, err := w.handler.ReplayPetFight(hero, []interface{}{"1"}); err != nil || ok != true {
			t.Fatalf("replay = %v %v", ok, err)
		}
		for wait := 0; wait < 100 && len(w.wires["55"].methods()) < 2; wait++ {
			time.Sleep(10 * time.Millisecond)
		}
		if got := w.wires["55"].methods(); !reflect.DeepEqual(got, []string{"onBattleReplay", "onBattlePlayList"}) {
			t.Fatalf("ws=%v replay pushes %v", ws, got)
		}
	}
}

func TestArenaPurchasesFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		w := newArenaWorld()
		hero, rival := w.login("55", ws), w.login("66", ws)
		_, _ = w.handler.PetArenaTicket(hero, []interface{}{"Team", formationArg()})
		_, _ = w.handler.PetArenaTicket(rival, []interface{}{"Foe", formationArg()})
		if _, err := w.handler.AddPetFightNum(hero, []interface{}{999.0}); err != nil || w.chars[55].Gold != 495 {
			t.Fatalf("ws=%v gold = %d err = %v", ws, w.chars[55].Gold, err)
		}
		cmd, _ := w.wires["55"].find("addArenaNum")
		if row, _ := cmd.args[0].(map[string]interface{}); row["f"] != true || row["max"] != 21 {
			t.Fatalf("ws=%v addArenaNum = %v", ws, cmd.args)
		}
		_, _ = w.handler.PetArenaFight(hero, []interface{}{"66"})
		if ok, err := w.handler.ClearArenaCD(hero, nil); err != nil || ok != true || w.chars[55].Gold != 475 {
			t.Fatalf("ws=%v clear = %v gold = %d err = %v", ws, ok, w.chars[55].Gold, err)
		}
		if res, err := w.handler.GetPetRankAward(hero, nil); err != nil || res != false {
			t.Fatalf("ws=%v award without a finished season = %v %v", ws, res, err)
		}
		if _, ok := w.wires["55"].find("onSystemMidMsg"); !ok {
			t.Fatalf("ws=%v refusal must be shown", ws)
		}
	}
}

func TestArenaPanelPayloads(t *testing.T) {
	w := newArenaWorld()
	hero, rival := w.login("55", true), w.login("66", true)
	if _, err := w.handler.GetPetArenaConf(hero, nil); err != nil {
		t.Fatal(err)
	}
	if cmd, ok := w.wires["55"].find("onGetPetConf"); !ok || cmd.args[0] != nil {
		t.Fatalf("missing formation must be null: %v", cmd.args)
	}
	_, _ = w.handler.PetArenaTicket(hero, []interface{}{"Team", formationArg()})
	_, _ = w.handler.PetArenaTicket(rival, []interface{}{"Foe", formationArg()})
	if conf, _ := w.handler.GetPetArenaConf(hero, nil); conf.(map[string]interface{})["conf1"] == nil {
		t.Fatalf("conf = %v", conf)
	}
	for label, call := range map[string]rtmp.HandlerFunc{
		"rank": w.handler.GetPetArenaRank, "rankAct": w.handler.GetPetArenaRankActivity, "last": w.handler.GetLastPetArenaRank,
		"lastAct": w.handler.GetLastPetArenaRankActivity, "info": w.handler.GetPetArenaActivityInfo, "data": w.handler.GetPetArenaData,
	} {
		res, err := call(hero, nil)
		if err != nil {
			t.Fatalf("%s: %v", label, err)
		}
		assertAMF0(t, label, res)
	}
	if _, err := w.handler.GetPetArenaSysMsg(hero, []interface{}{0.0, -1.0}); err != nil {
		t.Fatal(err)
	}
	if cmd, ok := w.wires["55"].find("onPetArenaSysMsg"); !ok || len(cmd.args) != 2 || cmd.args[1] != int64(0) {
		t.Fatalf("onPetArenaSysMsg = %v", cmd.args)
	}
	if cmd, ok := w.wires["55"].find("refreshPetArenaActInfo"); !ok || (len(cmd.args[0].(map[string]interface{})) > 0) != eventRunning() {
		t.Fatalf("refreshPetArenaActInfo = %v", cmd.args)
	}
	_, _ = w.handler.PetFightResultActivity(hero, []interface{}{formationArg()})
	if _, ok := w.wires["55"].find("onSubPetConf"); !ok || w.repo.configs["farm"] == nil {
		t.Fatal("event panel must store the farm formation")
	}
}
