// Unit tests for fallback teleport destination resolution when sceneitem From is missing.
package scene

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestGetTeleportDestinationFallbackAndFromPreserved(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())

	rawMap1, _ := json.Marshal(models.MapTemplate{ID: 1, Name: "Xuất Vân Thôn", SafeX: 1000, SafeY: 1000, Width: 2000, Height: 1500})
	rawMap3, _ := json.Marshal(models.MapTemplate{ID: 3, Name: "Vân Đài", SafeX: 1000, SafeY: 1000, Width: 2500, Height: 1800})
	rawMap4, _ := json.Marshal(models.MapTemplate{ID: 4, Name: "Thiện Tĩnh Địa", SafeX: 600, SafeY: 600, Width: 2000, Height: 1500})
	if err := gd.GetCache().LoadTable(models.TableMap, []json.RawMessage{rawMap1, rawMap3, rawMap4}); err != nil {
		t.Fatalf("load maps: %v", err)
	}

	rawGate757, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: 757, Name: "Xuất Vân Thôn", PosMapID: 3, From: 0, PosX: 53, PosY: 1094, Tid: 38})
	rawGate758, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: 758, Name: "Thiện Tĩnh Địa", PosMapID: 3, From: 812, PosX: 2042, PosY: 95, Tid: 38})
	rawGate812, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: 812, Name: "Vân Đài", PosMapID: 4, From: 758, PosX: 300, PosY: 400, Tid: 38})
	if err := gd.GetCache().LoadTable(models.TableSceneitemInstance, []json.RawMessage{rawGate757, rawGate758, rawGate812}); err != nil {
		t.Fatalf("load sceneitems: %v", err)
	}

	svc := NewService(nil, nil, nil, nil, zap.NewNop())
	svc.SetGameDataManager(gd)

	dest757, err := svc.GetTeleportDestination(757)
	if err != nil || dest757 == nil {
		t.Fatalf("GetTeleportDestination(757) expected destination, got (%#v, %v)", dest757, err)
	}
	if dest757.MapID != 1 || dest757.X != 1000 || dest757.Y != 1000 {
		t.Fatalf("GetTeleportDestination(757) unexpected dest: %#v", dest757)
	}

	dest758, err := svc.GetTeleportDestination(758)
	if err != nil || dest758 == nil {
		t.Fatalf("GetTeleportDestination(758) expected destination, got (%#v, %v)", dest758, err)
	}
	if dest758.MapID != 4 || dest758.X != 400 || dest758.Y != 500 {
		t.Fatalf("GetTeleportDestination(758) expected gate 812 (+100), got %#v", dest758)
	}
}
