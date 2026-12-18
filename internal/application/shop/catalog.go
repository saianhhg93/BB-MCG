// Builds H5 onShopTables catalog payloads from loaded shop and slot gamedata.
package shop

import (
	"mcgame-server/internal/gamedata"
	"mcgame-server/pkg/gametime"
)

func isSystemGoldShopSID(sid int) bool {
	switch sid {
	case 35, 36, 41, 65, 66, 67, 70, 81, 88, 89, 109:
		return true
	default:
		return false
	}
}

func BuildShopTablesPayload(gd *gamedata.Manager) map[string]interface{} {
	if gd == nil {
		return map[string]interface{}{
			"shop": []interface{}{},
			"slot": []interface{}{},
		}
	}

	now := gametime.Now()
	rawShops := gd.GetAllShops()
	shops := make([]map[string]interface{}, 0, len(rawShops))
	for _, s := range rawShops {
		if s == nil {
			continue
		}
		shops = append(shops, map[string]interface{}{
			"id":        s.ID,
			"name":      s.Name,
			"type":      int(s.Type),
			"isEnabled": s.Enabled(),
		})
	}

	rawSlots := gd.GetAllShopSlots()
	slots := make([]map[string]interface{}, 0, len(rawSlots))
	for _, sl := range rawSlots {
		if sl == nil {
			continue
		}
		sid := int(sl.Sid)
		st := int(sl.St)
		enabled := SlotIsEnabled(gd, sl)
		if !enabled || (st == shopSellTypeHide && isSystemGoldShopSID(sid)) {
			continue
		}
		gold, money, point, pNum1, onSale := EffectiveSlotComponents(sl, now)
		saleFlag := int(sl.Sale)
		if onSale {
			saleFlag = 1
		}
		slots = append(slots, map[string]interface{}{
			"id":       sl.ID,
			"sid":      sid,
			"type":     int(sl.Type),
			"itemId":   int(sl.ItemID),
			"position": int(sl.Position),
			"gold":     gold,
			"money":    money,
			"point":    point,
			"gt":       int(sl.Gt),
			"amount":   int(sl.Amount),
			"st":       st,
			"quality":  int(sl.Quality),
			"pType1":   int(sl.PType1),
			"pNum1":    pNum1,
			"pType2":   int(sl.PType2),
			"pNum2":    int(sl.PNum2),
			"sale":     saleFlag,
		})
	}

	return map[string]interface{}{
		"shop": shops,
		"slot": slots,
	}
}
