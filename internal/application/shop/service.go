package shop

import (
	"context"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"sync"

	"mcgame-server/internal/application/item"
	domainauth "mcgame-server/internal/domain/auth"
	"mcgame-server/internal/domain/character"
	pkgitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type GuildContributionSync interface {
	SyncMemberContributionDelta(ctx context.Context, charID int64, normalDelta, donateDelta int64, countInTotal bool) error
}

// ShopService handles business logic for NPC and system shops.
type ShopService interface {
	BuyItem(ctx context.Context, characterID int64, shopSlotID int, amount int) (*BuyResult, error)
	BuyWorldCupItem(ctx context.Context, characterID int64, shopSlotID, templateID int) (*BuyResult, error)
	BuySystemItem(ctx context.Context, characterID int64, shopSlotID int, amount int) (*BuyResult, error)
	BuySystemItemMulti(ctx context.Context, characterID int64, purchases []PurchaseRequest) (*BuySystemItemMultiResult, error)
	GetVIPShopConfig(ctx context.Context, characterID int64) (*VIPShopConfigResult, error)
	RefreshVIPShopConfig(ctx context.Context, characterID int64) (*VIPShopConfigResult, error)
	BuyVIPShopItem(ctx context.Context, characterID int64, shopSlotID int, amount int) (*VIPShopPurchaseResult, error)
	SellItem(ctx context.Context, characterID int64, inventoryItemID int64) (*SellResult, error)
	ExchangeItem(ctx context.Context, characterID int64, creditID string, amount int) (*ExchangeResult, error)
	RepairItems(ctx context.Context, characterID int64, repairType int) (*RepairResult, error)
	GetUpdateLimit(ctx context.Context, characterID int64) (*UpdateLimitResult, error)
	GetShopAwardStr(ctx context.Context, characterID int64) (string, error)
	ChangeMoneyType(ctx context.Context, characterID int64, moneyType int) (*ChangeMoneyTypeResult, error)
	GetLimitTimeShop(ctx context.Context, characterID int64) (map[string]interface{}, error)
	BuyLimitTimeItem(ctx context.Context, characterID int64, shopSlotID int, amount int) (*BuyResult, error)
	BuySpecialGoldItem(ctx context.Context, characterID int64, templateID int, amount int, unitGold int64) (*BuyResult, error)
	ExchangeAwardToGoldBind(ctx context.Context, accountRepo domainauth.AccountRepository, accountID uuid.UUID, characterID int64, goldBindAmount int64) (*ExchangeAwardGoldBindResult, error)
	PMCertExchange(ctx context.Context, characterID int64, certType int, count int) (*PMCertExchangeResult, error)
	PMJewelExchange(ctx context.Context, characterID int64, sid int, targetTemplateID int) (*PMJewelExchangeResult, error)
	SetCharacterRepository(repo character.Repository)
	SetGameDataManager(mgr *gamedata.Manager)
	SetItemService(svc *item.Service)
	SetVIPShopRepository(repo VIPShopRepository)
	SetGuildContributionSync(sync GuildContributionSync)
	SetLogger(logger *zap.Logger)
	SetFishingContestDesk(desk FishingContestDesk)
	AddShopGate(shopID int, isOpen func() bool)
}

type shopService struct {
	charRepo    character.Repository
	gameDataRec *gamedata.Manager
	itemService *item.Service
	vipShopRepo VIPShopRepository
	contribSync GuildContributionSync
	fishingDesk FishingContestDesk
	eventGates  map[int]func() bool
	logger      *zap.Logger
	vipMu       sync.Mutex
	vipBuyLocks sync.Map
	vipDynamic  []vipShopDynamicEntry
}

func NewService() ShopService {
	return &shopService{
		vipDynamic: make([]vipShopDynamicEntry, 0, vipShopDynamicLimit),
	}
}

func (s *shopService) SetVIPShopRepository(repo VIPShopRepository) {
	s.vipShopRepo = repo
}

func (s *shopService) SetGuildContributionSync(sync GuildContributionSync) {
	s.contribSync = sync
}

func (s *shopService) SetLogger(logger *zap.Logger) {
	s.logger = logger
}

func (s *shopService) SetGameDataManager(mgr *gamedata.Manager) {
	s.gameDataRec = mgr
}

func (s *shopService) SetItemService(svc *item.Service) {
	s.itemService = svc
}

const maxShopPurchaseAmount = 99999

func mulInt64Checked(a, b int64) (int64, bool) {
	if a < 0 || b < 0 {
		return 0, false
	}
	if a == 0 || b == 0 {
		return 0, true
	}
	if a > math.MaxInt64/b {
		return 0, false
	}
	return a * b, true
}

func addInt64Checked(a, b int64) (int64, bool) {
	if a < 0 || b < 0 {
		return 0, false
	}
	if a > math.MaxInt64-b {
		return 0, false
	}
	return a + b, true
}

func (s *shopService) BuyItem(ctx context.Context, characterID int64, shopSlotID int, amount int) (*BuyResult, error) {
	if amount <= 0 || amount > maxShopPurchaseAmount {
		return nil, errors.New("invalid purchase amount")
	}
	if s.charRepo == nil {
		return nil, errors.New("character repository not initialized")
	}
	if s.gameDataRec == nil {
		return nil, errors.New("game data manager not initialized")
	}
	if s.itemService == nil {
		return nil, errors.New("item service not initialized")
	}

	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil {
		return nil, err
	}

	shopSlot, err := s.resolveSystemShopSlot(shopSlotID)
	if err != nil {
		return nil, err
	}
	if int(shopSlot.Sid) > 0 && !ShopIsEnabled(s.gameDataRec, int(shopSlot.Sid)) {
		return nil, ErrShopClosed
	}
	if !s.isEventShopOpen(int(shopSlot.Sid)) {
		return nil, ErrShopClosed
	}
	if !SlotIsEnabled(s.gameDataRec, shopSlot) {
		return nil, ErrShopSlotDisabled
	}
	if sellsContestItem(shopSlot) {
		return s.buyContestItem(ctx, characterID, shopSlot, amount)
	}

	// 2. Identify Item Type & Template
	var itemName string
	var itemKind int
	var itemTableType int // 29 or 19
	var itType pkgitem.ItemType
	var itemTpl *models.ItemTemplateTemplate    // For fallback pricing
	var equipTpl *models.EquiptTemplateTemplate // For equipment

	// Logic: TBL_SHOP_SLOT.type: 19 = TBL_EQUIPT_TEMPLATE, other = TBL_ITEM_TEMPLATE
	if int(shopSlot.Type) == 19 {
		// --- EQUIPMENT ---
		equipTpl = s.gameDataRec.GetEquipment(int(shopSlot.ItemID))
		if equipTpl == nil {
			return nil, errors.New("equipment template not found")
		}
		itemName = equipTpl.Name
		itemKind = int(equipTpl.Kind)
		itemTableType = 19
		itType = pkgitem.ItemTypeEquipment

	} else {
		// --- STANDARD ITEM ---
		itemTpl = s.gameDataRec.GetItem(int(shopSlot.ItemID))
		if itemTpl == nil {
			return nil, errors.New("item template not found")
		}
		itemName = itemTpl.Name
		itemKind = int(itemTpl.Kind)
		itemTableType = 29

		// Determine internal ItemType based on ItemTemplate Kind
		itType = pkgitem.ItemTypeConsumable
		if itemKind == 1 {
			itType = pkgitem.ItemTypeEquipment
		}
	}

	// 3. Calculate Cost and Currency Type
	var cost int64
	var currencyType int
	var newMoney int64
	var normalContribSpent int64
	var donateContribSpent int64
	var spent []CurrencySpent

	effGold, effMoney, _, effPNum1, onSale := EffectiveSlotComponents(shopSlot, gametime.Now())
	shopGold := float64(effGold)
	shopMoney := float64(effMoney)

	if !onSale && shopGold == 0 && shopMoney == 0 {
		shopMoney = npcSlotTemplateSilver(shopSlot, itemTpl)
	}

	if shopSlot.PType1 > 0 {
		currencyType = int(shopSlot.PType1)
		if effPNum1 <= 0 && !onSale {
			return nil, errors.New("invalid shop currency cost")
		}
		var ok bool
		cost, ok = mulInt64Checked(effPNum1, int64(amount))
		if !ok || (!onSale && cost <= 0) || cost < 0 || cost > math.MaxInt32 {
			return nil, errors.New("purchase cost overflow")
		}

		if cost > 0 {
			if err := char.DeductCurrency(currencyType, int(cost)); err != nil {
				return nil, err
			}
			if currencyType == character.CurrencyNormalContrib {
				normalContribSpent += cost
			} else if currencyType == character.CurrencyDonateContrib {
				donateContribSpent += cost
			}
		}
		spent = append(spent, currencySpent(char, currencyType, cost))
		newMoney = spent[0].Left
	} else if shopGold > 0 {
		if int(shopSlot.Gt) == 1 {
			currencyType = 4
		} else if char.SelectedGoldType == 3 || char.SelectedGoldType == 4 {
			currencyType = char.SelectedGoldType
		} else {
			currencyType = 3
		}

		var ok bool
		cost, ok = mulInt64Checked(int64(shopGold), int64(amount))
		if !ok || cost <= 0 {
			return nil, errors.New("purchase cost overflow")
		}

		switch currencyType {
		case 3: // GoldBind
			if char.GoldBind < cost {
				return nil, errors.New("not enough gold bound")
			}
			char.GoldBind -= cost
			newMoney = char.GoldBind
		case 4: // Gold
			if char.Gold < cost {
				return nil, errors.New("not enough gold")
			}
			char.Gold -= cost
			newMoney = char.Gold
		}
	} else if shopMoney > 0 {
		if int(shopSlot.Gt) == 1 {
			currencyType = 2
		} else if char.SelectedMoneyType == 1 || char.SelectedMoneyType == 2 {
			currencyType = char.SelectedMoneyType
		} else {
			currencyType = 1
		}

		var ok bool
		cost, ok = mulInt64Checked(int64(shopMoney), int64(amount))
		if !ok || cost <= 0 {
			return nil, errors.New("purchase cost overflow")
		}

		switch currencyType {
		case 1:
			if char.MoneyBind < cost {
				return nil, errors.New("not enough silver bound")
			}
			char.MoneyBind -= cost
			newMoney = char.MoneyBind
		case 2:
			if char.Money < cost {
				return nil, errors.New("not enough silver")
			}
			char.Money -= cost
			newMoney = char.Money
		}
	} else {
		return nil, errors.New("item has no price defined")
	}

	if shopSlot.PType2 > 0 {
		currencyType2 := int(shopSlot.PType2)
		if shopSlot.PNum2 <= 0 {
			return nil, errors.New("invalid secondary currency cost")
		}
		cost2, ok := mulInt64Checked(int64(shopSlot.PNum2), int64(amount))
		if !ok || cost2 <= 0 || cost2 > math.MaxInt32 {
			return nil, errors.New("secondary purchase cost overflow")
		}

		if err := char.DeductCurrency(currencyType2, int(cost2)); err != nil {
			return nil, err
		}
		if currencyType2 == character.CurrencyNormalContrib {
			normalContribSpent += cost2
		} else if currencyType2 == character.CurrencyDonateContrib {
			donateContribSpent += cost2
		}
		spent = append(spent, currencySpent(char, currencyType2, cost2))
	}

	colorCode := int(math.Ceil(shopSlot.Quality / 5))

	binded := (currencyType == 3 || currencyType == 1)
	beforeStacks, err := s.snapshotPurchaseBagStacks(ctx, characterID, int(shopSlot.ItemID), itType, binded)
	if err != nil {
		return nil, err
	}
	addedItem, err := s.itemService.AddItemWithBindAndColor(ctx, characterID, int(shopSlot.ItemID), itType, amount, binded, colorCode)
	if err != nil {
		return nil, err
	}
	addedItemDTOs, err := s.changedPurchaseBagDTOs(ctx, characterID, int(shopSlot.ItemID), itType, binded, beforeStacks)
	if err != nil {
		s.rollbackPurchases(ctx, characterID, []purchaseRollbackRecord{{templateID: int(shopSlot.ItemID), itemType: itType, isBound: binded, before: beforeStacks}})
		return nil, err
	}
	if itType == pkgitem.ItemTypeEquipment {
		itemName = pkgitem.FormatEquipmentDisplayNameForKind(itemName, addedItem.ColorCode, itemKind)
	}

	if err := s.charRepo.Update(ctx, char); err != nil {
		s.rollbackPurchases(ctx, characterID, []purchaseRollbackRecord{{templateID: int(shopSlot.ItemID), itemType: itType, isBound: binded, before: beforeStacks}})
		return nil, err
	}
	if s.contribSync != nil && (normalContribSpent > 0 || donateContribSpent > 0) {
		if syncErr := s.contribSync.SyncMemberContributionDelta(ctx, characterID, -normalContribSpent, -donateContribSpent, false); syncErr != nil && s.logger != nil {
			s.logger.Warn("Failed to sync shop contribution deduction",
				zap.Int64("character_id", characterID),
				zap.Int64("normal_spent", normalContribSpent),
				zap.Int64("donate_spent", donateContribSpent),
				zap.Error(syncErr))
		}
	}

	return &BuyResult{
		Spent:        spent,
		NewMoney:     newMoney,
		Cost:         cost,
		CurrencyType: currencyType,
		ItemData: map[string]interface{}{
			"i":  addedItem.TemplateID, // Template ID
			"q":  amount,               // Purchase quantity
			"s":  "",                   // Slot Index
			"c":  pkgitem.PopupNoticeColor(itType, addedItem.ColorCode),
			"t":  itemTableType, // TBL_ITEM_TEMPLATE or TBL_EQUIPT_TEMPLATE
			"n":  itemName,      // Name
			"tt": itemKind,      //Kind
		},
		AddedItemDTO:  addedItem.ToDTO(),
		AddedItemDTOs: addedItemDTOs,
	}, nil
}

func (s *shopService) BuySystemItem(ctx context.Context, characterID int64, shopSlotID int, amount int) (*BuyResult, error) {
	if amount <= 0 || amount > maxShopPurchaseAmount {
		return nil, errors.New("invalid purchase amount")
	}
	if s.charRepo == nil {
		return nil, errors.New("character repository not initialized")
	}
	if s.gameDataRec == nil {
		return nil, errors.New("game data manager not initialized")
	}
	if s.itemService == nil {
		return nil, errors.New("item service not initialized")
	}

	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil {
		return nil, err
	}

	shopSlot, err := s.resolveSystemShopSlot(shopSlotID)
	if err != nil {
		return nil, err
	}
	if int(shopSlot.Sid) > 0 && !ShopIsEnabled(s.gameDataRec, int(shopSlot.Sid)) {
		return nil, ErrShopClosed
	}
	if !s.isEventShopOpen(int(shopSlot.Sid)) {
		return nil, ErrShopClosed
	}
	if !SlotIsEnabled(s.gameDataRec, shopSlot) {
		return nil, ErrShopSlotDisabled
	}
	if sellsContestItem(shopSlot) {
		return nil, ErrContestItemOnly
	}

	// 2. Identify Item Type & Template
	var itemName string
	var itemKind int
	var itType pkgitem.ItemType
	var itemTpl *models.ItemTemplateTemplate
	var equipTpl *models.EquiptTemplateTemplate

	// Logic: TBL_SHOP_SLOT.type: 29 = TBL_ITEM_TEMPLATE, other = TBL_EQUIPT_TEMPLATE
	if int(shopSlot.Type) == 29 {
		// --- STANDARD ITEM ---
		itemTpl = s.gameDataRec.GetItem(int(shopSlot.ItemID))
		if itemTpl == nil {
			return nil, errors.New("item template not found")
		}
		itemName = itemTpl.Name
		itemKind = int(itemTpl.Kind)
		itType = pkgitem.ItemTypeConsumable
		if itemKind == 1 {
			itType = pkgitem.ItemTypeEquipment
		}
	} else {
		// --- EQUIPMENT ---
		equipTpl = s.gameDataRec.GetEquipment(int(shopSlot.ItemID))
		if equipTpl == nil {
			return nil, errors.New("equipment template not found")
		}
		itemName = equipTpl.Name
		itemKind = int(equipTpl.Kind)
		itType = pkgitem.ItemTypeEquipment
	}

	var cost int64
	var currencyType int
	var newMoney int64

	effGold, _, effPoint, _, onSale := EffectiveSlotComponents(shopSlot, gametime.Now())
	if shopSlot.Point > 0 {
		currencyType = 0
		var ok bool
		cost, ok = mulInt64Checked(effPoint, int64(amount))
		if !ok || (!onSale && cost <= 0) || cost < 0 || cost > math.MaxInt32 {
			return nil, errors.New("purchase cost overflow")
		}

		if int64(char.Honor) < cost {
			return nil, errors.New("not enough points")
		}
		char.Honor -= int(cost)
		newMoney = int64(char.Honor)
	} else {
		if int(shopSlot.Gt) == 1 {
			currencyType = 4
		} else {
			currencyType = char.SelectedGoldType
		}

		if currencyType != 3 && currencyType != 4 {
			currencyType = 3
		}

		costPerItem := effGold
		if !onSale && costPerItem <= 0 {
			return nil, errors.New("item has no price defined")
		}
		var ok bool
		cost, ok = mulInt64Checked(costPerItem, int64(amount))
		if !ok || (!onSale && cost <= 0) || cost < 0 {
			return nil, errors.New("purchase cost overflow")
		}

		switch currencyType {
		case 3:
			if char.GoldBind < cost {
				return nil, errors.New("not enough gold bind")
			}
			char.GoldBind -= cost
			newMoney = char.GoldBind
		case 4:
			if char.Gold < cost {
				return nil, errors.New("not enough gold")
			}
			char.Gold -= cost
			newMoney = char.Gold
		default:
			return nil, errors.New("system shop only accepts gold")
		}
	}

	colorCode := int(math.Ceil(shopSlot.Quality / 5))

	binded := (currencyType == 3)
	beforeStacks, err := s.snapshotPurchaseBagStacks(ctx, characterID, int(shopSlot.ItemID), itType, binded)
	if err != nil {
		return nil, err
	}
	addedItem, err := s.itemService.AddItemWithBindAndColor(ctx, characterID, int(shopSlot.ItemID), itType, amount, binded, colorCode)
	if err != nil {
		return nil, err
	}
	addedItemDTOs, err := s.changedPurchaseBagDTOs(ctx, characterID, int(shopSlot.ItemID), itType, binded, beforeStacks)
	if err != nil {
		s.rollbackPurchases(ctx, characterID, []purchaseRollbackRecord{{templateID: int(shopSlot.ItemID), itemType: itType, isBound: binded, before: beforeStacks}})
		return nil, err
	}
	if itType == pkgitem.ItemTypeEquipment {
		itemName = pkgitem.FormatEquipmentDisplayNameForKind(itemName, addedItem.ColorCode, itemKind)
	}

	if err := s.charRepo.Update(ctx, char); err != nil {
		s.rollbackPurchases(ctx, characterID, []purchaseRollbackRecord{{templateID: int(shopSlot.ItemID), itemType: itType, isBound: binded, before: beforeStacks}})
		return nil, err
	}

	// Determine table type for response
	itemTableType := 29
	if int(shopSlot.Type) != 29 {
		itemTableType = 19
	}

	return &BuyResult{
		NewMoney:     newMoney,
		Cost:         cost,
		CurrencyType: currencyType,
		ItemData: map[string]interface{}{
			"i":  addedItem.TemplateID, // Template ID
			"q":  amount,               // Purchase quantity
			"s":  "",                   // Slot Index
			"c":  pkgitem.PopupNoticeColor(itType, addedItem.ColorCode),
			"t":  itemTableType, // TBL_ITEM_TEMPLATE or TBL_EQUIPT_TEMPLATE
			"n":  itemName,      // Name
			"tt": itemKind,      //Kind
		},
		AddedItemDTO:  addedItem.ToDTO(),
		AddedItemDTOs: addedItemDTOs,
	}, nil
}

func (s *shopService) SellItem(ctx context.Context, characterID int64, inventoryItemID int64) (*SellResult, error) {
	if inventoryItemID <= 0 {
		return nil, errors.New("invalid inventory item id")
	}
	if s.charRepo == nil || s.itemService == nil {
		return nil, errors.New("shop dependencies not initialized")
	}
	it, err := s.itemService.GetItemByID(ctx, characterID, inventoryItemID)
	if err != nil || it == nil {
		return nil, errors.New("item not found")
	}
	if it.CharacterID != characterID || it.SlotType != pkgitem.SlotTypeBag || it.StackCount <= 0 {
		return nil, errors.New("item cannot be sold")
	}
	if it.Guarded() {
		return nil, pkgerrors.ErrItemGuarded
	}
	unitPrice := s.resolveSellUnitPrice(it)
	totalValue, ok := mulInt64Checked(unitPrice, int64(it.StackCount))
	if !ok || totalValue <= 0 {
		return nil, errors.New("sell value overflow")
	}
	slotSID := it.CalculateSID()
	qty := it.StackCount
	tplID := it.TemplateID
	itType := it.ItemType
	bound := it.IsBound
	colorCode := it.ColorCode
	if _, deleted, err := s.itemService.ConsumeItemStackByID(ctx, characterID, it.ID, qty); err != nil || !deleted {
		return nil, errors.New("failed to remove sold item")
	}
	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil || char == nil {
		_, _ = s.itemService.AddItemWithBindAndColor(ctx, characterID, tplID, itType, qty, bound, colorCode)
		return nil, errors.New("character not found")
	}
	newMoney, ok := char.AddBasicCurrency(character.BasicCurrencyMoney, totalValue)
	if !ok {
		_, _ = s.itemService.AddItemWithBindAndColor(ctx, characterID, tplID, itType, qty, bound, colorCode)
		return nil, errors.New("failed to add money")
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		_, _ = s.itemService.AddItemWithBindAndColor(ctx, characterID, tplID, itType, qty, bound, colorCode)
		return nil, err
	}
	return &SellResult{
		NewMoney: newMoney,
		SlotSID:  slotSID,
	}, nil
}

func (s *shopService) resolveSellUnitPrice(it *pkgitem.Item) int64 {
	if it == nil || s.itemService == nil {
		return 1
	}
	if it.ItemType == pkgitem.ItemTypeEquipment {
		if tpl := s.itemService.GetEquipmentTemplate(it.TemplateID); tpl != nil && tpl.Price > 1 {
			return int64(tpl.Price) / 2
		}
		return 1
	}
	if tpl := s.itemService.GetItemTemplate(it.TemplateID); tpl != nil && tpl.Price > 1 {
		return int64(tpl.Price) / 2
	}
	return 1
}

func (s *shopService) ExchangeItem(ctx context.Context, characterID int64, creditID string, amount int) (*ExchangeResult, error) {
	if amount <= 0 || amount > maxShopPurchaseAmount {
		return nil, errors.New("invalid exchange amount")
	}
	if s.charRepo == nil || s.itemService == nil || s.gameDataRec == nil {
		return nil, errors.New("shop dependencies not initialized")
	}
	cid, err := strconv.Atoi(strings.TrimSpace(creditID))
	if err != nil || cid <= 0 {
		return nil, errors.New("invalid credit id")
	}
	creditTpl := s.gameDataRec.GetCredit(cid)
	if creditTpl == nil || int(creditTpl.IsSell) == 0 || int(creditTpl.ItemID) <= 0 {
		return nil, ErrShopSlotDisabled
	}
	baseCNum1, baseCNum2, _ := EffectiveCreditCost(creditTpl, gametime.Now())
	need1, ok1 := mulInt64Checked(baseCNum1, int64(amount))
	need2, ok2 := mulInt64Checked(baseCNum2, int64(amount))
	if !ok1 || !ok2 {
		return nil, errors.New("exchange cost overflow")
	}
	if need1 > math.MaxInt || need2 > math.MaxInt {
		return nil, errors.New("exchange cost exceeds limit")
	}
	token1 := int(creditTpl.CType1)
	token2 := int(creditTpl.CType2)
	currKey1, isCurr1 := creditCurrencyKey(token1)
	_, isCurr2 := creditCurrencyKey(token2)

	var char *character.Character
	if isCurr1 || isCurr2 {
		char, err = s.charRepo.FindByID(ctx, characterID)
		if err != nil || char == nil {
			return nil, errors.New("character not found")
		}
		if isCurr1 && need1 > 0 && readCreditCurrency(char, token1) < int(need1) {
			return nil, errors.New("insufficient exchange points")
		}
		if isCurr2 && need2 > 0 && readCreditCurrency(char, token2) < int(need2) {
			return nil, errors.New("insufficient secondary exchange points")
		}
	}
	if !isCurr1 && token1 > 0 && need1 > 0 {
		have, err := s.itemService.CountCarriedItemsByTemplateID(ctx, characterID, token1)
		if err != nil || have < int(need1) {
			return nil, errors.New("insufficient exchange materials")
		}
	}
	if !isCurr2 && token2 > 0 && need2 > 0 {
		have, err := s.itemService.CountCarriedItemsByTemplateID(ctx, characterID, token2)
		if err != nil || have < int(need2) {
			return nil, errors.New("insufficient secondary exchange materials")
		}
	}
	freeSlots, err := s.itemService.GetBagRemainingSlots(ctx, characterID)
	if err != nil || freeSlots < 1 {
		return nil, errors.New("inventory is full")
	}
	if isCurr1 && need1 > 0 {
		addCreditCurrency(char, token1, -int(need1))
	} else if token1 > 0 && need1 > 0 {
		if _, err := s.itemService.ConsumeCarriedItemsByTemplateID(ctx, characterID, token1, int(need1)); err != nil {
			return nil, err
		}
	}
	if isCurr2 && need2 > 0 {
		addCreditCurrency(char, token2, -int(need2))
	} else if token2 > 0 && need2 > 0 {
		if _, err := s.itemService.ConsumeCarriedItemsByTemplateID(ctx, characterID, token2, int(need2)); err != nil {
			if isCurr1 && need1 > 0 {
				addCreditCurrency(char, token1, int(need1))
			} else if token1 > 0 && need1 > 0 {
				_, _ = s.itemService.AddItemWithBindAndColor(ctx, characterID, token1, pkgitem.ItemTypeMaterial, int(need1), false, 0)
			}
			return nil, err
		}
	}
	if (isCurr1 || isCurr2) && char != nil {
		if err := s.charRepo.Update(ctx, char); err != nil {
			return nil, err
		}
	}
	itType := pkgitem.ItemTypeMaterial
	itemTableType := 29
	if int(creditTpl.Type) == 19 {
		itType = pkgitem.ItemTypeEquipment
		itemTableType = 19
	} else if tpl := s.itemService.GetItemTemplate(int(creditTpl.ItemID)); tpl != nil {
		itType = pkgitem.ItemTypeConsumable
		if int(tpl.Kind) == 1 {
			itType = pkgitem.ItemTypeEquipment
		}
	}
	binded := int(creditTpl.Bind) > 0
	colorCode := int(math.Ceil(creditTpl.Quality / 5))
	refundAll := func() {
		if isCurr1 || isCurr2 {
			if isCurr1 && need1 > 0 {
				addCreditCurrency(char, token1, int(need1))
			}
			if isCurr2 && need2 > 0 {
				addCreditCurrency(char, token2, int(need2))
			}
			_ = s.charRepo.Update(ctx, char)
		}
		mat1, mat2 := token1, token2
		if isCurr1 {
			mat1 = 0
		}
		if isCurr2 {
			mat2 = 0
		}
		s.refundExchangeTokens(ctx, characterID, mat1, int(need1), mat2, int(need2))
	}
	beforeStacks, err := s.snapshotPurchaseBagStacks(ctx, characterID, int(creditTpl.ItemID), itType, binded)
	if err != nil {
		refundAll()
		return nil, err
	}
	addedItem, err := s.itemService.AddItemWithBindAndColor(ctx, characterID, int(creditTpl.ItemID), itType, amount, binded, colorCode)
	if err != nil {
		refundAll()
		return nil, err
	}
	addedItemDTOs, err := s.changedPurchaseBagDTOs(ctx, characterID, int(creditTpl.ItemID), itType, binded, beforeStacks)
	if err != nil {
		s.rollbackPurchases(ctx, characterID, []purchaseRollbackRecord{{templateID: int(creditTpl.ItemID), itemType: itType, isBound: binded, before: beforeStacks}})
		refundAll()
		return nil, err
	}
	points := 0
	currencyKey := "cbM"
	if isCurr1 && char != nil {
		points = readCreditCurrency(char, token1)
		currencyKey = currKey1
	} else if c2, charErr := s.charRepo.FindByID(ctx, characterID); charErr == nil && c2 != nil {
		points = c2.AchillesMedal
	}
	return &ExchangeResult{
		NewPoints:   points,
		CurrencyKey: currencyKey,
		ItemData: map[string]interface{}{
			"t": itemTableType,
			"i": addedItem.TemplateID,
			"q": amount,
			"s": "",
			"c": pkgitem.PopupNoticeColor(itType, addedItem.ColorCode),
		},
		AddedItemDTOs: addedItemDTOs,
	}, nil
}

func (s *shopService) refundExchangeTokens(ctx context.Context, charID int64, t1, n1, t2, n2 int) {
	if t1 > 0 && n1 > 0 {
		_, _ = s.itemService.AddItemWithBindAndColor(ctx, charID, t1, pkgitem.ItemTypeMaterial, n1, false, 0)
	}
	if t2 > 0 && n2 > 0 {
		_, _ = s.itemService.AddItemWithBindAndColor(ctx, charID, t2, pkgitem.ItemTypeMaterial, n2, false, 0)
	}
}

func (s *shopService) RepairItems(ctx context.Context, characterID int64, repairType int) (*RepairResult, error) {
	if s.itemService == nil {
		return nil, errors.New("item service not initialized")
	}

	result, err := s.itemService.RepairAll(ctx, characterID)
	if err != nil {
		return nil, err
	}

	return &RepairResult{
		NewMoney: result.NewMoney,
	}, nil
}

func (s *shopService) GetUpdateLimit(_ context.Context, _ int64) (*UpdateLimitResult, error) {
	return &UpdateLimitResult{
		DayDict:   make(map[string]int),
		WeekDict:  make(map[string]int),
		MonthDict: make(map[string]int),
		TotalDict: make(map[string]int),
	}, nil
}

func (s *shopService) GetShopAwardStr(_ context.Context, _ int64) (string, error) {
	return "", nil
}

func (s *shopService) ChangeMoneyType(ctx context.Context, characterID int64, moneyType int) (*ChangeMoneyTypeResult, error) {
	if s.charRepo == nil {
		return nil, errors.New("character repository not initialized")
	}

	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil {
		return nil, err
	}

	switch moneyType {
	case 1, 2:
		char.SelectedMoneyType = moneyType
	case 3, 4:
		char.SelectedGoldType = moneyType
	default:
		return nil, errors.New("invalid money type")
	}
	if err := s.charRepo.Update(ctx, char); err != nil {
		return nil, err
	}

	return &ChangeMoneyTypeResult{
		Flag: true,
		Num:  moneyType,
	}, nil
}

func (s *shopService) SetCharacterRepository(repo character.Repository) {
	s.charRepo = repo
}

func (s *shopService) BuySystemItemMulti(ctx context.Context, characterID int64, purchases []PurchaseRequest) (*BuySystemItemMultiResult, error) {
	if len(purchases) == 0 || len(purchases) > 100 {
		return nil, errors.New("invalid purchase list")
	}
	if s.charRepo == nil {
		return nil, errors.New("character repository not initialized")
	}
	if s.gameDataRec == nil {
		return nil, errors.New("game data manager not initialized")
	}
	if s.itemService == nil {
		return nil, errors.New("item service not initialized")
	}

	char, err := s.charRepo.FindByID(ctx, characterID)
	if err != nil {
		return nil, err
	}

	// 2. Prepare Transaction Data
	var itemsToAdd []struct {
		Slot     *models.ShopSlotTemplate
		ItemTpl  *models.ItemTemplateTemplate
		EquipTpl *models.EquiptTemplateTemplate
		ItemName string
		ItemKind int
		Amount   int
		Cost     int64
		PType    int // 0=Point, 3/4=Gold/GoldBind
	}

	totalGold := int64(0)
	totalGoldBind := int64(0)
	totalPoint := int64(0)

	// Default Gold Currency Type preference
	goldType := char.SelectedGoldType
	if goldType != 3 && goldType != 4 {
		goldType = 3
	}

	// 3. Validation & Cost Calculation Loop
	for _, req := range purchases {
		if req.Amount <= 0 || req.Amount > maxShopPurchaseAmount {
			return nil, errors.New("invalid purchase amount")
		}
		shopSlot, err := s.resolveSystemShopSlot(req.ShopSlotID)
		if err != nil {
			return nil, err
		}
		if int(shopSlot.Sid) > 0 && !ShopIsEnabled(s.gameDataRec, int(shopSlot.Sid)) {
			return nil, ErrShopClosed
		}
		if !s.isEventShopOpen(int(shopSlot.Sid)) {
			return nil, ErrShopClosed
		}
		if !SlotIsEnabled(s.gameDataRec, shopSlot) {
			return nil, ErrShopSlotDisabled
		}
		if sellsContestItem(shopSlot) {
			return nil, ErrContestItemOnly
		}

		var itemTpl *models.ItemTemplateTemplate
		var equipTpl *models.EquiptTemplateTemplate
		var itemName string
		var itemKind int

		if int(shopSlot.Type) == 29 {
			itemTpl = s.gameDataRec.GetItem(int(shopSlot.ItemID))
			if itemTpl == nil {
				return nil, fmt.Errorf("item template %d not found", int(shopSlot.ItemID))
			}
			itemName = itemTpl.Name
			itemKind = int(itemTpl.Kind)
		} else {
			equipTpl = s.gameDataRec.GetEquipment(int(shopSlot.ItemID))
			if equipTpl == nil {
				return nil, fmt.Errorf("equipment template %d not found", int(shopSlot.ItemID))
			}
			itemName = equipTpl.Name
			itemKind = int(equipTpl.Kind)
		}

		var cost int64
		var pType int

		effGold, _, effPoint, _, onSale := EffectiveSlotComponents(shopSlot, gametime.Now())
		if shopSlot.Point > 0 {
			var ok bool
			cost, ok = mulInt64Checked(effPoint, int64(req.Amount))
			if !ok || (!onSale && cost <= 0) || cost < 0 {
				return nil, errors.New("purchase cost overflow")
			}
			totalPoint, ok = addInt64Checked(totalPoint, cost)
			if !ok || totalPoint > math.MaxInt32 {
				return nil, errors.New("purchase cost overflow")
			}
			pType = 0
		} else {
			if !onSale && effGold <= 0 {
				return nil, errors.New("item has no price defined")
			}
			itemGoldType := goldType
			if int(shopSlot.Gt) == 1 {
				itemGoldType = 4
			}
			var ok bool
			cost, ok = mulInt64Checked(effGold, int64(req.Amount))
			if !ok || (!onSale && cost <= 0) || cost < 0 {
				return nil, errors.New("purchase cost overflow")
			}
			if itemGoldType == 3 {
				totalGoldBind, ok = addInt64Checked(totalGoldBind, cost)
			} else {
				totalGold, ok = addInt64Checked(totalGold, cost)
			}
			if !ok {
				return nil, errors.New("purchase cost overflow")
			}
			pType = itemGoldType
		}

		itemsToAdd = append(itemsToAdd, struct {
			Slot     *models.ShopSlotTemplate
			ItemTpl  *models.ItemTemplateTemplate
			EquipTpl *models.EquiptTemplateTemplate
			ItemName string
			ItemKind int
			Amount   int
			Cost     int64
			PType    int
		}{shopSlot, itemTpl, equipTpl, itemName, itemKind, req.Amount, cost, pType})
	}

	// 4. Check Balances
	if int64(char.Honor) < totalPoint {
		return nil, errors.New("not enough points")
	}
	if char.GoldBind < totalGoldBind {
		return nil, errors.New("not enough gold bind")
	}
	if char.Gold < totalGold {
		return nil, errors.New("not enough gold")
	}

	// 5. Execution: Deduct & Add Items
	// Deduct
	char.Honor -= int(totalPoint)
	char.GoldBind -= totalGoldBind
	char.Gold -= totalGold

	var resultItems []map[string]interface{}
	var resultDTOs []map[string]interface{}
	rollbacks := make([]purchaseRollbackRecord, 0, len(itemsToAdd))

	for _, item := range itemsToAdd {
		itType := pkgitem.ItemTypeConsumable
		if int(item.Slot.Type) == 19 || item.ItemKind == 1 {
			itType = pkgitem.ItemTypeEquipment
		}

		colorCode := int(math.Ceil(item.Slot.Quality / 5))

		binded := (item.PType == 3)
		beforeStacks, err := s.snapshotPurchaseBagStacks(ctx, char.ID, int(item.Slot.ItemID), itType, binded)
		if err != nil {
			s.rollbackPurchases(ctx, char.ID, rollbacks)
			return nil, err
		}
		addedItem, err := s.itemService.AddItemWithBindAndColor(ctx, char.ID, int(item.Slot.ItemID), itType, item.Amount, binded, colorCode)
		if err != nil {
			s.rollbackPurchases(ctx, char.ID, rollbacks)
			return nil, fmt.Errorf("failed to add item %d: %v", int(item.Slot.ItemID), err)
		}
		rollbacks = append(rollbacks, purchaseRollbackRecord{
			templateID: int(item.Slot.ItemID),
			itemType:   itType,
			isBound:    binded,
			before:     beforeStacks,
		})
		addedItemDTOs, err := s.changedPurchaseBagDTOs(ctx, char.ID, int(item.Slot.ItemID), itType, binded, beforeStacks)
		if err != nil {
			s.rollbackPurchases(ctx, char.ID, rollbacks)
			return nil, err
		}

		displayName := item.ItemName
		if itType == pkgitem.ItemTypeEquipment {
			displayName = pkgitem.FormatEquipmentDisplayNameForKind(displayName, addedItem.ColorCode, item.ItemKind)
		}

		itemTableType := 29
		if int(item.Slot.Type) != 29 {
			itemTableType = 19
		}

		resultItems = append(resultItems, map[string]interface{}{
			"i":  addedItem.TemplateID,
			"q":  item.Amount,
			"s":  "",
			"c":  pkgitem.PopupNoticeColor(itType, addedItem.ColorCode),
			"t":  itemTableType,
			"n":  displayName,
			"tt": item.ItemKind,
		})
		resultDTOs = append(resultDTOs, addedItemDTOs...)
	}

	if err := s.charRepo.Update(ctx, char); err != nil {
		s.rollbackPurchases(ctx, char.ID, rollbacks)
		return nil, err
	}

	var newMoney int64
	var currencyType int
	if totalGold > 0 {
		newMoney = char.Gold
		currencyType = 4
	} else if totalGoldBind > 0 {
		newMoney = char.GoldBind
		currencyType = 3
	} else {
		newMoney = int64(char.Honor)
		currencyType = 0
	}

	return &BuySystemItemMultiResult{
		Success:       true,
		Items:         resultItems,
		AddedItemDTOs: resultDTOs,
		NewMoney:      newMoney,
		CurrencyType:  currencyType,
	}, nil
}
