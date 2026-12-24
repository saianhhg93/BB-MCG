// FIX_49 regression test: the Chân Hồn pet form a player picks is told to the others on the map too.
package prs

import (
	"context"
	"testing"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type fix49Scene struct {
	calls []string
	args  []interface{}
}

func (s *fix49Scene) BroadcastToScene(_, _ int, _ uint32, method string, args ...interface{}) {
	s.calls, s.args = append(s.calls, method), args
}

func TestFix49_PetFormIsAnnouncedToTheMap(t *testing.T) {
	scene, wire := &fix49Scene{}, &prsCaptureTransport{}
	h := NewHandler(nil, zap.NewNop())
	h.SetSceneBroadcaster(scene)
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(wire)
	ctx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, ConnID: 1}

	h.announceForm(ctx, 10, 8001)
	if wire.count("onReplacePRSShow") != 1 || len(scene.calls) != 0 {
		t.Fatalf("outside a map: self %d, map %v", wire.count("onReplacePRSShow"), scene.calls)
	}
	conn.SetSceneInfo(5, 10)
	h.announceForm(ctx, 10, 8001)
	if len(scene.calls) != 1 || scene.calls[0] != "onReplacePRSShow" {
		t.Fatalf("map got %v", scene.calls)
	}
	if payload := scene.args[0].(map[string]interface{}); payload["cid"] != int64(10) || payload["prsUseId"] != 8001 {
		t.Fatalf("payload %v", payload)
	}
}
