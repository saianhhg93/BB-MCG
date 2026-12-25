// FIX_57 regression tests on Flash and H5 with the client's own price table: an upgrade spends costNum Bí Ngân and
// costSil Ngân Phiếu, pushes both totals, opens the rune holes of its level, and a refusal explains itself.
package dress

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"os"
	"testing"

	appdress "mcgame-server/internal/application/dress"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fix57Call struct {
	method string
	args   []interface{}
}

type fix57Wire struct {
	fix49Wire
	sent []fix57Call
}

func (w *fix57Wire) WriteCommand(_ context.Context, method string, args []interface{}) error {
	w.sent = append(w.sent, fix57Call{method, args})
	return nil
}

func (w *fix57Wire) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return w.WriteCommand(ctx, method, args)
}

type fix57Holes map[int]*models.DecoHoleTemplate

func (h fix57Holes) GetDecoHole(id int) *models.DecoHoleTemplate { return h[id] }

func loadFix57Holes(t *testing.T) fix57Holes {
	t.Helper()
	raw, err := os.ReadFile("../../../../../frontend/h5/data/deco_hole.xml")
	if err != nil {
		t.Skipf("client data not present: %v", err)
	}
	var table struct {
		Rows []struct {
			ID      int64   `xml:"id,attr"`
			Level   float64 `xml:"level,attr"`
			NextID  float64 `xml:"nextId,attr"`
			CostNum float64 `xml:"costNum,attr"`
			CostSil float64 `xml:"costSil,attr"`
		} `xml:"r"`
	}
	if err := xml.Unmarshal(raw, &table); err != nil {
		t.Fatal(err)
	}
	holes := fix57Holes{}
	for _, r := range table.Rows {
		holes[int(r.ID)] = &models.DecoHoleTemplate{ID: r.ID, Level: r.Level, NextID: r.NextID, CostNum: r.CostNum, CostSil: r.CostSil, Rate: 100}
	}
	return holes
}

func TestFix57_UpgradeSpendsBothCurrenciesAndOpensHoles(t *testing.T) {
	holes := loadFix57Holes(t)
	for _, kind := range []string{"rtmp", "ws"} {
		char := &domainchar.Character{ID: 10, DecoSilver: 175, MoneyBind: 7_500_000}
		repo := &decoEquipMemRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
		h := NewHandler(nil, nil, nil, rtmp.NewSceneManager(), zap.NewNop())
		svc := appdress.NewDecoHoleService(repo, fix49Chars{char}, holes, zap.NewNop())
		h.SetDecoHoleService(svc)
		dispatcher := rtmp.NewRPCDispatcher(zap.NewNop())
		h.RegisterHandlers(dispatcher)
		wire := &fix57Wire{fix49Wire: fix49Wire{kind: kind}}
		upgrade := func() (interface{}, error) {
			conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
			conn.SetProtocol(kind)
			conn.SetTransport(wire)
			conn.SetCharacter("10")
			return dispatcher.Dispatch(conn, "addDecoHoleLevel", []interface{}{float64(1)})
		}

		if _, _, err := svc.SetRuneSlot(context.Background(), 10, 1, 0, 21); err == nil {
			t.Fatal("a rune went into a closed hole")
		}
		money := []int64{7_000_000, 6_000_000, 4_500_000, 2_500_000, 0}
		for level := 1; level <= 5; level++ {
			wire.sent = nil
			reply, err := upgrade()
			if err != nil {
				t.Fatal(err)
			}
			if char.DecoSilver != 175-35*level || char.MoneyBind != money[level-1] {
				t.Fatalf("%s level %d: silver %d money %d", kind, level, char.DecoSilver, char.MoneyBind)
			}
			totals := map[interface{}]interface{}{}
			for _, call := range wire.sent {
				if call.method == "onAddMoney" {
					totals[call.args[1]] = call.args[3]
				}
			}
			if totals["decoSilver"] != float64(char.DecoSilver) || totals["moneyBind"] != float64(char.MoneyBind) {
				t.Fatalf("%s level %d: pushed %v", kind, level, totals)
			}
			row := reply.(map[string]interface{})["1"].(map[string]interface{})
			var flag struct{ R []int }
			if err := json.Unmarshal([]byte(row["activeFlag"].(string)), &flag); err != nil {
				t.Fatal(err)
			}
			open := 0
			if level == 5 {
				open = 1
			}
			if len(flag.R) != 16 || flag.R[0] != open || flag.R[1] != open || flag.R[2] != 0 {
				t.Fatalf("%s level %d: holes %v", kind, level, flag.R)
			}
		}

		wire.sent = nil
		reply, _ := upgrade()
		if reply == nil || len(wire.sent) != 1 || wire.sent[0].method != "onSystemMidMsgOrNote" {
			t.Fatalf("%s refusal: reply %v sent %v", kind, reply, wire.sent)
		}
		if _, old, err := svc.SetRuneSlot(context.Background(), 10, 1, 0, 21); err != nil || old != 0 {
			t.Fatalf("open hole: old %d err %v", old, err)
		}
		if _, old, err := svc.SetRuneSlot(context.Background(), 10, 1, 0, 61); err != nil || old != 21 {
			t.Fatalf("swap: old %d err %v", old, err)
		}
	}
}
