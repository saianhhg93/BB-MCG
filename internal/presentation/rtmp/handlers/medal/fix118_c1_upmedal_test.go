// FIX_118 Track C1 (R1) handler tests for single-medal upMedal RTMP result and WS onUpMedal payload.
package medal

import (
	"context"
	"strconv"
	"testing"

	appmedal "mcgame-server/internal/application/medal"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func makeUpMedalProtoHandler(t *testing.T, protocol string, exp int, bag map[string]interface{}) (*Handler, *rtmp.RPCContext, *medalCaptureTransport) {
	t.Helper()
	mgr := loadRealMedalMgrForHandler(t)
	repo := &medalFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeatureMedal: {
			CharacterID: 901,
			FeatureKey:  domainfeature.FeatureMedal,
			State: map[string]interface{}{
				"exp": exp,
				"bag": bag,
			},
		},
	}}
	svc := appmedal.NewService(repo, mgr, zap.NewNop())
	svc.SetCharacterReader(c3CharReader{level: 150})
	h := NewHandler(svc, zap.NewNop())
	tr := &medalCaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol(protocol)
	conn.SetCharacter("901")
	ctx := &rtmp.RPCContext{ConnID: 1, CharacterID: "901", Context: context.Background(), Connection: conn}
	return h, ctx, tr
}

func assertUpWireEntry(t *testing.T, ba map[string]interface{}, slot string, wantT, wantN int) {
	t.Helper()
	raw, ok := ba[slot].(map[string]interface{})
	if !ok {
		t.Fatalf("ba missing slot %s: %#v", slot, ba)
	}
	if raw["t"] != wantT || raw["n"] != wantN {
		t.Fatalf("ba[%s] = %#v, want t=%d n=%d", slot, raw, wantT, wantN)
	}
}

func TestFix118C1_Red_UpMedalStackAndBagFullWireRTMPAndWS(t *testing.T) {
	for _, proto := range []string{"rtmp", "ws"} {
		t.Run(proto+"_stack10", func(t *testing.T) {
			bag := map[string]interface{}{
				"1": map[string]interface{}{"i": 1, "t": 155, "n": 10},
			}
			h, ctx, tr := makeUpMedalProtoHandler(t, proto, 500, bag)
			res, err := h.UpMedal(ctx, []interface{}{float64(1)})
			if err != nil {
				t.Fatalf("UpMedal err: %v", err)
			}
			wire, ok := res.(map[string]interface{})
			if !ok {
				t.Fatalf("UpMedal wire = %#v, want map", res)
			}
			if _, hasDel := wire["del"]; hasDel {
				t.Fatalf("stack10 wire must not set del: %#v", wire)
			}
			ba, _ := wire["ba"].(map[string]interface{})
			assertUpWireEntry(t, ba, "1", 155, 9)
			assertUpWireEntry(t, ba, "2", 156, 1)

			pushes := tr.commandsByMethod("onUpMedal")
			if proto == "ws" {
				if len(pushes) != 1 {
					t.Fatalf("ws expected 1 onUpMedal, got %d", len(pushes))
				}
				pWire := pushes[0].args[0].(map[string]interface{})
				pBA := pWire["ba"].(map[string]interface{})
				assertUpWireEntry(t, pBA, "1", 155, 9)
				assertUpWireEntry(t, pBA, "2", 156, 1)
			} else if len(pushes) != 0 {
				t.Fatalf("rtmp expected 0 onUpMedal, got %d", len(pushes))
			}
		})

		t.Run(proto+"_single_merge_with_del", func(t *testing.T) {
			bag := map[string]interface{}{
				"2": map[string]interface{}{"i": 2, "t": 155, "n": 1},
				"4": map[string]interface{}{"i": 4, "t": 156, "n": 2},
			}
			h, ctx, tr := makeUpMedalProtoHandler(t, proto, 500, bag)
			res, err := h.UpMedal(ctx, []interface{}{float64(2)})
			if err != nil {
				t.Fatalf("UpMedal err: %v", err)
			}
			wire := res.(map[string]interface{})
			if wire["del"] != 2 {
				t.Fatalf("single merge wire del=%v, want 2", wire["del"])
			}
			ba := wire["ba"].(map[string]interface{})
			if len(ba) != 1 {
				t.Fatalf("single merge ba=%#v, want only slot 4", ba)
			}
			assertUpWireEntry(t, ba, "4", 156, 3)

			pushes := tr.commandsByMethod("onUpMedal")
			if proto == "ws" {
				if len(pushes) != 1 {
					t.Fatalf("ws expected 1 onUpMedal, got %d", len(pushes))
				}
				pWire := pushes[0].args[0].(map[string]interface{})
				if pWire["del"] != 2 {
					t.Fatalf("ws onUpMedal del=%v, want 2", pWire["del"])
				}
				assertUpWireEntry(t, pWire["ba"].(map[string]interface{}), "4", 156, 3)
			} else if len(pushes) != 0 {
				t.Fatalf("rtmp expected 0 onUpMedal, got %d", len(pushes))
			}
		})

		t.Run(proto+"_bag_full_sends_notice", func(t *testing.T) {
			bag := map[string]interface{}{}
			for s := 1; s <= 600; s++ {
				bag[strconv.Itoa(s)] = map[string]interface{}{"i": s, "t": 12, "n": 1}
			}
			bag["1"] = map[string]interface{}{"i": 1, "t": 155, "n": 2}
			h, ctx, tr := makeUpMedalProtoHandler(t, proto, 500, bag)
			res, err := h.UpMedal(ctx, []interface{}{float64(1)})
			if err != nil || res != nil {
				t.Fatalf("bag full UpMedal = (%#v, %v), want (nil, nil)", res, err)
			}
			if len(tr.commandsByMethod("onUpMedal")) != 0 {
				t.Fatalf("bag full must not push onUpMedal")
			}
			notes := tr.commandsByMethod("onSystemMidMsgOrNote")
			if len(notes) != 1 || notes[0].args[0] != "Túi Ấn Chương đã đầy" {
				t.Fatalf("bag full notes = %+v, want 'Túi Ấn Chương đã đầy'", notes)
			}
		})
	}
}
