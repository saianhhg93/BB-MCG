// Turns the item guard on and off. Every way an item leaves a character asks Guarded first; guard_paths_test.go lists them all.
package item

import (
	"context"

	domainitem "mcgame-server/internal/domain/item"
	pkgerrors "mcgame-server/pkg/errors"
)

const (
	refuseGuardKind   = Refusal("Chỉ có thể bảo vệ trang bị trong túi đồ!")
	refuseGuardExpiry = Refusal("Không thể bảo vệ món có hạn sử dụng!")
)

func (s *Service) ToggleGuard(ctx context.Context, charID, itemID int64) (*domainitem.Item, error) {
	defer s.LockCharacter(charID)()
	it, err := s.GetItemByID(ctx, charID, itemID)
	if err != nil {
		return nil, err
	}
	if !it.IsEquipment() || it.SlotType != domainitem.SlotTypeBag {
		return nil, refuseGuardKind
	}
	gear := it.Clone()
	on := !gear.Guarded()
	if ms, expires := ParseInstanceExpiryMs(gear.Properties); on && expires && ms > 0 {
		return nil, refuseGuardExpiry
	}
	gear.SetGuarded(on)
	return gear, s.SaveEquipment(ctx, charID, gear)
}

func refuseGuarded(it *domainitem.Item) error {
	if it.Guarded() {
		return pkgerrors.ErrItemGuarded
	}
	return nil
}
