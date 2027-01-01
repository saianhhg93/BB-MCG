// Reward resolution, bag capacity check, granting, rollback, and success message formatting for giftcodes.
package giftcode

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func buildLegacyRewardRows(r *LegacyReward) []RewardRow {
	var rows []RewardRow
	if r.MoneyBind > 0 {
		rows = append(rows, RewardRow{RewardType: "silver_bind", Amount: r.MoneyBind})
	}
	if r.GoldBind > 0 {
		rows = append(rows, RewardRow{RewardType: "gold_bind", Amount: r.GoldBind})
	}
	if r.ItemID > 0 && r.ItemQty > 0 {
		rows = append(rows, RewardRow{
			RewardType: "item",
			Amount:     int64(r.ItemQty),
			Payload: map[string]interface{}{
				"item_id": r.ItemID,
				"count":   r.ItemQty,
			},
		})
	}
	return rows
}

func (s *Service) compileRewardPlan(code string, rows []RewardRow) (*resolvedRewardPlan, error) {
	plan := &resolvedRewardPlan{}
	for _, row := range rows {
		rt := strings.ToLower(strings.TrimSpace(row.RewardType))
		if rt == "item" {
			resolved, err := s.resolveItemReward(code, row)
			if err != nil {
				return nil, err
			}
			plan.items = append(plan.items, resolved)
			plan.bagSpecs = append(plan.bagSpecs, appitem.BagRewardSpec{
				TemplateID: resolved.itemID,
				ItemType:   resolved.itemType,
				Count:      resolved.count,
				IsBound:    resolved.isBound,
			})
			continue
		}
		if !IsSupportedCurrency(rt) {
			s.logger.Error("giftcode: unsupported reward type", zap.String("code", code), zap.String("reward_type", rt))
			return nil, &RefusalError{Reason: "unsupported_reward", Message: "Mã quà tặng chứa loại phần thưởng chưa được hỗ trợ."}
		}
		if row.Amount <= 0 {
			return nil, &RefusalError{Reason: "invalid_reward", Message: "Cấu hình phần thưởng của mã quà tặng không hợp lệ."}
		}
		plan.currencies = append(plan.currencies, RewardRow{
			RewardType: rt,
			Amount:     row.Amount,
			Payload:    row.Payload,
		})
	}
	return plan, nil
}

func (s *Service) resolveItemReward(code string, row RewardRow) (resolvedItem, error) {
	itemID := payloadInt(row.Payload, "item_id")
	count := payloadInt(row.Payload, "count")
	if count <= 0 {
		count = int(row.Amount)
	}
	if itemID <= 0 || count <= 0 {
		return resolvedItem{}, &RefusalError{Reason: "invalid_reward", Message: "Cấu hình vật phẩm của mã quà tặng không hợp lệ."}
	}
	tableID := payloadInt(row.Payload, "template_table_id")
	isBound := true
	if rawBound, ok := row.Payload["is_bound"].(bool); ok {
		isBound = rawBound
	}

	var eqExists, itemExists bool
	if s.gameData != nil {
		eqExists = s.gameData.GetEquipment(itemID) != nil
		itemExists = s.gameData.GetItem(itemID) != nil
	}

	if tableID == 0 {
		if eqExists && itemExists {
			s.logger.Error("giftcode: ambiguous item_id in both table 19 and 29",
				zap.String("code", code),
				zap.Int("item_id", itemID))
			return resolvedItem{}, &RefusalError{Reason: "ambiguous_item", Message: "Cấu hình vật phẩm bị trùng ID, vui lòng liên hệ quản trị viên."}
		}
		if eqExists {
			tableID = 19
		} else if itemExists {
			tableID = 29
		} else {
			s.logger.Error("giftcode: item template not found", zap.String("code", code), zap.Int("item_id", itemID))
			return resolvedItem{}, &RefusalError{Reason: "missing_item", Message: "Vật phẩm trong mã quà tặng không tồn tại."}
		}
	}

	switch tableID {
	case 19:
		if !eqExists {
			s.logger.Error("giftcode: equipment template missing", zap.String("code", code), zap.Int("item_id", itemID))
			return resolvedItem{}, &RefusalError{Reason: "missing_item", Message: "Trang bị trong mã quà tặng không tồn tại."}
		}
		tpl := s.gameData.GetEquipment(itemID)
		return resolvedItem{
			itemID:    itemID,
			tableType: 19,
			itemType:  domainitem.ItemTypeEquipment,
			count:     count,
			isBound:   isBound,
			name:      tpl.Name,
			kind:      int(tpl.Kind),
		}, nil
	case 29:
		if !itemExists || s.itemService == nil {
			s.logger.Error("giftcode: item template missing", zap.String("code", code), zap.Int("item_id", itemID))
			return resolvedItem{}, &RefusalError{Reason: "missing_item", Message: "Vật phẩm trong mã quà tặng không tồn tại."}
		}
		itType, ok := s.itemService.ResolveTable29ItemType(itemID)
		if !ok {
			return resolvedItem{}, &RefusalError{Reason: "missing_item", Message: "Vật phẩm trong mã quà tặng không tồn tại."}
		}
		tpl := s.gameData.GetItem(itemID)
		return resolvedItem{
			itemID:    itemID,
			tableType: 29,
			itemType:  itType,
			count:     count,
			isBound:   isBound,
			name:      tpl.Name,
			kind:      int(tpl.Kind),
		}, nil
	default:
		return resolvedItem{}, &RefusalError{Reason: "invalid_reward", Message: "Cấu hình bảng vật phẩm của mã quà tặng không hợp lệ."}
	}
}

