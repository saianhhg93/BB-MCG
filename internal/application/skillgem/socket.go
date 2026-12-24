// Setting and removing a skill gem. The book is spent when it is set and comes back when it is taken out or replaced;
// clients ask no confirmation, so nothing may be lost. "data" (the stone seal map) must be in every success: H5 replaces
// its seal state with it.
package skillgem

import (
	"context"
	"strconv"
	"sync"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	refuseSlot   = 1
	refuseLocked = 2
	refusePiece  = 3
	refuseBook   = 4
	refuseClass  = 5
	refuseTwice  = 6
)

func refuse(reason int) map[string]interface{} {
	return map[string]interface{}{"flag": false, "type": reason}
}

func (s *Service) lockCharacter(charID int64) func() {
	value, _ := s.locks.LoadOrStore(charID, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func isGemSlot(equipSid int) bool {
	return equipSid == 3 || equipSid == 7
}

func (s *Service) resolveBookItem(ctx context.Context, charID, rowID int64, isTempBag bool) (*domainitem.Item, error) {
	if !isTempBag {
		it, err := s.itemService.GetItemByID(ctx, charID, rowID)
		if err != nil || it.SlotType != domainitem.SlotTypeBag {
			return nil, pkgerrors.ErrItemNotFound
		}
		return it, nil
	}
	allItems, err := s.itemService.GetAllItems(ctx, charID)
	if err != nil {
		return nil, err
	}
	matches := []func(*domainitem.Item) bool{
		func(it *domainitem.Item) bool { return it.SlotIndex == int(rowID) },
		func(it *domainitem.Item) bool { return it.CalculateSID() == int(rowID) },
		func(it *domainitem.Item) bool { return it.ID == rowID },
	}
	for _, match := range matches {
		for _, it := range allItems {
			if it != nil && it.SlotType == domainitem.SlotTypeTempBag && match(it) {
				return it, nil
			}
		}
	}
	return nil, pkgerrors.ErrItemNotFound
}

func (s *Service) Set(ctx context.Context, charID int64, equipSid int, rowID int64, isTempBag bool) (map[string]interface{}, *appitem.Ledger, error) {
	if !isGemSlot(equipSid) {
		return refuse(refuseSlot), nil, nil
	}
	if s.stoneSealService == nil || s.charRepo == nil || s.itemService == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	defer s.lockCharacter(charID)()
	stoneSealData, err := s.stoneSealService.GetData(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	if !isStoneSealUnlocked(stoneSealData, equipSid) {
		return refuse(refuseLocked), nil, nil
	}
	if !s.hasValidEquippedTarget(ctx, charID, equipSid) {
		return refuse(refusePiece), nil, nil
	}
	bookItem, err := s.resolveBookItem(ctx, charID, rowID, isTempBag)
	if err != nil || bookItem.StackCount < 1 {
		return refuse(refuseBook), nil, nil
	}
	_, byTid := s.buildBooks()
	book, exists := byTid[bookItem.TemplateID]
	if !exists {
		return refuse(refuseBook), nil, nil
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil || char == nil {
		return nil, nil, pkgerrors.ErrNotFound
	}
	if book.Cls > 0 && book.Cls == char.ClassID {
		return refuse(refuseClass), nil, nil
	}
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	for _, key := range []string{"3", "7"} {
		if held, ok := gems[key].(map[string]interface{}); ok && toIntVal(held["tid"]) == book.Tid {
			return refuse(refuseTwice), nil, nil
		}
	}
	slotKey := strconv.Itoa(equipSid)
	replaced, hadGem := heldBook(gems[slotKey])
	entry := map[string]interface{}{"tid": book.Tid, "sid": book.Sid, "level": book.Level, "on": true, "bind": bookItem.IsBound}
	ledger := s.itemService.OpenLedger(charID)
	if err := ledger.Take(ctx, bookItem.ID, 1); err != nil {
		return refuse(refuseBook), nil, nil
	}
	gems[slotKey] = entry
	return s.commit(ctx, charID, gems, stoneSealData, ledger, replaced, hadGem)
}

func (s *Service) Remove(ctx context.Context, charID int64, equipSid int) (map[string]interface{}, *appitem.Ledger, error) {
	if !isGemSlot(equipSid) {
		return refuse(refuseSlot), nil, nil
	}
	if s.stoneSealService == nil || s.itemService == nil {
		return nil, nil, pkgerrors.ErrSystemError
	}
	defer s.lockCharacter(charID)()
	stoneSealData, err := s.stoneSealService.GetData(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	gems, err := s.loadGemsState(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	slotKey := strconv.Itoa(equipSid)
	book, hadGem := heldBook(gems[slotKey])
	if !hadGem {
		return refuse(refuseLocked), nil, nil
	}
	delete(gems, slotKey)
	return s.commit(ctx, charID, gems, stoneSealData, s.itemService.OpenLedger(charID), book, true)
}

func heldBook(raw interface{}) (appitem.BagGrant, bool) {
	entry, ok := raw.(map[string]interface{})
	if !ok || toIntVal(entry["tid"]) <= 0 {
		return appitem.BagGrant{}, false
	}
	bound, known := entry["bind"].(bool)
	return appitem.BagGrant{TemplateID: toIntVal(entry["tid"]), ItemType: domainitem.ItemTypeMaterial, Count: 1, IsBound: bound || !known}, true
}

func (s *Service) commit(ctx context.Context, charID int64, gems, stoneSealData map[string]interface{}, ledger *appitem.Ledger, back appitem.BagGrant, giveBack bool) (map[string]interface{}, *appitem.Ledger, error) {
	var err error
	if giveBack {
		if err = ledger.Room(ctx, back); err == nil {
			_, err = ledger.Give(ctx, back)
		}
	}
	if err == nil {
		s.annotateGemEntries(ctx, charID, gems, stoneSealData)
		err = s.saveGemsState(ctx, charID, gems)
	}
	if err != nil {
		if undoErr := ledger.Undo(ctx); undoErr != nil {
			s.log.Error("skill gem undo failed", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return nil, ledger, err
	}
	return map[string]interface{}{"flag": true, "gems": gems, "data": stoneSealData}, ledger, nil
}
