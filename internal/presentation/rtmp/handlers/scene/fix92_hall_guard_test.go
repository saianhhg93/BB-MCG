// Chu Ma Điện can only be entered through its envoy, so a direct ToMovable into map 2005 is refused.
package scene

import (
	"testing"

	"mcgame-server/internal/domain/demonhall"
)

func TestFix92_NoDirectWayIntoTheHall(t *testing.T) {
	h := &Handler{}
	if _, refused := h.rejectDungeonToMovable(nil, demonhall.HomeMapID, demonhall.MapID); !refused {
		t.Fatal("walked into the hall")
	}
	if _, refused := h.rejectDungeonToMovable(nil, demonhall.MapID, demonhall.HomeMapID); refused {
		t.Fatal("cannot walk out")
	}
	if _, refused := h.rejectDungeonToMovable(nil, demonhall.MapID, demonhall.MapID); refused {
		t.Fatal("cannot move inside")
	}
}
