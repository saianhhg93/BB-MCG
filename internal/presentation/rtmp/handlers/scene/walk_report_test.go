// Unit tests verifying periodic walk report RPC handler (udcw) and SceneChange gate fallback.
package scene

import (
	"context"
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func TestUpdatePositionWalkUDCW(t *testing.T) {
	h, conn, _ := createTestSceneHandler(t, 3, 3)
	d := infrartmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)

	conn.SetCharacter("1")
	conn.SetSceneInfo(3, 1)

	res, err := d.Dispatch(conn, "udcw", []interface{}{float64(766), float64(1074), float64(766), float64(1074), float64(6)})
	if err != nil {
		t.Fatalf("Dispatch(udcw) unexpected error: %v", err)
	}
	if res != nil {
		t.Fatalf("Dispatch(udcw) expected nil result, got %#v", res)
	}

	char, err := h.charService.GetByID(context.Background(), 1)
	if err != nil || char == nil {
		t.Fatalf("GetByID failed: %v", err)
	}
	if char.PosX != 766 || char.PosY != 1074 || char.Direction != 6 {
		t.Fatalf("expected pos (766,1074,6), got (%d,%d,%d)", char.PosX, char.PosY, char.Direction)
	}
}

func TestSceneChangeFallbackGate757AndStringGateID(t *testing.T) {
	h, conn, _ := createTestSceneHandler(t, 3, 1)
	h.sceneManager = infrartmp.NewSceneManager()

	rawMap1 := mustJSON(t, models.MapTemplate{ID: 1, Name: "Xuất Vân Thôn", SafeX: 1000, SafeY: 1000, Width: 2000, Height: 1500})
	rawMap3 := mustJSON(t, models.MapTemplate{ID: 3, Name: "Vân Đài", SafeX: 1000, SafeY: 1000, Width: 2500, Height: 1800})
	if err := h.gameData.GetCache().LoadTable(models.TableMap, []json.RawMessage{rawMap1, rawMap3}); err != nil {
		t.Fatalf("load maps: %v", err)
	}
	rawGate757 := mustJSON(t, models.SceneitemInstanceTemplate{ID: 757, Name: "Xuất Vân Thôn", PosMapID: 3, From: 0, PosX: 53, PosY: 1094, Tid: 38})
	if err := h.gameData.GetCache().LoadTable(models.TableSceneitemInstance, []json.RawMessage{rawGate757}); err != nil {
		t.Fatalf("load sceneitem: %v", err)
	}

	d := infrartmp.NewRPCDispatcher(zap.NewNop())
	h.RegisterHandlers(d)
	conn.SetCharacter("1")
	conn.SetSceneInfo(3, 1)

	if res, err := d.Dispatch(conn, "sceneChange", []interface{}{float64(757)}); err != nil || res != nil {
		t.Fatalf("Dispatch(sceneChange, 757) failed: res=%v err=%v", res, err)
	}
	if mapID, _ := conn.GetSceneInfo(); mapID != 1 {
		t.Fatalf("expected connection scene map 1 after float64(757), got %d", mapID)
	}

	conn.SetSceneInfo(3, 1)
	if res, err := d.Dispatch(conn, "sceneChange", []interface{}{"757"}); err != nil || res != nil {
		t.Fatalf("Dispatch(sceneChange, '757') failed: res=%v err=%v", res, err)
	}
	if mapID, _ := conn.GetSceneInfo(); mapID != 1 {
		t.Fatalf("expected connection scene map 1 after '757', got %d", mapID)
	}
}
