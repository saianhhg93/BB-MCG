// Unit tests for scene flying synchronization RPCs (fixFlyState, updateTeamFlyState).
package scene

import (
	"context"
	"testing"

	infrartmp "mcgame-server/internal/infrastructure/rtmp"
)

func TestFixFlyStateAndUpdateTeamFlyState(t *testing.T) {
	h, conn, _ := createTestSceneHandler(t, 1, 1)
	conn.SetCharacter("1")
	conn.SetSceneInfo(1, 1)
	ctx := &infrartmp.RPCContext{Context: context.Background(), CharacterID: "1", Connection: conn, ConnID: 1}

	if res, err := h.FixFlyState(ctx, nil); err != nil || res != nil {
		t.Fatalf("FixFlyState unexpected result: res=%v err=%v", res, err)
	}
	if res, err := h.UpdateTeamFlyState(ctx, nil); err != nil || res != nil {
		t.Fatalf("UpdateTeamFlyState unexpected result: res=%v err=%v", res, err)
	}
}
