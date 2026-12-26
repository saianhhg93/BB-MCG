package npc

import (
	"context"
	"testing"

	"go.uber.org/zap"
	"mcgame-server/internal/infrastructure/rtmp"
)

func TestFIX66D5_ClosedEmptyMapDoorsBlocked(t *testing.T) {
	for _, fn := range []string{
		"chu_ma_dien_enter_100",
		"hmt_challenge_start_200",
		"hmt_tele_515_200",
		"hmt_reset_confirm_200",
		"park_enter_421",
		"park_status_421",
	} {
		tr := &mockNPCTransport{}
		conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
		conn.SetSceneInfo(9, 1)
		conn.SetTransport(tr)
		ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}
		h := &Handler{logger: zap.NewNop()}
		_, err := h.NpcScript(ctx, []interface{}{fn})
		if err != nil {
			t.Fatalf("%s returned error: %v", fn, err)
		}
		if tr.hasCmd("onSceneEnter") {
			t.Fatalf("%s must not teleport to closed map", fn)
		}
		if !tr.hasMsg("Tính năng này chưa mở.") {
			t.Fatalf("%s must send Tính năng này chưa mở.", fn)
		}
	}

	tr := &mockNPCTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetSceneInfo(9, 1)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}
	h := &Handler{logger: zap.NewNop()}
	for _, target := range []int{515, 578, 2005} {
		spec := &classicInstanceSpec{Key: "closed", Name: "Closed", MinLevel: 1, TicketID: 2246, TargetMap: target}
		if err := h.enterClassicInstance(ctx, 1, 199, spec); err != nil {
			t.Fatalf("enterClassicInstance(%d) err=%v", target, err)
		}
		if tr.hasCmd("onSceneEnter") {
			t.Fatalf("enterClassicInstance(%d) must not teleport", target)
		}
	}
}

type mockNPCTransport struct {
	cmds []string
	msgs []string
}

func (m *mockNPCTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	m.cmds = append(m.cmds, method)
	if method == "onNpcMsg" && len(args) >= 2 {
		if s, ok := args[1].(string); ok {
			m.msgs = append(m.msgs, s)
		}
	}
	return nil
}
func (m *mockNPCTransport) WriteCommandSync(_ context.Context, method string, args []interface{}) error {
	return m.WriteCommand(context.Background(), method, args)
}
func (m *mockNPCTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (m *mockNPCTransport) WriteError(context.Context, int64, error) error        { return nil }
func (m *mockNPCTransport) Kind() string                                          { return "mock" }
func (m *mockNPCTransport) Close() error                                          { return nil }
func (m *mockNPCTransport) hasCmd(method string) bool {
	for _, c := range m.cmds {
		if c == method {
			return true
		}
	}
	return false
}
func (m *mockNPCTransport) hasMsg(want string) bool {
	for _, s := range m.msgs {
		if s == want {
			return true
		}
	}
	return false
}
