package scene

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestFIX66D4_GetTeleportDestinationFromMap(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	g1, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: 100, PosMapID: 1, From: 101, PosX: 10, PosY: 20})
	g2, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: 101, PosMapID: 2, From: 100, PosX: 30, PosY: 40})
	gClosed, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: 102, PosMapID: 1, From: 103, PosX: 50, PosY: 60})
	gClosedDest, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: 103, PosMapID: 515, From: 102, PosX: 70, PosY: 80})
	if err := gd.GetCache().LoadTable(models.TableSceneitemInstance, []json.RawMessage{g1, g2, gClosed, gClosedDest}); err != nil {
		t.Fatalf("load sceneitems: %v", err)
	}
	svc := NewService(nil, nil, nil, nil, zap.NewNop())
	svc.SetGameDataManager(gd)

	if dest, _ := svc.GetTeleportDestinationFromMap(100, 9); dest != nil {
		t.Fatalf("portal from map 1 used on map 9 must be rejected, got %#v", dest)
	}
	if dest, _ := svc.GetTeleportDestinationFromMap(100, 1); dest == nil || dest.MapID != 2 {
		t.Fatalf("valid portal on map 1 must resolve to map 2, got %#v", dest)
	}
	if dest, _ := svc.GetTeleportDestinationFromMap(102, 1); dest != nil {
		t.Fatalf("portal to closed empty map 515 must be rejected, got %#v", dest)
	}
}
