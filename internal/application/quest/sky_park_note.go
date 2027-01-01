// Ghi Chép Vượt Ải (7223): while Công Viên Trên Không is open, finishing 10 rounds of Trị An, 10 rounds of the academy quest or the
// whole 200-round quest may drop one. The chance is set on the dashboard. That these three drop it comes from the event rules.
package quest

import (
	"time"

	"mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/domain/skypark"
)

const skyParkNoteID = 7223

var skyParkNoteRounds = map[int]int{4: 10, 16: 10, 9: 200}

func skyParkNoteDrop(loopID, round int, now time.Time, roll func(int) int) []item.BagGrant {
	need, ok := skyParkNoteRounds[loopID]
	setting, open := skypark.Open(now)
	if !ok || !open || round != need || roll(100) >= setting.DropPct {
		return nil
	}
	return []item.BagGrant{{TemplateID: skyParkNoteID, ItemType: domainitem.ItemTypeMaterial, Count: 1, IsBound: true}}
}
