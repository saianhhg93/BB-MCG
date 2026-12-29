// Atomic Start operation for multi-dungeon auto completion with ordered checks and reverse rollback.
package autodungeon

import (
	"context"
	"fmt"
	"sort"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type StartResult struct {
	OK         bool
	Message    string
	Char       *domainchar.Character
	BagChanges appitem.LedgerChanges
	Wire       map[string]interface{}
}

func (s *Service) itemTemplate(templateID int) *models.ItemTemplateTemplate {
	if s.itemTemplates == nil {
		return nil
	}
	return s.itemTemplates.GetItem(templateID)
}

func (s *Service) selectTicket(items []*domainitem.Item, templateID int, checkExpiry bool, nowMs int64) (*domainitem.Item, bool, bool) {
	candidates := make([]*domainitem.Item, 0, len(items))
	for _, it := range items {
		if it == nil || it.TemplateID != templateID || it.StackCount <= 0 {
			continue
		}
		if it.SlotType != domainitem.SlotTypeBag && it.SlotType != domainitem.SlotTypeQuestBag {
			continue
		}
		candidates = append(candidates, it)
	}
	sort.Slice(candidates, func(i, j int) bool {
		if candidates[i].SlotType != candidates[j].SlotType {
			return candidates[i].SlotType == domainitem.SlotTypeBag
		}
		if candidates[i].SlotIndex != candidates[j].SlotIndex {
			return candidates[i].SlotIndex < candidates[j].SlotIndex
		}
		return candidates[i].ID < candidates[j].ID
	})
	tpl := s.itemTemplate(templateID)
	foundExpired := false
	for _, it := range candidates {
		if checkExpiry {
			if ms := appitem.ResolveItemExpiryMs(it, tpl); ms > 0 && ms <= nowMs {
				foundExpired = true
				continue
			}
		}
		return it, true, false
	}
	return nil, false, foundExpired
}

func selectBagItem(items []*domainitem.Item, templateID int) (*domainitem.Item, bool) {
	for _, it := range items {
		if it != nil && it.TemplateID == templateID && it.StackCount > 0 && it.SlotType == domainitem.SlotTypeBag {
			return it, true
		}
	}
	return nil, false
}

func (s *Service) Start(ctx context.Context, charID int64, tid int) StartResult {
	unlock := s.lockChar(charID)
	defer unlock()
	now := s.nowFn()
	today := gametime.DayKey(now)

	entry, msg, ok := Lookup(tid)
	if !ok {
		return StartResult{Message: msg}
	}
	spec, ok := entry.DungeonSpec()
	if !ok {
		return StartResult{Message: "Không tìm thấy cấu hình phụ bản."}
	}
	if s.charRepo == nil || charID <= 0 {
		return StartResult{Message: "Không thể truy cập dữ liệu nhân vật."}
	}
	ch, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || ch == nil {
		return StartResult{Message: "Không thể đọc thông tin nhân vật."}
	}

	st, loaded, err := s.loadState(ctx, charID, now)
	if err != nil {
		return StartResult{Message: "Không thể đọc trạng thái tự động hoàn thành."}
	}
	if advanceState(st, now) && loaded {
		if saveErr := s.saveState(ctx, charID, st); saveErr != nil {
			s.logger.Error("autodungeon start advance saveState failed", zap.Int64("char_id", charID), zap.Error(saveErr))
			return StartResult{Message: "Không thể cập nhật trạng thái tự động hoàn thành."}
		}
	}

	if hasDungeonKey(st, entry.DungeonKey) {
		return StartResult{Message: "Phụ bản này đang chạy, đang chờ hoặc chưa nhận thưởng.", Wire: wireFromState(st, ch.Level, now)}
	}
	if ch.Level < spec.MinLevel {
		return StartResult{Message: fmt.Sprintf("Cần đạt cấp %d để tự động hoàn thành %s.", spec.MinLevel, spec.Name), Wire: wireFromState(st, ch.Level, now)}
	}
	if s.runs != nil {
		if _, inRun := s.runs.ActiveRunForChar(charID); inRun {
			return StartResult{Message: "Không thể bắt đầu khi đang ở trong phiên phụ bản.", Wire: wireFromState(st, ch.Level, now)}
		}
	}
	if s.store == nil {
		return StartResult{Message: "Hệ thống tự động hoàn thành chưa sẵn sàng.", Wire: wireFromState(st, ch.Level, now)}
	}
	cleared, err := s.store.HasClearedDungeon(ctx, charID, entry.DungeonKey, entry.Difficulty)
	if err != nil {
		return StartResult{Message: "Không thể kiểm tra lịch sử vượt phụ bản.", Wire: wireFromState(st, ch.Level, now)}
	}
	if !cleared {
		return StartResult{Message: "Bạn phải từng vượt boss cuối phụ bản này bằng tay trước.", Wire: wireFromState(st, ch.Level, now)}
	}
	if st.StartedToday >= DailyStartLimit {
		return StartResult{Message: "Hôm nay đã đạt giới hạn 5 lần tự động hoàn thành.", Wire: wireFromState(st, ch.Level, now)}
	}
	if s.runs != nil {
		rewarded, rErr := s.runs.RewardedToday(ctx, spec, []int64{charID})
		if rErr != nil {
			return StartResult{Message: "Không thể kiểm tra lượt thưởng hôm nay.", Wire: wireFromState(st, ch.Level, now)}
		}
		if len(rewarded) > 0 {
			return StartResult{Message: "Hôm nay bạn đã nhận thưởng phụ bản này.", Wire: wireFromState(st, ch.Level, now)}
		}
	}

	if entry.SilverCost > 0 && ch.MoneyBind+ch.Money < entry.SilverCost {
		return StartResult{Message: "Không đủ bạc để tự động hoàn thành.", Wire: wireFromState(st, ch.Level, now)}
	}
	freeQuota := FreeQuotaForLevel(ch.Level)
	useFree := st.FreeUsed < freeQuota

	var ticketItem *domainitem.Item
	var bookItem *domainitem.Item
	if s.itemSvc != nil {
		allItems, iErr := s.itemSvc.GetAllItems(ctx, charID)
		if iErr != nil {
			return StartResult{Message: "Không thể kiểm tra vật phẩm trong túi.", Wire: wireFromState(st, ch.Level, now)}
		}
		if spec.TicketID > 0 {
			var found, expired bool
			ticketItem, found, expired = s.selectTicket(allItems, spec.TicketID, spec.CheckTicketExpiry, now.UnixMilli())
			if expired {
				return StartResult{Message: fmt.Sprintf("[%s] đã hết hạn.", spec.TicketName), Wire: wireFromState(st, ch.Level, now)}
			}
			if !found {
				return StartResult{Message: fmt.Sprintf("Thiếu [%s] để tự động hoàn thành.", spec.TicketName), Wire: wireFromState(st, ch.Level, now)}
			}
		}
		if !useFree {
			var found bool
			bookItem, found = selectBagItem(allItems, BookTemplateID)
			if !found {
				return StartResult{Message: "Đã hết lượt miễn phí, cần Sách Tự Động Hoàn Thành Phụ Bản.", Wire: wireFromState(st, ch.Level, now)}
			}
		}
	} else if !useFree || spec.TicketID > 0 {
		return StartResult{Message: "Hệ thống vật phẩm chưa sẵn sàng.", Wire: wireFromState(st, ch.Level, now)}
	}

	reserved, err := s.store.ReserveAutoDungeon(ctx, charID, entry.DungeonKey, today)
	if err != nil {
		return StartResult{Message: "Không thể giữ suất phụ bản hôm nay.", Wire: wireFromState(st, ch.Level, now)}
	}
	if !reserved {
		return StartResult{Message: "Hôm nay bạn đã nhận thưởng phụ bản này.", Wire: wireFromState(st, ch.Level, now)}
	}
	releaseSlot := func() {
		if _, rErr := s.store.ReleaseAutoDungeon(ctx, charID, entry.DungeonKey, today); rErr != nil {
			s.logger.Error("autodungeon release reservation rollback failed", zap.Int64("char_id", charID), zap.String("dungeon", entry.DungeonKey), zap.Error(rErr))
		}
	}

	var ledger *appitem.Ledger
	unlockItems := s.lockItemChar(charID)
	if s.itemSvc != nil && (ticketItem != nil || bookItem != nil) {
		ledger = s.itemSvc.OpenLedger(charID)
		if ticketItem != nil {
			if tErr := ledger.Take(ctx, ticketItem.ID, 1); tErr != nil {
				_ = ledger.Undo(ctx)
				unlockItems()
				releaseSlot()
				return StartResult{Message: "Không thể trừ vé vào cửa.", Wire: wireFromState(st, ch.Level, now)}
			}
		}
		if bookItem != nil {
			if bErr := ledger.Take(ctx, bookItem.ID, 1); bErr != nil {
				_ = ledger.Undo(ctx)
				unlockItems()
				releaseSlot()
				return StartResult{Message: "Không thể trừ Sách Tự Động Hoàn Thành Phụ Bản.", Wire: wireFromState(st, ch.Level, now)}
			}
		}
	}
	rollbackItems := func() {
		if ledger != nil {
			if uErr := ledger.Undo(ctx); uErr != nil {
				s.logger.Error("autodungeon item rollback failed", zap.Int64("char_id", charID), zap.Error(uErr))
			}
		}
		unlockItems()
	}

	freshChar, fErr := s.charRepo.FindByID(ctx, charID)
	if fErr != nil || freshChar == nil {
		rollbackItems()
		releaseSlot()
		return StartResult{Message: "Không thể đọc thông tin nhân vật.", Wire: wireFromState(st, ch.Level, now)}
	}

	paid := PaymentRecord{
		UsedFree: useFree,
		UsedBook: !useFree,
	}
	if ticketItem != nil {
		paid.TicketTemplate = spec.TicketID
	}
	chCopy := freshChar.Clone()
	if entry.SilverCost > 0 {
		if chCopy.MoneyBind+chCopy.Money < entry.SilverCost {
			rollbackItems()
			releaseSlot()
			return StartResult{Message: "Không đủ bạc để tự động hoàn thành.", Wire: wireFromState(st, freshChar.Level, now)}
		}
		bindUse := entry.SilverCost
		if bindUse > chCopy.MoneyBind {
			bindUse = chCopy.MoneyBind
		}
		if bindUse > 0 {
			if _, err := chCopy.DeductBasicCurrency(domainchar.BasicCurrencyMoneyBind, bindUse); err != nil {
				rollbackItems()
				releaseSlot()
				return StartResult{Message: "Không đủ bạc để tự động hoàn thành.", Wire: wireFromState(st, freshChar.Level, now)}
			}
		}
		normUse := entry.SilverCost - bindUse
		if normUse > 0 {
			if _, err := chCopy.DeductBasicCurrency(domainchar.BasicCurrencyMoney, normUse); err != nil {
				rollbackItems()
				releaseSlot()
				return StartResult{Message: "Không đủ bạc để tự động hoàn thành.", Wire: wireFromState(st, freshChar.Level, now)}
			}
		}
		paid.MoneyBind = bindUse
		paid.Money = normUse
	}
	if err := s.charRepo.Update(ctx, chCopy); err != nil {
		rollbackItems()
		releaseSlot()
		return StartResult{Message: "Không thể trừ bạc, vui lòng thử lại.", Wire: wireFromState(st, freshChar.Level, now)}
	}

	reward := dungeonrun.CalcFinalRewardForSpec(spec, entry.Difficulty, freshChar.Level, s.rollFn)
	item := TaskItem{
		TID:        tid,
		ReserveDay: today,
		Reward:     reward,
		Paid:       paid,
	}
	nextSt := cloneState(st)
	if useFree {
		nextSt.FreeUsed++
	}
	nextSt.StartedToday++
	if nextSt.Active == nil {
		item.StartMs = now.UnixMilli()
		nextSt.Active = &item
	} else {
		nextSt.Queue = append(nextSt.Queue, item)
	}

	if err := s.saveState(ctx, charID, nextSt); err != nil {
		if rErr := s.refundCurrencyDelta(ctx, charID, paid.MoneyBind, paid.Money, 0); rErr != nil {
			s.logger.Error("autodungeon silver rollback failed", zap.Int64("char_id", charID), zap.Error(rErr))
		}
		rollbackItems()
		releaseSlot()
		return StartResult{Message: "Không thể lưu trạng thái, đã hoàn lại toàn bộ phí.", Wire: wireFromState(st, freshChar.Level, now)}
	}

	var changes appitem.LedgerChanges
	if ledger != nil {
		changes = ledger.Drain()
	}
	unlockItems()
	return StartResult{
		OK:         true,
		Char:       chCopy,
		BagChanges: changes,
		Wire:       wireFromState(nextSt, chCopy.Level, now),
	}
}
