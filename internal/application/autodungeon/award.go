// Atomic award claiming for finished auto-dungeon entries with full bag-space check and rollback.
package autodungeon

import (
	"context"
	"errors"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type AwardResult struct {
	OK          bool
	Message     string
	DungeonName string
	ExpGained   int64
	MoneyBind   int64
	LeveledUp   bool
	Char        *domainchar.Character
	BagChanges  appitem.LedgerChanges
	Wire        map[string]interface{}
}

func (s *Service) GetAward(ctx context.Context, charID int64, tid int) AwardResult {
	unlock := s.lockChar(charID)
	defer unlock()
	now := s.nowFn()
	level := s.charLevel(ctx, charID)

	st, loaded, err := s.loadState(ctx, charID, now)
	if err != nil {
		return AwardResult{Message: "Không thể đọc trạng thái tự động hoàn thành."}
	}
	if advanceState(st, now) && loaded {
		if saveErr := s.saveState(ctx, charID, st); saveErr != nil {
			s.logger.Error("autodungeon award advance saveState failed", zap.Int64("char_id", charID), zap.Error(saveErr))
			return AwardResult{Message: "Không thể cập nhật trạng thái tự động hoàn thành."}
		}
	}

	finIdx := -1
	for i, it := range st.Finished {
		if it.TID == tid {
			finIdx = i
			break
		}
	}
	if finIdx < 0 {
		return AwardResult{Message: "Không tìm thấy phần thưởng phụ bản để nhận.", Wire: wireFromState(st, level, now)}
	}

	item := cloneTaskItem(st.Finished[finIdx])
	dungeonName := "phó bản"
	if entry, _, ok := Lookup(item.TID); ok {
		if spec, sOK := entry.DungeonSpec(); sOK && spec.Name != "" {
			dungeonName = spec.Name
		}
	}

	grants := make([]appitem.BagGrant, 0, len(item.Reward.Items))
	for _, ri := range item.Reward.Items {
		if ri.TemplateID <= 0 || ri.Qty <= 0 {
			continue
		}
		grants = append(grants, appitem.BagGrant{
			TemplateID: ri.TemplateID,
			ItemType:   domainitem.ItemTypeConsumable,
			Count:      ri.Qty,
			IsBound:    ri.IsBound,
		})
	}

	var ledger *appitem.Ledger
	var unlockItems func()
	if len(grants) > 0 {
		if s.itemSvc == nil {
			return AwardResult{Message: "Hệ thống vật phẩm chưa sẵn sàng.", Wire: wireFromState(st, level, now)}
		}
		unlockItems = s.itemSvc.LockCharacter(charID)
		ledger = s.itemSvc.OpenLedger(charID)
		if rErr := ledger.Room(ctx, grants...); rErr != nil {
			unlockItems()
			if errors.Is(rErr, pkgerrors.ErrInventoryFull) {
				return AwardResult{Message: "Túi đồ đã đầy, phần thưởng được giữ lại.", Wire: wireFromState(st, level, now)}
			}
			return AwardResult{Message: "Không thể kiểm tra chỗ trống trong túi.", Wire: wireFromState(st, level, now)}
		}
		for _, g := range grants {
			if _, gErr := ledger.Give(ctx, g); gErr != nil {
				_ = ledger.Undo(ctx)
				unlockItems()
				if errors.Is(gErr, pkgerrors.ErrInventoryFull) {
					return AwardResult{Message: "Túi đồ đã đầy, phần thưởng được giữ lại.", Wire: wireFromState(st, level, now)}
				}
				return AwardResult{Message: "Không thể trao vật phẩm thưởng, vui lòng thử lại.", Wire: wireFromState(st, level, now)}
			}
		}
	}
	rollbackItems := func() {
		if ledger != nil {
			if uErr := ledger.Undo(ctx); uErr != nil {
				s.logger.Error("autodungeon award item rollback failed", zap.Int64("char_id", charID), zap.Error(uErr))
			}
		}
		if unlockItems != nil {
			unlockItems()
		}
	}

	prevSt := cloneState(st)
	nextSt := cloneState(st)
	nextSt.Finished = append(nextSt.Finished[:finIdx], nextSt.Finished[finIdx+1:]...)
	if err := s.saveState(ctx, charID, nextSt); err != nil {
		rollbackItems()
		return AwardResult{Message: "Không thể lưu trạng thái, phần thưởng được giữ lại.", Wire: wireFromState(prevSt, level, now)}
	}

	var updatedChar *domainchar.Character
	leveledUp := false
	if (item.Reward.MoneyBind > 0 || item.Reward.Exp > 0) && s.charRepo != nil {
		ch, fErr := s.charRepo.FindByID(ctx, charID)
		if fErr != nil || ch == nil {
			_ = s.saveState(ctx, charID, prevSt)
			rollbackItems()
			return AwardResult{Message: "Không thể đọc thông tin nhân vật, phần thưởng được giữ lại.", Wire: wireFromState(prevSt, level, now)}
		}
		chCopy := ch.Clone()
		if item.Reward.MoneyBind > 0 {
			chCopy.MoneyBind += item.Reward.MoneyBind
		}
		if item.Reward.Exp > 0 {
			leveledUp = chCopy.GainExperience(item.Reward.Exp)
		}
		if uErr := s.charRepo.Update(ctx, chCopy); uErr != nil {
			_ = s.saveState(ctx, charID, prevSt)
			rollbackItems()
			return AwardResult{Message: "Không thể cập nhật thưởng nhân vật, phần thưởng được giữ lại.", Wire: wireFromState(prevSt, level, now)}
		}
		updatedChar = chCopy
		level = chCopy.Level
	}

	var changes appitem.LedgerChanges
	if ledger != nil {
		changes = ledger.Drain()
		unlockItems()
	}
	return AwardResult{
		OK:          true,
		DungeonName: dungeonName,
		ExpGained:   item.Reward.Exp,
		MoneyBind:   item.Reward.MoneyBind,
		LeveledUp:   leveledUp,
		Char:        updatedChar,
		BagChanges:  changes,
		Wire:        wireFromState(nextSt, level, now),
	}
}
