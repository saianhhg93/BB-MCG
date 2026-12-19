// FIX_32 tests verifying Sứ Giả Đôi Cánh (NPC 1571) menu and all 4 options on Flash and H5.
package npc

import (
	"context"
	"sync"
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type npcFix32Cmd struct {
	method string
	args   []interface{}
}

type npcFix32Transport struct {
	mu   sync.Mutex
	cmds []npcFix32Cmd
}

func (t *npcFix32Transport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.cmds = append(t.cmds, npcFix32Cmd{method: m, args: a})
	return nil
}
func (t *npcFix32Transport) WriteCommandSync(_ context.Context, m string, a []interface{}) error {
	return t.WriteCommand(context.Background(), m, a)
}
func (t *npcFix32Transport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *npcFix32Transport) WriteError(context.Context, int64, error) error       { return nil }
func (t *npcFix32Transport) Kind() string                                        { return "mock" }
func (t *npcFix32Transport) Close() error                                        { return nil }
func (t *npcFix32Transport) find(m string) (npcFix32Cmd, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for i := len(t.cmds) - 1; i >= 0; i-- {
		if t.cmds[i].method == m {
			return t.cmds[i], true
		}
	}
	return npcFix32Cmd{}, false
}

func TestFIX32_WingEnvoyMenuAndActionsFlashAndH5(t *testing.T) {
	for _, ws := range []bool{false, true} {
		tr := &npcFix32Transport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		if ws {
			conn.SetProtocol("ws")
		}
		conn.SetTransport(tr)
		conn.SetCharacter("10")
		conn.SetSceneInfo(30, 10)
		h := &Handler{logger: zap.NewNop()}
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "10", Connection: conn}

		if _, err := h.ClickNpc(ctx, []interface{}{float64(wingEnvoyNPCID)}); err != nil {
			t.Fatalf("ws=%v ClickNpc(1571) err=%v", ws, err)
		}
		cmd, ok := tr.find("onList")
		if !ok || len(cmd.args) < 4 {
			t.Fatalf("ws=%v expected onList with 4 options, got %+v", ws, cmd)
		}
		opts, ok := cmd.args[3].([]map[string]interface{})
		if !ok || len(opts) != 4 {
			t.Fatalf("ws=%v expected 4 wing envoy options, got %#v", ws, cmd.args[3])
		}

		if _, err := h.NpcScript(ctx, []interface{}{"wing_craft_panel"}); err != nil {
			t.Fatalf("ws=%v wing_craft_panel err=%v", ws, err)
		}
		if _, ok := tr.find("showWingFunc"); !ok {
			t.Fatalf("ws=%v expected showWingFunc callback", ws)
		}

		if _, err := h.NpcScript(ctx, []interface{}{"wing_open_shop"}); err != nil {
			t.Fatalf("ws=%v wing_open_shop err=%v", ws, err)
		}
		if shopCmd, ok := tr.find("onOpenShop"); !ok || shopCmd.args[0] != wingEnvoyShopID {
			t.Fatalf("ws=%v expected onOpenShop(%d), got %+v", ws, wingEnvoyShopID, shopCmd)
		}

		if _, err := h.NpcScript(ctx, []interface{}{"wing_exchange_light_bag"}); err != nil {
			t.Fatalf("ws=%v wing_exchange_light_bag err=%v", ws, err)
		}
		if _, ok := tr.find("onNpcMsg"); !ok {
			t.Fatalf("ws=%v expected onNpcMsg feedback when itemService is nil", ws)
		}

		if _, err := h.NpcScript(ctx, []interface{}{"wing_info"}); err != nil {
			t.Fatalf("ws=%v wing_info err=%v", ws, err)
		}
		infoCmd, ok := tr.find("onList")
		if !ok || len(infoCmd.args) < 4 {
			t.Fatalf("ws=%v expected wing_info onList", ws)
		}
	}
}
