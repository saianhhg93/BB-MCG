// Goods of Thi Câu Cá never go through the ordinary shop paths: shop 90 is served by the contest itself, and the slots of other
// shops that list the same goods, or their bare template ids, are refused.
package shop

import (
	"context"
	"errors"

	domainfishing "mcgame-server/internal/domain/fishing"
	"mcgame-server/internal/gamedata/models"
)

var ErrContestItemOnly = errors.New("vật phẩm này chỉ có trong cuộc thi câu cá")

type FishingContestDesk interface {
	BuyContestItem(ctx context.Context, charID int64, slot *models.ShopSlotTemplate, amount int) (*BuyResult, error)
}

func (s *shopService) SetFishingContestDesk(desk FishingContestDesk) { s.fishingDesk = desk }

func sellsContestItem(slot *models.ShopSlotTemplate) bool {
	return slot != nil && domainfishing.IsContestItem(int(slot.ItemID), int(slot.Type) == 19)
}

func (s *shopService) buyContestItem(ctx context.Context, charID int64, slot *models.ShopSlotTemplate, amount int) (*BuyResult, error) {
	if s.fishingDesk == nil {
		return nil, ErrContestItemOnly
	}
	return s.fishingDesk.BuyContestItem(ctx, charID, slot, amount)
}
