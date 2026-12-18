// Builds H5 onShopTables catalog payloads from loaded shop and slot gamedata.
package shop

import "mcgame-server/internal/gamedata"

func isSystemGoldShopSID(sid int) bool {
	switch sid {
	case 35, 36, 65, 66, 67, 81, 88, 89:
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

	rawShops := gd.GetAllShops()
	shops := make([]map[string]interface{}, 0, len(rawShops))
	for _, s := range rawShops {
		if s == nil {
			continue
		}
		shops = append(shops, map[string]interface{}{
			"id":   s.ID,
			"name": s.Name,
			"type": int(s.Type),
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
		if st == shopSellTypeHide && isSystemGoldShopSID(sid) {
			continue
		}
		slots = append(slots, map[string]interface{}{
			"id":       sl.ID,
			"sid":      sid,
			"type":     int(sl.Type),
			"itemId":   int(sl.ItemID),
			"position": int(sl.Position),
			"gold":     int64(sl.Gold),
			"money":    int64(sl.Money),
			"point":    int64(sl.Point),
			"gt":       int(sl.Gt),
			"amount":   int(sl.Amount),
			"st":       st,
			"quality":  int(sl.Quality),
			"pType1":   int(sl.PType1),
			"pNum1":    int(sl.PNum1),
			"pType2":   int(sl.PType2),
			"pNum2":    int(sl.PNum2),
		})
	}

	return map[string]interface{}{
		"shop": shops,
		"slot": slots,
	}
}
