// Shop availability checks and time-windowed sale pricing helpers shared across catalog, purchase, VIP, and RPC handlers.
package shop

import (
	"errors"
	"math"
	"time"

	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
)

var (
	ErrShopClosed       = errors.New("cửa hàng hiện đang tạm đóng")
	ErrShopSlotDisabled = errors.New("vật phẩm này hiện đang tạm ngừng bán")
)

func ShopIsEnabled(gd *gamedata.Manager, sid int) bool {
	if gd == nil || sid <= 0 {
		return true
	}
	tpl := gd.GetShop(sid)
	if tpl == nil {
		return true
	}
	return tpl.Enabled()
}

func SlotIsEnabled(gd *gamedata.Manager, slot *models.ShopSlotTemplate) bool {
	if slot == nil || !slot.Enabled() {
		return false
	}
	if int(slot.St) == shopSellTypeHide {
		return false
	}
	if sid := int(slot.Sid); sid > 0 && !ShopIsEnabled(gd, sid) {
		return false
	}
	return true
}

func IsSaleActive(salePrice *float64, startAt, endAt *time.Time, now time.Time) bool {
	if salePrice == nil || *salePrice < 0 {
		return false
	}
	if startAt != nil && now.Before(*startAt) {
		return false
	}
	if endAt != nil && now.After(*endAt) {
		return false
	}
	return true
}

func EffectiveSlotComponents(slot *models.ShopSlotTemplate, now time.Time) (gold, money, point, pNum1 int64, onSale bool) {
	gold, money, point, pNum1, onSale = slotSaleComponents(slot, now)
	if slot == nil {
		return gold, money, point, pNum1, onSale
	}
	if price, ok := eventGoldPrice(slot); ok && price < gold {
		return price, money, point, pNum1, true
	}
	return gold, money, point, pNum1, onSale
}

func slotSaleComponents(slot *models.ShopSlotTemplate, now time.Time) (gold, money, point, pNum1 int64, onSale bool) {
	if slot == nil {
		return 0, 0, 0, 0, false
	}
	gold = int64(slot.Gold)
	money = int64(slot.Money)
	point = int64(slot.Point)
	pNum1 = int64(slot.PNum1)
	if !IsSaleActive(slot.SalePrice, slot.SaleStartAt, slot.SaleEndAt, now) {
		return gold, money, point, pNum1, false
	}
	saleVal := int64(math.Round(*slot.SalePrice))
	switch {
	case slot.PType1 > 0 && slot.PNum1 > 0:
		pNum1 = saleVal
	case slot.Point > 0:
		point = saleVal
	case slot.Gold > 0:
		gold = saleVal
	case slot.Money > 0:
		money = saleVal
	default:
		gold = saleVal
	}
	return gold, money, point, pNum1, true
}

func EffectiveSlotPrice(slot *models.ShopSlotTemplate, now time.Time) (active int64, original int64, onSale bool) {
	if slot == nil {
		return 0, 0, false
	}
	switch {
	case slot.PType1 > 0 && slot.PNum1 > 0:
		original = int64(slot.PNum1)
	case slot.Point > 0:
		original = int64(slot.Point)
	case slot.Gold > 0:
		original = int64(slot.Gold)
	default:
		original = int64(slot.Money)
	}
	gold, money, point, pNum1, activeSale := EffectiveSlotComponents(slot, now)
	switch {
	case slot.PType1 > 0 && slot.PNum1 > 0:
		active = pNum1
	case slot.Point > 0:
		active = point
	case slot.Gold > 0:
		active = gold
	default:
		active = money
	}
	return active, original, activeSale
}

func EffectiveCreditCost(tpl *models.CreditTemplate, now time.Time) (int64, int64, bool) {
	if tpl == nil {
		return 0, 0, false
	}
	cNum1 := int64(tpl.CNum1)
	cNum2 := int64(tpl.CNum2)
	if IsSaleActive(tpl.SalePrice, tpl.SaleStartAt, tpl.SaleEndAt, now) {
		cNum1 = int64(math.Round(*tpl.SalePrice))
		return cNum1, cNum2, true
	}
	return cNum1, cNum2, false
}
