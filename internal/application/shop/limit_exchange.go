// Shop extensions for limited-time shop items, treasure/crit purchases, award-to-goldBind exchange, PM cert exchange, and PM jewel exchange.
package shop

import (
	"context"
	"errors"
	"sort"
	"strconv"
	"time"

	domainauth "mcgame-server/internal/domain/auth"
	"mcgame-server/internal/domain/character"
	domainfishing "mcgame-server/internal/domain/fishing"
	pkgitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
)

const (
	awardPointPerGoldBind = int64(10)
	pmCertExpPerUnit      = int64(1000)
	pmCertDaysPerUnit     = 30
)

type ExchangeAwardGoldBindResult struct {
	CostAwardPoints int64
	NewGoldBind     int64
	NewAwardPoints  int64
}

type PMCertExchangeResult struct {
	NExp     int64
	DaysLeft int
	PMLevel  int
	GoldLeft int64
}

type PMJewelExchangeResult struct {
	Flag       bool
	FinalNum   int
	FinalName  string
	RemovedID  int64
	RemovedSID int
	AddedItem  *pkgitem.Item
}

func (s *shopService) GetLimitTimeShop(_ context.Context, _ int64) (map[string]interface{}, error) {
	out := map[string]interface{}{}
	if s.gameDataRec == nil {
		return out, nil
	}
	now := gametime.Now()
	nowSec := float64(now.Unix())
	endSec := float64(now.Add(24 * time.Hour).Unix())
	var matching []*models.ShopSlotTemplate
	for _, sid := range []int{35, 36, 41, 65, 66, 67, 70, 81, 88, 89, 109} {
		if !ShopIsEnabled(s.gameDataRec, sid) {
			continue
		}
		for _, slot := range s.gameDataRec.GetShopSlotsBySid(sid) {
			if slot != nil && int(slot.St) == 3 && SlotIsEnabled(s.gameDataRec, slot) {
				matching = append(matching, slot)
			}
		}
	}
	sort.Slice(matching, func(i, j int) bool {
		if int(matching[i].Position) == int(matching[j].Position) {
			return matching[i].ID < matching[j].ID
		}
		return int(matching[i].Position) < int(matching[j].Position)
	})
	for idx, slot := range matching {
		maxNum := int(slot.Amount)
		if maxNum <= 0 {
			maxNum = 99
		}
		gold, money, point, _, _ := EffectiveSlotComponents(slot, now)
		slotStartSec := nowSec
		if slot.SaleStartAt != nil {
			slotStartSec = float64(slot.SaleStartAt.Unix())
		}
		slotEndSec := endSec
		if slot.SaleEndAt != nil {
			slotEndSec = float64(slot.SaleEndAt.Unix())
		}
		out[strconv.Itoa(idx+1)] = map[string]interface{}{
			"id":        slot.ID,
			"sid":       int(slot.Sid),
			"tid":       int(slot.Type),
			"type":      int(slot.Type),
			"itemId":    int(slot.ItemID),
			"num":       maxNum,
			"remain":    maxNum,
			"amount":    maxNum,
			"maxNum":    maxNum,
			"buyNum":    0,
			"limitNu":   maxNum,
			"gold":      gold,
			"money":     money,
			"point":     point,
			"q":         int(slot.Quality),
			"bind":      0,
			"flag":      0,
			"startTime": slotStartSec,
			"endTime":   slotEndSec,
		}
	}
	return out, nil
}

func (s *shopService) BuyLimitTimeItem(ctx context.Context, characterID int64, shopSlotID int, amount int) (*BuyResult, error) {
	if amount <= 0 {
		amount = 1
	}
	return s.BuySystemItem(ctx, characterID, shopSlotID, amount)
}

func (s *shopService) BuySpecialGoldItem(ctx context.Context, characterID int64, templateID int, amount int, unitGold int64) (*BuyResult, error) {
	if s.charRepo == nil || s.itemService == nil {
		return nil, errors.New("shop dependencies not initialized")
	}
	if amount <= 0 {
		amount = 1
	}
	if amount > maxShopPurchaseAmount || templateID <= 0 {
		return nil, errors.New("invalid purchase request")
	}
	if domainfishing.IsContestItem(templateID, false) {
		return nil, ErrContestItemOnly
	}

	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil || char == nil {
		return nil, errors.New("character not found")
	}

	var itemName string
	var itemKind int
	itType := pkgitem.ItemTypeMaterial
	price := unitGold
	if s.gameDataRec != nil {
		if tpl := s.gameDataRec.GetItem(templateID); tpl != nil {
			itemName = tpl.Name
			itemKind = int(tpl.Kind)
			itType = pkgitem.ItemType(tpl.Type)
			if price <= 0 && tpl.Gold > 0 {
				price = int64(tpl.Gold)
			}
		}
	}
	if price <= 0 {
		price = 10
	}
	totalCost, ok := mulInt64Checked(price, int64(amount))
	if !ok || totalCost <= 0 {
		return nil, errors.New("purchase cost overflow")
	}
	if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, totalCost); err != nil {
		return nil, err
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	created, err := s.itemService.AddItem(ctx, characterID, templateID, itType, amount)
	if err != nil {
		_, _ = char.AddBasicCurrency(character.BasicCurrencyGold, totalCost)
		_ = s.charRepo.Update(ctx, char)
		return nil, err
	}

	var itemData map[string]interface{}
	var addedDTOs []map[string]interface{}
	if created != nil {
		dto := created.ToDTO()
		dto["name"] = itemName
		dto["itemKind"] = itemKind
		itemData = dto
		addedDTOs = []map[string]interface{}{dto}
	}

	return &BuyResult{
		NewMoney:      char.Gold,
		Cost:          totalCost,
		CurrencyType:  4,
		ItemData:      itemData,
		AddedItemDTOs: addedDTOs,
	}, nil
}

