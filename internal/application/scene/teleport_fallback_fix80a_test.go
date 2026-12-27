// FIX_80A Part C RED/GREEN test: all 16 Floor 3 elemental portals resolve to paired gate (PosX+100, PosY+100).
package scene

import (
	"encoding/json"
	"testing"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestElementalPortals_PairDestinations(t *testing.T) {
	gd := gamedata.NewManager(nil, zap.NewNop())
	rawMap502, _ := json.Marshal(models.MapTemplate{ID: 502, Name: "Tầng 3 Kho Báu Đại Mạc", SafeX: 3864, SafeY: 326, Width: 5000, Height: 4500})
	if err := gd.GetCache().LoadTable(models.TableMap, []json.RawMessage{rawMap502}); err != nil {
		t.Fatalf("load map: %v", err)
	}
	pairs := [][2]int{
		{1427, 1428}, {1429, 1430}, {1431, 1432}, {1433, 1434},
		{1435, 1436}, {1437, 1438}, {1439, 1440}, {1441, 1442},
	}
	raws := make([]json.RawMessage, 0, 16)
	coords := map[int][2]int{}
	for i, p := range pairs {
		xA, yA := 100+i*100, 200+i*100
		xB, yB := 1500+i*100, 1600+i*100
		coords[p[0]] = [2]int{xA, yA}
		coords[p[1]] = [2]int{xB, yB}
		rA, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: int64(p[0]), Name: "PairA", PosMapID: 502, PosX: float64(xA), PosY: float64(yA), From: 0})
		rB, _ := json.Marshal(models.SceneitemInstanceTemplate{ID: int64(p[1]), Name: "PairB", PosMapID: 502, PosX: float64(xB), PosY: float64(yB), From: 0})
		raws = append(raws, rA, rB)
	}
	if err := gd.GetCache().LoadTable(models.TableSceneitemInstance, raws); err != nil {
		t.Fatalf("load sceneitems: %v", err)
	}

	svc := NewService(nil, nil, nil, nil, zap.NewNop())
	svc.SetGameDataManager(gd)

	for _, p := range pairs {
		for _, edge := range [][2]int{{p[0], p[1]}, {p[1], p[0]}} {
			dest, err := svc.GetTeleportDestination(edge[0])
			if err != nil || dest == nil {
				t.Fatalf("portal %d -> %d failed: dest=%v err=%v", edge[0], edge[1], dest, err)
			}
			want := coords[edge[1]]
			if dest.MapID != 502 || dest.X != want[0]+100 || dest.Y != want[1]+100 {
				t.Fatalf("RED: portal %d -> %d got (%d,%d,%d), want (502,%d,%d)", edge[0], edge[1], dest.MapID, dest.X, dest.Y, want[0]+100, want[1]+100)
			}
		}
	}
}
