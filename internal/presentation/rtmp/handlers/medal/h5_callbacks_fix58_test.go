// Regression tests verifying FIX_58 H5 WebSocket onUpMedal/onBreakMedal callbacks and RTMP parity.
package medal

import (
	"context"
	"encoding/json"
	"testing"

	appmedal "mcgame-server/internal/application/medal"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (t *medalCaptureTransport) commandsByMethod(method string) []medalCapturedCmd {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []medalCapturedCmd
	for _, c := range t.cmds {
		if c.method == method {
			out = append(out, c)
		}
	}
	return out
}

func (t *medalCaptureTransport) reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = nil
}

func setupFix58MedalHandler(t *testing.T, protocol string, exp int, bag map[string]interface{}) (*Handler, *rtmp.RPCContext, *medalCaptureTransport) {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	rows := []json.RawMessage{
		json.RawMessage(`{"id":100,"basic_tid":100,"level":1,"up_exp":10,"exp":5,"q":1,"prop_type":1,"prop_val":500}`),
		json.RawMessage(`{"id":101,"basic_tid":100,"level":2,"up_exp":20,"exp":10,"q":1,"prop_type":1,"prop_val":1000}`),
		json.RawMessage(`{"id":200,"basic_tid":200,"level":1,"up_exp":50,"exp":25,"q":4,"prop_type":1,"prop_val":2000}`),
	}
	if err := mgr.GetCache().LoadTable("TBL_MEDAL", rows); err != nil {
		t.Fatalf("LoadTable TBL_MEDAL: %v", err)
	}
	featRepo := &medalFeatureRepo{states: map[string]*domainfeature.CharacterFeatureState{
		domainfeature.FeatureMedal: {
			CharacterID: 902,
			FeatureKey:  domainfeature.FeatureMedal,
			State: map[string]interface{}{
				"exp": exp,
				"bag": bag,
			},
		},
	}}
	svc := appmedal.NewService(featRepo, mgr, zap.NewNop())
	h := NewHandler(svc, zap.NewNop())
	tr := &medalCaptureTransport{}
	conn := rtmp.NewConnection(2, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetProtocol(protocol)
	conn.SetCharacter("902")
	ctx := &rtmp.RPCContext{
		ConnID:      2,
		CharacterID: "902",
		Context:     context.Background(),
		Connection:  conn,
	}
	return h, ctx, tr
}

func TestMedalCallbacks_FIX58_WSAndRTMP(t *testing.T) {
	t.Run("upMedal success pushes onUpMedal on WS and not on RTMP", func(t *testing.T) {
		for _, proto := range []string{"ws", "rtmp"} {
			bag := map[string]interface{}{
				"1": map[string]interface{}{"i": 1, "t": 100, "n": 1},
			}
			h, ctx, tr := setupFix58MedalHandler(t, proto, 50, bag)
			res, err := h.UpMedal(ctx, []interface{}{float64(1)})
			if err != nil {
				t.Fatalf("[%s] UpMedal err=%v", proto, err)
			}
			wire, ok := res.(map[string]interface{})
			if !ok {
				t.Fatalf("[%s] UpMedal result=%#v, want map", proto, res)
			}
			if wire["medalExp"] != 40 {
				t.Fatalf("[%s] result medalExp=%v, want 40", proto, wire["medalExp"])
			}
			if _, hasBA := wire["ba"]; !hasBA {
				t.Fatalf("[%s] result missing ba: %#v", proto, wire)
			}
			pushes := tr.commandsByMethod("onUpMedal")
			if proto == "ws" {
				if len(pushes) != 1 {
					t.Fatalf("[ws] onUpMedal count=%d, want 1", len(pushes))
				}
				payload, ok := pushes[0].args[0].(map[string]interface{})
				if !ok || payload["medalExp"] != 40 {
					t.Fatalf("[ws] onUpMedal payload=%#v, want medalExp=40", pushes[0].args)
				}
				if _, hasBA := payload["ba"]; !hasBA {
					t.Fatalf("[ws] onUpMedal payload missing ba: %#v", payload)
				}
			} else if len(pushes) != 0 {
				t.Fatalf("[rtmp] expected 0 onUpMedal pushes, got %d", len(pushes))
			}
		}
	})

	t.Run("breakMedal success pushes onBreakMedal on WS and still returns result", func(t *testing.T) {
		for _, proto := range []string{"ws", "rtmp"} {
			bag := map[string]interface{}{
				"1": map[string]interface{}{"i": 1, "t": 100, "n": 2},
			}
			h, ctx, tr := setupFix58MedalHandler(t, proto, 50, bag)
			res, err := h.BreakMedal(ctx, []interface{}{float64(1), float64(1), float64(1)})
			if err != nil {
				t.Fatalf("[%s] BreakMedal err=%v", proto, err)
			}
			wire, ok := res.(map[string]interface{})
			if !ok {
				t.Fatalf("[%s] BreakMedal result=%#v, want map", proto, res)
			}
			if wire["medalExp"] != 55 {
				t.Fatalf("[%s] result medalExp=%v, want 55", proto, wire["medalExp"])
			}
			pushes := tr.commandsByMethod("onBreakMedal")
			if proto == "ws" {
				if len(pushes) != 1 {
					t.Fatalf("[ws] onBreakMedal count=%d, want 1", len(pushes))
				}
				payload, ok := pushes[0].args[0].(map[string]interface{})
				if !ok || payload["medalExp"] != 55 {
					t.Fatalf("[ws] onBreakMedal payload=%#v, want medalExp=55", pushes[0].args)
				}
			} else if len(pushes) != 0 {
				t.Fatalf("[rtmp] expected 0 onBreakMedal pushes, got %d", len(pushes))
			}
		}
	})

	t.Run("breakMedal rare protected returns ban with no callback", func(t *testing.T) {
		for _, proto := range []string{"ws", "rtmp"} {
			bag := map[string]interface{}{
				"1": map[string]interface{}{"i": 1, "t": 200, "n": 1},
			}
			h, ctx, tr := setupFix58MedalHandler(t, proto, 50, bag)
			res, err := h.BreakMedal(ctx, []interface{}{float64(1), float64(1), float64(1)})
			if err != nil {
				t.Fatalf("[%s] BreakMedal err=%v", proto, err)
			}
			if res != "ban" {
				t.Fatalf("[%s] BreakMedal result=%#v, want \"ban\"", proto, res)
			}
			if len(tr.commandsByMethod("onBreakMedal")) != 0 {
				t.Fatalf("[%s] expected 0 onBreakMedal pushes on rare protected", proto)
			}
		}
	})

	t.Run("errors push no callbacks", func(t *testing.T) {
		for _, proto := range []string{"ws", "rtmp"} {
			bag := map[string]interface{}{
				"1": map[string]interface{}{"i": 1, "t": 100, "n": 1},
			}
			h, ctx, tr := setupFix58MedalHandler(t, proto, 0, bag)
			if res, err := h.UpMedal(ctx, []interface{}{float64(1)}); err != nil || res != nil {
				t.Fatalf("[%s] insufficient exp UpMedal=(%#v, %v), want (nil, nil)", proto, res, err)
			}
			if res, err := h.UpMedal(ctx, []interface{}{float64(9)}); err != nil || res != nil {
				t.Fatalf("[%s] empty slot UpMedal=(%#v, %v), want (nil, nil)", proto, res, err)
			}
			if res, err := h.BreakMedal(ctx, []interface{}{float64(9), float64(1), float64(1)}); err != nil || res != nil {
				t.Fatalf("[%s] empty slot BreakMedal=(%#v, %v), want (nil, nil)", proto, res, err)
			}
			if len(tr.commandsByMethod("onUpMedal")) != 0 || len(tr.commandsByMethod("onBreakMedal")) != 0 {
				t.Fatalf("[%s] expected no callbacks on errors, got %+v", proto, tr.cmds)
			}
			tr.reset()
		}
	})
}