func (s *shopService) ExchangeAwardToGoldBind(
	ctx context.Context,
	accountRepo domainauth.AccountRepository,
	accountID uuid.UUID,
	characterID int64,
	goldBindAmount int64,
) (*ExchangeAwardGoldBindResult, error) {
	if goldBindAmount <= 0 || goldBindAmount > maxShopPurchaseAmount {
		return nil, errors.New("invalid exchange amount")
	}
	if accountRepo == nil || s.charRepo == nil {
		return nil, errors.New("repositories not initialized")
	}
	cost, ok := mulInt64Checked(goldBindAmount, awardPointPerGoldBind)
	if !ok || cost <= 0 || cost > 1000000000 {
		return nil, errors.New("exchange cost overflow")
	}
	account, err := accountRepo.FindByID(ctx, accountID)
	if err != nil || account == nil {
		return nil, errors.New("account not found")
	}
	if int64(account.Gold) < cost {
		return nil, errors.New("not enough award points")
	}
	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil || char == nil {
		return nil, errors.New("character not found")
	}

	prevAccountGold := account.Gold
	account.Gold -= int(cost)
	if err := accountRepo.Update(ctx, account); err != nil {
		return nil, err
	}
	newGoldBind, added := char.AddBasicCurrency(character.BasicCurrencyGoldBind, goldBindAmount)
	if !added {
		account.Gold = prevAccountGold
		_ = accountRepo.Update(ctx, account)
		return nil, errors.New("gold bind limit exceeded")
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		account.Gold = prevAccountGold
		_ = accountRepo.Update(ctx, account)
		return nil, err
	}
	return &ExchangeAwardGoldBindResult{
		CostAwardPoints: cost,
		NewGoldBind:     newGoldBind,
		NewAwardPoints:  int64(account.Gold),
	}, nil
}

func (s *shopService) PMCertExchange(ctx context.Context, characterID int64, certType int, count int) (*PMCertExchangeResult, error) {
	if s.charRepo == nil {
		return nil, errors.New("character repository not initialized")
	}
	if count <= 0 {
		count = 1
	}
	if count > 120 {
		return nil, errors.New("invalid exchange count")
	}
	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil || char == nil {
		return nil, errors.New("character not found")
	}
	goldCost, ok := mulInt64Checked(int64(count), 10)
	if !ok || goldCost <= 0 {
		return nil, errors.New("exchange cost overflow")
	}
	if _, err := char.DeductBasicCurrency(character.BasicCurrencyGold, goldCost); err != nil {
		return nil, err
	}

	now := gametime.Now()
	if char.VIPType <= certType {
		char.VIPType = certType
		if char.VIPType <= 0 {
			char.VIPType = 1
		}
	}
	baseTime := now
	if char.VIPExpiresAt != nil && char.VIPExpiresAt.After(now) {
		baseTime = *char.VIPExpiresAt
	}
	newExpTime := baseTime.Add(time.Duration(count*pmCertDaysPerUnit) * 24 * time.Hour)
	char.VIPExpiresAt = &newExpTime
	char.PMExp += int64(count) * pmCertExpPerUnit
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	daysLeft := int(newExpTime.Sub(now).Hours() / 24)
	if daysLeft < 0 {
		daysLeft = 0
	}
	return &PMCertExchangeResult{
		NExp:     char.PMExp,
		DaysLeft: daysLeft,
		PMLevel:  char.CurrentPMLevel(now),
		GoldLeft: char.Gold,
	}, nil
}

func (s *shopService) PMJewelExchange(ctx context.Context, characterID int64, sid int, targetTemplateID int) (*PMJewelExchangeResult, error) {
	if s.itemService == nil || s.gameDataRec == nil {
		return nil, errors.New("dependencies not initialized")
	}
	if targetTemplateID <= 0 {
		return nil, errors.New("invalid target gem template")
	}

	srcType, srcIdx := pkgitem.ParseSID(sid)
	items, err := s.itemService.GetAllItems(ctx, characterID)
	if err != nil {
		return nil, err
	}
	var srcItem *pkgitem.Item
	for _, it := range items {
		if it != nil && it.SlotType == srcType && it.SlotIndex == srcIdx {
			srcItem = it
			break
		}
	}
	if srcItem == nil || srcItem.StackCount <= 0 {
		return nil, errors.New("source gem not found")
	}

	srcTpl := s.gameDataRec.GetItem(srcItem.TemplateID)
	dstTpl := s.gameDataRec.GetItem(targetTemplateID)
	if srcTpl == nil || dstTpl == nil || int(srcTpl.Kind) != int(dstTpl.Kind) {
		return nil, errors.New("incompatible jewel templates")
	}

	count := srcItem.StackCount
	bound := srcItem.IsBound
	oldID := srcItem.ID
	oldSID := srcItem.CalculateSID()
	if _, err := s.itemService.DropItem(ctx, characterID, srcItem.ID); err != nil {
		return nil, err
	}
	added, err := s.itemService.AddItemWithBind(ctx, characterID, targetTemplateID, pkgitem.ItemType(dstTpl.Type), count, bound)
	if err != nil {
		_, _ = s.itemService.AddItemWithBind(ctx, characterID, srcItem.TemplateID, srcItem.ItemType, count, bound)
		return nil, err
	}

	return &PMJewelExchangeResult{
		Flag:       true,
		FinalNum:   count,
		FinalName:  dstTpl.Name,
		RemovedID:  oldID,
		RemovedSID: oldSID,
		AddedItem:  added,
	}, nil
}
