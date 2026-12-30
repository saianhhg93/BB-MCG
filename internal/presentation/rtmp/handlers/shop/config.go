// Shop config handlers and currency helpers.
package shop

import (
	"fmt"
	"slices"

	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	testShopSlotIDThreshold = 2000000
	shopConfigBatchSize     = 400
)

var systemGoldShopIDs = []int{35, 36, 65, 66, 67, 81, 88, 89}

func getCurrencyName(currencyType int) string {
	switch currencyType {
	case 1:
		return "Bạc khóa"
	case 2:
		return "Bạc"
	case 3:
		return "Vàng khóa"
	case 4:
		return "Vàng"
	case 7:
		return "Huy chương Liên Minh"
	case 10:
		return "Điểm Năm Mới"
	case 11:
		return "Điểm Tết"
	case 12:
		return "Điểm Valentine"
	case 13:
		return "Điểm Lồng Đèn"
	case 14:
		return "Điểm Quốc Tế Lao Động"
	case 15:
		return "Điểm Câu Cá"
	case 16:
		return "Điểm Thất Tịch"
	case 17:
		return "Điểm Mùa Hè"
	case 18:
		return "Điểm Kỷ Niệm"
	case 19:
		return "Điểm Đấu Trường Thú"
	case 20:
		return "Cống hiến Bang Hội (Thường)"
	case 21:
		return "Cống hiến Bang Hội (Quyên góp)"
	case 22:
		return "Điểm Giáng Sinh"
	case 25:
		return "Điểm Quốc Khánh"
	case 26:
		return "Mảnh Thú Cưỡi"
	case 29:
		return "Điểm World Cup"
	case 30:
		return "Vàng World Cup"
	case 31:
		return "Điểm Olympic"
	case 49:
		return "Điểm Chu Niên"
	case 58:
		return "Điểm Ngày Độc Thân"
	case 60:
		return "Điểm ShowTime"
	case 61:
		return "Vàng Shop"
	case 62:
		return "Điểm Tiêu Hao Chu Niên"
	case 64:
		return "MC Beans"
	case 65:
		return "Điểm Hoạt Động Đấu Trường Thú"
	case 69:
		return "Điểm ShowTime 2"
	default:
		return "Điểm"
	}
}

func getCurrencyKey(currencyType int) string {
	switch currencyType {
	case 1:
		return "moneyBind"
	case 2:
		return "money"
	case 3:
		return "goldBind"
	case 4:
		return "gold"
	case 15:
		return "fishPnt"
	case 20:
		return "guildContrib"
	case 61:
		return "shopGold"
	case 64:
		return "mcbeans"
	case 0:
		return "honor"
	default:
		return "money"
	}
}

func buildSystemShopConfigEntries(gd *gamedata.Manager) []string {
	if gd == nil {
		return nil
	}

	now := gametime.Now()
	hasOverrides := false
	for _, sid := range systemGoldShopIDs {
		if !appshop.ShopIsEnabled(gd, sid) {
			hasOverrides = true
			break
		}
		for _, slot := range gd.GetShopSlotsBySid(sid) {
			if slot.ID >= testShopSlotIDThreshold || !slot.Enabled() {
				hasOverrides = true
				break
			}
			_, _, _, _, onSale := appshop.EffectiveSlotComponents(slot, now)
			if onSale {
				hasOverrides = true
				break
			}
		}
		if hasOverrides {
			break
		}
	}
	if !hasOverrides {
		for _, s := range gd.GetAllShops() {
			if s == nil {
				continue
			}
			sid := int(s.ID)
			if !s.Enabled() {
				hasOverrides = true
				break
			}
			for _, slot := range gd.GetShopSlotsBySid(sid) {
				if slot == nil {
					continue
				}
				_, _, _, _, onSale := appshop.EffectiveSlotComponents(slot, now)
				if !slot.Enabled() || onSale {
					hasOverrides = true
					break
				}
			}
			if hasOverrides {
				break
			}
		}
	}
	if !hasOverrides {
		return nil
	}
	return allShopConfigEntries(gd)
}

