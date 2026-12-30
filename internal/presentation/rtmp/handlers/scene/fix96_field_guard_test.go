// Chiến Trường Bang Hội can only be entered through its registrar, so a direct ToMovable into map 54 is refused.
package scene

import (
	"testing"

	"mcgame-server/internal/domain/guildwar"
)

func TestFix96_NoDirectWayOntoTheField(t *testing.T) {
	h := &Handler{}
	if _, refused := h.rejectDungeonToMovable(nil, 9, 101); !refused {
		t.Fatal("walked into the treasure hunt")
	}
	if _, refused := h.rejectDungeonToMovable(nil, 9, 540); !refused {
		t.Fatal("walked into the maze")
	}
	if _, refused := h.rejectDungeonToMovable(nil, guildwar.HomeMapID, guildwar.MapID); !refused {
		t.Fatal("walked onto the field")
	}
	if _, refused := h.rejectDungeonToMovable(nil, guildwar.MapID, guildwar.HomeMapID); refused {
		t.Fatal("cannot walk out")
	}
}
