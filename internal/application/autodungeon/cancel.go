// Atomic Cancel operations for active (partial EXP, no refund) and waiting (full refund with bag check) auto-dungeons.
package autodungeon

import (
	"context"
	"errors"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type CancelResult struct {
	OK         bool
	Message    string
	Refunded   bool
	ExpGained  int64
	LeveledUp  bool
	Char       *domainchar.Character
	BagChanges appitem.LedgerChanges
	Wire       map[string]interface{}
}

func (s *Service) Cancel(ctx context.Context, charID int64, tid int) CancelResult {
	unlock := s.lockChar(charID)
	defer unlock()
	now := s.nowFn()
	level := s.charLevel(ctx, charID)

	st, loaded, err := s.loadState(ctx, charID, now)
	if err != nil {
		return CancelResult{Message: "Không thể đọc trạng thái tự động hoàn thành."}
	}
	if advanceState(st, now) && loaded {
		if saveErr := s.saveState(ctx, charID, st); saveErr != nil {
			s.logger.Error("autodungeon cancel advance saveState failed", zap.Int64("char_id", charID), zap.Error(saveErr))
			return CancelResult{Message: "Không thể cập nhật trạng thái tự động hoàn thành."}
		}
	}

	if st.Active != nil && st.Active.TID == tid {
		return s.cancelActive(ctx, charID, st, level, now)
	}
	for i, it := range st.Queue {
		if it.TID == tid {
			return s.cancelWaiting(ctx, charID, st, i, level, now)
		}
	}
	return CancelResult{Message: "Không tìm thấy phụ bản đang chạy hoặc đang chờ.", Wire: wireFromState(st, level, now)}
}

func (s *Service) cancelActive(ctx context.Context, charID int64, st *State, level int, now time.Time) CancelResult {
	item := cloneTaskItem(*st.Active)
	entry, _, ok := Lookup(item.TID)
	var expGained int64
	nowMs := now.UnixMilli()
	if ok && entry.BattleCount > 0 && item.StartMs > 0 {
		elapsed := nowMs - item.StartMs
		if elapsed >= BattleDurationMs {
			battlesDone := elapsed / BattleDurationMs
			if battlesDone > int64(entry.BattleCount) {
				battlesDone = int64(entry.BattleCount)
			}
			expGained = item.Reward.Exp * battlesDone / int64(entry.BattleCount)
		}
	}

	prevSt := cloneState(st)
	nextSt := cloneState(st)
	nextSt.Active = nil
	promoteQueueAt(nextSt, nowMs)
	if err := s.saveState(ctx, charID, nextSt); err != nil {
		return CancelResult{Message: "Không thể hủy phụ bản lúc này.", Wire: wireFromState(prevSt, level, now)}
	}

	var updatedChar *domainchar.Character
	leveledUp := false
	if expGained > 0 && s.charRepo != nil {
		unlockItems := s.lockItemChar(charID)
		ch, fErr := s.charRepo.FindByID(ctx, charID)
		if fErr != nil || ch == nil {
			unlockItems()
			_ = s.saveState(ctx, charID, prevSt)
			return CancelResult{Message: "Không thể cộng EXP khi hủy phụ bản.", Wire: wireFromState(prevSt, level, now)}
		}
		chCopy := ch.Clone()
		leveledUp = chCopy.GainExperience(expGained)
		if uErr := s.charRepo.Update(ctx, chCopy); uErr != nil {
			unlockItems()
			_ = s.saveState(ctx, charID, prevSt)
			return CancelResult{Message: "Không thể lưu EXP khi hủy phụ bản.", Wire: wireFromState(prevSt, level, now)}
		}
		unlockItems()
		updatedChar = chCopy
		level = chCopy.Level
	}
	return CancelResult{
		OK:        true,
		ExpGained: expGained,
		LeveledUp: leveledUp,
		Char:      updatedChar,
		Wire:      wireFromState(nextSt, level, now),
	}
}

func (s *Service) cancelWaiting(ctx context.Context, charID int64, st *State, idx int, level int, now time.Time) CancelResult {
	item := cloneTaskItem(st.Queue[idx])
	entry, _, ok := Lookup(item.TID)
	if !ok {
		return CancelResult{Message: "Cấu hình phụ bản không hợp lệ.", Wire: wireFromState(st, level, now)}
	}

	var grants []appitem.BagGrant
	if item.Paid.TicketTemplate > 0 {
		grants = append(grants, appitem.BagGrant{
			TemplateID: item.Paid.TicketTemplate,
			ItemType:   domainitem.ItemTypeConsumable,
			Count:      1,
			IsBound:    true,
		})
	}
	if item.Paid.UsedBook {
		grants = append(grants, appitem.BagGrant{
			TemplateID: BookTemplateID,
			ItemType:   domainitem.ItemTypeConsumable,
			Count:      1,
			IsBound:    true,
		})
	}

	var ledger *appitem.Ledger
	var unlockItems func()
	if len(grants) > 0 && s.itemSvc == nil {
		return CancelResult{Message: "Hệ thống vật phẩm chưa sẵn sàng.", Wire: wireFromState(st, level, now)}
	}
	unlockItems = s.lockItemChar(charID)
	if len(grants) > 0 {
		ledger = s.itemSvc.OpenLedger(charID)
		if rErr := ledger.Room(ctx, grants...); rErr != nil {
			unlockItems()
			if errors.Is(rErr, pkgerrors.ErrInventoryFull) {
				return CancelResult{Message: "Túi đồ đã đầy, không thể hủy phụ bản đang chờ.", Wire: wireFromState(st, level, now)}
			}
			return CancelResult{Message: "Không thể kiểm tra chỗ trống trong túi.", Wire: wireFromState(st, level, now)}
		}
		for _, g := range grants {
			if _, gErr := ledger.Give(ctx, g); gErr != nil {
				_ = ledger.Undo(ctx)
				unlockItems()
				if errors.Is(gErr, pkgerrors.ErrInventoryFull) {
					return CancelResult{Message: "Túi đồ đã đầy, không thể hủy phụ bản đang chờ.", Wire: wireFromState(st, level, now)}
				}
				return CancelResult{Message: "Không thể hoàn vật phẩm vào túi.", Wire: wireFromState(st, level, now)}
			}
		}
	}
	rollbackItems := func() {
		if ledger != nil {
			if uErr := ledger.Undo(ctx); uErr != nil {
				s.logger.Error("autodungeon cancelWaiting item rollback failed", zap.Int64("char_id", charID), zap.Error(uErr))
			}
		}
		unlockItems()
	}

	prevSt := cloneState(st)
	nextSt := cloneState(st)
	nextSt.Queue = append(nextSt.Queue[:idx], nextSt.Queue[idx+1:]...)
	if item.ReserveDay == gametime.DayKey(now) {
		if nextSt.StartedToday > 0 {
			nextSt.StartedToday--
		}
		if item.Paid.UsedFree && nextSt.FreeUsed > 0 {
			nextSt.FreeUsed--
		}
	}

	if err := s.saveState(ctx, charID, nextSt); err != nil {
		rollbackItems()
		return CancelResult{Message: "Không thể lưu trạng thái hủy phụ bản.", Wire: wireFromState(prevSt, level, now)}
	}

	var updatedChar *domainchar.Character
	if (item.Paid.MoneyBind > 0 || item.Paid.Money > 0) && s.charRepo != nil {
		ch, fErr := s.charRepo.FindByID(ctx, charID)
		if fErr != nil || ch == nil {
			_ = s.saveState(ctx, charID, prevSt)
			rollbackItems()
			return CancelResult{Message: "Không thể hoàn bạc khi hủy phụ bản.", Wire: wireFromState(prevSt, level, now)}
		}
		chCopy := ch.Clone()
		chCopy.MoneyBind += item.Paid.MoneyBind
		chCopy.Money += item.Paid.Money
		if uErr := s.charRepo.Update(ctx, chCopy); uErr != nil {
			_ = s.saveState(ctx, charID, prevSt)
			rollbackItems()
			return CancelResult{Message: "Không thể lưu bạc hoàn khi hủy phụ bản.", Wire: wireFromState(prevSt, level, now)}
		}
		updatedChar = chCopy
		level = chCopy.Level
	}

	if s.store != nil && item.ReserveDay != "" {
		if _, rErr := s.store.ReleaseAutoDungeon(ctx, charID, entry.DungeonKey, item.ReserveDay); rErr != nil {
			s.logger.Error("autodungeon cancelWaiting release slot failed", zap.Int64("char_id", charID), zap.String("dungeon", entry.DungeonKey), zap.Error(rErr))
		}
	}

	var changes appitem.LedgerChanges
	if ledger != nil {
		changes = ledger.Drain()
	}
	unlockItems()
	return CancelResult{
		OK:         true,
		Refunded:   true,
		Char:       updatedChar,
		BagChanges: changes,
		Wire:       wireFromState(nextSt, level, now),
	}
}