func allShopConfigEntries(gd *gamedata.Manager) []string {
	now := gametime.Now()
	emitted := make(map[int64]struct{})
	var entries []string
	appendSlotEntry := func(slotID int64, sid int, itemID, itemType, gold, money, point int64, pType1, pNum1 int64, gt, saleFlag, amount, quality, r, pos, st int, enabled bool, includeFull bool) {
		if _, seen := emitted[slotID]; seen {
			return
		}
		emitted[slotID] = struct{}{}
		if !enabled || st == 5 {
			entries = append(entries, fmt.Sprintf("0;obj.id=%d;obj.sid=%d;obj.st=5;", slotID, sid))
			return
		}
		if includeFull {
			entries = append(entries, fmt.Sprintf(
				"0;obj.id=%d;obj.sid=%d;obj.itemId=%d;obj.type=%d;obj.gold=%d;obj.money=%d;obj.point=%d;obj.pType1=%d;obj.pNum1=%d;obj.gt=%d;obj.sale=%d;obj.amount=%d;obj.quality=%d;obj.r=%d;obj.position=%d;obj.st=%d;obj.shopType=1;",
				slotID, sid, itemID, itemType, gold, money, point, pType1, pNum1, gt, saleFlag, amount, quality, r, pos, st,
			))
			return
		}
		entries = append(entries, fmt.Sprintf(
			"0;obj.id=%d;obj.sid=%d;obj.gold=%d;obj.money=%d;obj.point=%d;obj.pType1=%d;obj.pNum1=%d;obj.gt=%d;obj.sale=%d;obj.amount=%d;obj.st=%d;",
			slotID, sid, gold, money, point, pType1, pNum1, gt, saleFlag, amount, st,
		))
	}

	for _, sid := range systemGoldShopIDs {
		for _, slot := range gd.GetShopSlotsBySid(sid) {
			gold, money, point, pNum1, onSale := appshop.EffectiveSlotComponents(slot, now)
			saleFlag := int(slot.Sale)
			if onSale {
				saleFlag = 1
			}
			appendSlotEntry(
				slot.ID, int(slot.Sid), int64(slot.ItemID), int64(slot.Type),
				gold, money, point, int64(slot.PType1), pNum1,
				int(slot.Gt), saleFlag, int(slot.Amount), int(slot.Quality),
				int(slot.R), int(slot.Position), int(slot.St),
				appshop.SlotIsEnabled(gd, slot), slot.ID >= testShopSlotIDThreshold,
			)
		}
	}

	for _, s := range gd.GetAllShops() {
		if s == nil {
			continue
		}
		sid := int(s.ID)
		for _, slot := range gd.GetShopSlotsBySid(sid) {
			if slot == nil {
				continue
			}
			gold, money, point, pNum1, onSale := appshop.EffectiveSlotComponents(slot, now)
			if appshop.SlotIsEnabled(gd, slot) && !onSale {
				continue
			}
			saleFlag := int(slot.Sale)
			if onSale {
				saleFlag = 1
			}
			appendSlotEntry(
				slot.ID, sid, int64(slot.ItemID), int64(slot.Type),
				gold, money, point, int64(slot.PType1), pNum1,
				int(slot.Gt), saleFlag, int(slot.Amount), int(slot.Quality),
				int(slot.R), int(slot.Position), int(slot.St),
				appshop.SlotIsEnabled(gd, slot), false,
			)
		}
	}

	return entries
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
	if gd == nil {
		return nil
	}
	return shopConfigBatches(allShopConfigEntries(gd))
}

func (h *Handler) GetShopConfig(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx != nil && ctx.Connection != nil && ctx.Connection.IsWebSocket() && !ctx.Connection.IsGlobalConnection() && h.gameData != nil {
		if err := ctx.Connection.SendCallback("onShopTables", appshop.BuildShopTablesPayload(h.gameData)); err != nil {
			h.logger.Error("Failed to send onShopTables callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
		}
	}

	entries := buildSystemShopConfigEntries(h.gameData)
	if len(entries) == 0 {
		result := []interface{}{0, "", []interface{}{}}
		if err := ctx.Connection.SendCallback("onGetShopConfig", result); err != nil {
			h.logger.Error("Failed to send onGetShopConfig callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
		}
		return nil, nil
	}

	for _, result := range shopConfigBatches(entries) {
		if err := ctx.Connection.SendCallback("onGetShopConfig", result); err != nil {
			h.logger.Error("Failed to send onGetShopConfig callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
			break
		}
	}

	return nil, nil
}

func (h *Handler) GetLimitShopConfig(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	
	result := []interface{}{0, "", []interface{}{}}
	if err := ctx.Connection.SendCallback("onGetLimitShopConfig", result); err != nil {
		h.logger.Error("Failed to send onGetLimitShopConfig callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
	}

	return nil, nil
}

func (h *Handler) GetRemainShopConfig(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	
	result := []interface{}{0, "", []interface{}{}}
	if err := ctx.Connection.SendCallback("onGetRemainShopConfig", result); err != nil {
		h.logger.Error("Failed to send onGetRemainShopConfig callback", zap.Uint32("conn_id", ctx.ConnID), zap.Error(err))
	}

	return nil, nil
}