func (s *Service) checkBagRoom(ctx context.Context, charID int64, specs []appitem.BagRewardSpec) error {
	if len(specs) == 0 || s.itemService == nil {
		return nil
	}
	if err := s.itemService.EnsureBagCapacityForRewards(ctx, charID, specs); err != nil {
		if errors.Is(err, pkgerrors.ErrInventoryFull) {
			return &RefusalError{Reason: "bag_full", Message: "Túi đồ không đủ chỗ trống để nhận quà!"}
		}
		return &RefusalError{Reason: "error", Message: "Không thể kiểm tra túi đồ, vui lòng thử lại sau."}
	}
	return nil
}

func (s *Service) grantPlan(ctx context.Context, char *domainchar.Character, code string, plan *resolvedRewardPlan) (*RedeemResult, error) {
	working := char.Clone()
	var grantedStacks []appitem.GrantedStack
	res := &RedeemResult{Code: code}
	var banggongDelta int64

	for _, cRow := range plan.currencies {
		grant, expAdded, leveled, err := applyCurrencyReward(working, cRow.RewardType, cRow.Amount)
		if err != nil {
			return nil, &RefusalError{Reason: "unsupported_reward", Message: "Không thể phát thưởng tiền tệ từ mã quà tặng."}
		}
		if expAdded > 0 {
			res.ExpGained += expAdded
			if leveled {
				res.LeveledUp = true
			}
			continue
		}
		if cRow.RewardType == "banggong" {
			banggongDelta += cRow.Amount
		}
		res.Currencies = append(res.Currencies, grant)
	}

	if len(plan.items) > 0 && s.itemService == nil {
		return nil, &RefusalError{Reason: "error", Message: "Hệ thống vật phẩm tạm bảo trì."}
	}
	for _, spec := range plan.items {
		stacks, err := s.itemService.GrantRewardItemStacks(ctx, char.ID, spec.itemID, spec.itemType, spec.count, spec.isBound)
		grantedStacks = append(grantedStacks, stacks...)
		if err != nil {
			_ = s.itemService.RollbackGrantedStacks(ctx, char.ID, grantedStacks)
			if errors.Is(err, pkgerrors.ErrInventoryFull) {
				return nil, &RefusalError{Reason: "bag_full", Message: "Túi đồ không đủ chỗ trống để nhận quà!"}
			}
			s.logger.Error("giftcode: grant item failed", zap.String("code", code), zap.Int64("character_id", char.ID), zap.Int("item_id", spec.itemID), zap.Error(err))
			return nil, &RefusalError{Reason: "error", Message: "Không thể phát vật phẩm, mã quà tặng chưa bị trừ."}
		}
		for _, st := range stacks {
			res.Items = append(res.Items, ItemGrant{
				Item:      st.Item,
				DTO:       s.itemService.BuildClientItemDTO(st.Item),
				TableType: spec.tableType,
				AddedQty:  st.AddedQty,
				Name:      spec.name,
				Kind:      spec.kind,
				ColorCode: st.Item.ColorCode,
			})
		}
	}

	if len(plan.currencies) > 0 {
		if err := s.charStore.Save(ctx, working); err != nil {
			_ = s.itemService.RollbackGrantedStacks(ctx, char.ID, grantedStacks)
			s.logger.Error("giftcode: save character failed", zap.String("code", code), zap.Int64("character_id", char.ID), zap.Error(err))
			return nil, &RefusalError{Reason: "error", Message: "Không thể lưu phần thưởng, mã quà tặng chưa bị trừ."}
		}
		if banggongDelta > 0 && s.contribSync != nil {
			if err := s.contribSync.SyncMemberContributionDelta(ctx, char.ID, banggongDelta, 0, true); err != nil {
				s.logger.Warn("giftcode: sync guild contrib failed", zap.Int64("character_id", char.ID), zap.Int64("delta", banggongDelta), zap.Error(err))
			}
		}
	}

	res.Character = working
	res.Message = formatSuccessMessage(code, res)
	return res, nil
}

func formatSuccessMessage(code string, res *RedeemResult) string {
	var parts []string
	for _, c := range res.Currencies {
		parts = append(parts, fmt.Sprintf("+%d %s", c.Delta, c.Label))
	}
	if res.ExpGained > 0 {
		parts = append(parts, fmt.Sprintf("+%d Kinh nghiệm", res.ExpGained))
	}
	for _, it := range res.Items {
		name := it.Name
		if name == "" {
			name = fmt.Sprintf("vật phẩm #%d", it.Item.TemplateID)
		}
		parts = append(parts, fmt.Sprintf("%s x%d", name, it.AddedQty))
	}
	if len(parts) == 0 {
		return fmt.Sprintf("Đổi mã %s thành công!", code)
	}
	return fmt.Sprintf("Đổi mã %s thành công: %s.", code, strings.Join(parts, ", "))
}

func payloadInt(payload map[string]interface{}, key string) int {
	if payload == nil {
		return 0
	}
	switch v := payload[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		n, err := strconv.Atoi(strings.TrimSpace(v))
		if err == nil {
			return n
		}
	}
	return 0
}
