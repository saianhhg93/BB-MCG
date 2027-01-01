// Thú Vương requests: every answer is the panel plus a note, survives AMF0, and no callback the shipped clients lack is pushed.
package petarena

import (
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestKingRequestsFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		w := newArenaWorld()
		w.handler.arenaService.OpenKingEarly()
		dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
		w.handler.RegisterHandlers(dispatcher)
		for _, char := range []*domainchar.Character{w.chars[55], w.chars[66]} {
			char.Level, char.GoldBind = 100, 300
		}
		call := func(id, rpc string, args ...interface{}) map[string]interface{} {
			t.Helper()
			reply, err := dispatcher.Dispatch(w.login(id, ws).Connection, rpc, args)
			view, ok := reply.(map[string]interface{})
			if err != nil || !ok {
				t.Fatalf("%s: %v %v", rpc, reply, err)
			}
			assertAMF0(t, rpc, view)
			return view
		}
		team := map[string]interface{}{"0": "9007199254740993", "9": float64(12)}
		if view := call("55", "petArenaKingTicket", team); view["note"] != "Hãy mua vé vào trước!" {
			t.Fatalf("note %v", view["note"])
		}
		for _, id := range []string{"55", "66"} {
			if view := call(id, "payKingTicket"); view["paid"] != true {
				t.Fatalf("ticket %v", view)
			}
			if view := call(id, "petArenaKingTicket", team); view["placed"] != true {
				t.Fatalf("team %v", view)
			}
		}
		if rows := call("66", "getPetArenaKingData")["rows"].([]interface{}); len(rows) != 2 {
			t.Fatalf("rows %v", rows)
		}
		if conf := call("55", "getPetArenaKingConf"); len(conf["pets"].([]interface{})) != 1 || len(conf["seats"].(map[string]interface{})) != 2 {
			t.Fatalf("conf %v", conf)
		}
		call("66", "petArenaKingFight", "55")
		call("66", "addPetFightNumKing", 20.0)
		call("66", "clearKingArenaCD")
		call("66", "getPetRankAwardKing")
		for id, wire := range w.wires {
			for _, method := range wire.methods() {
				if method != "onUPP" && method != "onAddMoney" {
					t.Errorf("ws=%v %s got %s", ws, id, method)
				}
			}
		}
	}
}
