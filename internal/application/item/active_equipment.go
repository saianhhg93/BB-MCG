// Active (non-expired) equipped item helpers.
package item

import (
	"context"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"
)

func IsEquipmentExpiredAt(it *domainitem.Item, now time.Time) bool {
	return domainitem.IsExpiredAt(it, now.UnixMilli())
}

func IsEquipmentExpired(it *domainitem.Item) bool {
	return IsEquipmentExpiredAt(it, gametime.Now())
}

func (s *Service) GetActiveEquipment(ctx context.Context, charID int64) ([]*domainitem.Item, error) {
	items, err := s.GetEquipment(ctx, charID)
	if err != nil {
		return nil, err
	}
	now := s.now()
	active := make([]*domainitem.Item, 0, len(items))
	for _, it := range items {
		if it == nil || IsEquipmentExpiredAt(it, now) {
			continue
		}
		active = append(active, it)
	}
	return active, nil
}
