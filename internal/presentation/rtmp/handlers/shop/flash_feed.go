// Tells the Flash client about the shop slots it has wrong. Flash keeps its own copy of every slot, so the server sends the slots that
// differ from that copy: moved prices, other items, new slots, closed slots, running sales. A slot that was sent once is sent again on
// every later broadcast, otherwise a player who saw a sale would keep the sale price after its end.
package shop

import (
	"cmp"
	"fmt"
	"slices"
	"sync"

	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/clientdata"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"
)

const (
	shopConfigBatchSize = 400
	slotHidden          = 5
)

type flashFeed struct {
	mu    sync.Mutex
	known func() map[int64]clientdata.ShopSlot
	sent  map[int64]int64
}

var flashSlots = &flashFeed{known: clientdata.FlashShopSlots, sent: map[int64]int64{}}

func clientSlot(gd *gamedata.Manager, slot *models.ShopSlotTemplate) clientdata.ShopSlot {
	gold, money, point, pNum1, onSale := appshop.EffectiveSlotComponents(slot, gametime.Now())
	out := clientdata.ShopSlot{
		ID: slot.ID, Sid: int64(slot.Sid), St: int64(slot.St), Type: int64(slot.Type), ItemID: int64(slot.ItemID), Quality: int64(slot.Quality),
		Money: money, Gold: gold, Point: point, Amount: int64(slot.Amount), PType1: int64(slot.PType1), PNum1: pNum1,
		Sale: int64(slot.Sale), Gt: int64(slot.Gt), R: int64(slot.R),
	}
	if onSale {
		out.Sale = 1
	}
	if !appshop.SlotIsEnabled(gd, slot) {
		out.St = slotHidden
	}
	return out
}

func slotEntry(s clientdata.ShopSlot, position int) string {
	if s.St == slotHidden {
		return fmt.Sprintf("0;obj.id=%d;obj.sid=%d;obj.st=5;", s.ID, s.Sid)
	}
	return fmt.Sprintf(
		"0;obj.id=%d;obj.sid=%d;obj.itemId=%d;obj.type=%d;obj.gold=%d;obj.money=%d;obj.point=%d;obj.pType1=%d;obj.pNum1=%d;obj.gt=%d;obj.sale=%d;obj.amount=%d;obj.quality=%d;obj.r=%d;obj.position=%d;obj.st=%d;obj.shopType=1;",
		s.ID, s.Sid, s.ItemID, s.Type, s.Gold, s.Money, s.Point, s.PType1, s.PNum1, s.Gt, s.Sale, s.Amount, s.Quality, s.R, position, s.St,
	)
}

func (f *flashFeed) entries(gd *gamedata.Manager, again bool) []string {
	if gd == nil {
		return nil
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	slots := gd.GetAllShopSlots()
	slices.SortFunc(slots, func(a, b *models.ShopSlotTemplate) int {
		return cmp.Or(cmp.Compare(a.Sid, b.Sid), cmp.Compare(a.ID, b.ID))
	})
	known := f.known()
	present := make(map[int64]bool, len(slots))
	var out []string
	for _, slot := range slots {
		present[slot.ID] = true
		now := clientSlot(gd, slot)
		was, inClient := known[slot.ID]
		_, before := f.sent[slot.ID]
		same := inClient && (now == was || now.St == slotHidden && was.St == slotHidden)
		if same && !(again && before) {
			continue
		}
		f.sent[slot.ID] = now.Sid
		out = append(out, slotEntry(now, int(slot.Position)))
	}
	return append(out, f.removed(known, present)...)
}

func (f *flashFeed) removed(known map[int64]clientdata.ShopSlot, present map[int64]bool) []string {
	if len(present) == 0 {
		return nil
	}
	gone := map[int64]int64{}
	for id, slot := range known {
		if !present[id] && slot.St != slotHidden && slot.Sid > 0 {
			gone[id] = slot.Sid
		}
	}
	for id, sid := range f.sent {
		if !present[id] {
			gone[id] = sid
		}
	}
	ids := make([]int64, 0, len(gone))
	for id := range gone {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	var out []string
	for _, id := range ids {
		out = append(out, slotEntry(clientdata.ShopSlot{ID: id, Sid: gone[id], St: slotHidden}, 0))
	}
	return out
}

func shopConfigBatches(entries []string) [][]interface{} {
	var out [][]interface{}
	for chunk := range slices.Chunk(entries, shopConfigBatchSize) {
		batch := make([]interface{}, 0, len(chunk))
		for _, entry := range chunk {
			batch = append(batch, entry)
		}
		out = append(out, []interface{}{0, "", batch})
	}
	return out
}

func ShopConfigBatches(gd *gamedata.Manager) [][]interface{} {
	return shopConfigBatches(flashSlots.entries(gd, true))
}
