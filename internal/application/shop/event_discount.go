// Event discount on the gold malls. It lowers plain gold prices only, never goes below 1 gold and does not add up with
// a sale on the slot itself: the lower price counts. Boxes that pay out gold or Kim Phiếu keep their price, or a deep
// discount would let players open them at a profit again and again.
package shop

import (
	"sync/atomic"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

const (
	slotTypeEquipment  = 19
	awardTypeCurrency  = 30
	maxEventDiscount   = 90
	discountPercentAll = 100
)

type eventDiscount struct {
	gameData *gamedata.Manager
	percent  func() int
}

var activeEventDiscount atomic.Pointer[eventDiscount]

func SetEventDiscount(gd *gamedata.Manager, percent func() int) {
	if percent == nil {
		activeEventDiscount.Store(nil)
		return
	}
	activeEventDiscount.Store(&eventDiscount{gameData: gd, percent: percent})
}

func eventGoldPrice(slot *models.ShopSlotTemplate) (int64, bool) {
	source := activeEventDiscount.Load()
	if source == nil || slot.Gold < 1 || slot.Point > 0 || slot.PType1 > 0 || !isSystemGoldShopSID(int(slot.Sid)) {
		return 0, false
	}
	percent := min(source.percent(), maxEventDiscount)
	if percent <= 0 || source.paysGold(slot) {
		return 0, false
	}
	keep := int64(discountPercentAll - percent)
	return max(1, (int64(slot.Gold)*keep+discountPercentAll-1)/discountPercentAll), true
}

func (d *eventDiscount) paysGold(slot *models.ShopSlotTemplate) bool {
	if d.gameData == nil || int(slot.Type) == slotTypeEquipment {
		return false
	}
	for _, award := range d.gameData.GetItemAwardsByItemID(int(slot.ItemID)) {
		if int(award.Type) != awardTypeCurrency {
			continue
		}
		if id := int(award.AwardID); id == character.BasicCurrencyGold || id == character.BasicCurrencyGoldBind {
			return true
		}
	}
	return false
}
