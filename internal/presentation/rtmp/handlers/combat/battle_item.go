// Open-sourced by BaoLT

// Battle item handler bridges the combat domain ItemHandler interface
// with the application item service for in-battle item usage. The seedless
// melon restores half as much in battle, as its text says.
package combat

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"

	"go.uber.org/zap"
)

const seedlessMelonID = 3829

type battleItemHandler struct {
	ctx         context.Context
	charID      int64
	itemService *appitem.Service
	gameData    *gamedata.Manager
	logger      *zap.Logger
}

func newBattleItemHandler(
	ctx context.Context,
	charID int64,
	itemService *appitem.Service,
	gameData *gamedata.Manager,
	logger *zap.Logger,
) *battleItemHandler {
	return &battleItemHandler{
		ctx:         ctx,
		charID:      charID,
		itemService: itemService,
		gameData:    gameData,
		logger:      logger,
	}
}

func (h *battleItemHandler) ExecuteItemUse(req combatdomain.ItemUseRequest) combatdomain.ItemUseResult {
	if !req.BattleActive || req.OwnerID <= 0 || req.Target == nil {
		h.logger.Warn("Battle item use: invalid request",
			zap.Int("item_id", req.ItemID),
			zap.Bool("battle_active", req.BattleActive))
		return combatdomain.ItemUseResult{}
	}

	it, err := h.itemService.GetItemByID(h.ctx, req.OwnerID, int64(req.ItemID))
	if err != nil || it == nil {
		h.logger.Warn("Battle item use: item not found",
			zap.Int64("owner_id", req.OwnerID),
			zap.Int("item_id", req.ItemID),
			zap.Error(err))
		return combatdomain.ItemUseResult{}
	}
	if it.SlotType != domainitem.SlotTypeBag || it.StackCount <= 0 {
		return combatdomain.ItemUseResult{}
	}

	sid := it.CalculateSID()
	slotType := int(it.SlotType)
	slotIndex := it.SlotIndex

	if buffSpec, buffRounds := resolveCatchItemBuff(h.gameData, it.TemplateID); buffSpec != nil {
		if !req.OwnerAlive {
			return combatdomain.ItemUseResult{}
		}
		consumedItem, deleted, consumeErr := h.itemService.ConsumeItemStackByID(h.ctx, req.OwnerID, it.ID, 1)
		if consumeErr != nil {
			h.logger.Warn("Battle catch item use: failed to consume",
				zap.Int("item_id", req.ItemID),
				zap.Error(consumeErr))
			return combatdomain.ItemUseResult{}
		}
		return combatdomain.ItemUseResult{
			Buff:         buffSpec,
			BuffRounds:   buffRounds,
			ApplyToOwner: true,
			Consumed:     true,
			InventoryChange: &combatdomain.ItemInventoryChange{
				OwnerID:    req.OwnerID,
				ItemID:     consumedItem.ID,
				SID:        sid,
				SlotType:   slotType,
				SlotIndex:  slotIndex,
				StackCount: consumedItem.StackCount,
				Deleted:    deleted,
			},
		}
	}

	if !it.IsConsumable() {
		h.logger.Debug("Battle item use: item not consumable",
			zap.Int("item_id", req.ItemID),
			zap.Int("template_id", it.TemplateID))
		return combatdomain.ItemUseResult{}
	}

	hpAmount, mpAmount, spAmount := h.resolveHealAmounts(it.TemplateID, req.Target)
	if hpAmount <= 0 && mpAmount <= 0 && spAmount <= 0 {
		h.logger.Debug("Battle item use: no heal effect",
			zap.Int("item_id", req.ItemID),
			zap.Int("template_id", it.TemplateID))
		return combatdomain.ItemUseResult{}
	}

	consumedItem, deleted, consumeErr := h.itemService.ConsumeItemStackByID(h.ctx, req.OwnerID, it.ID, 1)
	if consumeErr != nil {
		h.logger.Warn("Battle item use: failed to consume",
			zap.Int("item_id", req.ItemID),
			zap.Error(consumeErr))
		return combatdomain.ItemUseResult{}
	}

	h.logger.Info("Battle item used",
		zap.Int64("owner_id", req.OwnerID),
		zap.String("target_id", req.Target.ID),
		zap.Int("item_id", req.ItemID),
		zap.Int("hp_amount", hpAmount),
		zap.Int("mp_amount", mpAmount),
		zap.Int("sp_amount", spAmount))

	return combatdomain.ItemUseResult{
		HPRestored: hpAmount,
		MPRestored: mpAmount,
		SPRestored: spAmount,
		Consumed:   true,
		InventoryChange: &combatdomain.ItemInventoryChange{
			OwnerID:    req.OwnerID,
			ItemID:     consumedItem.ID,
			SID:        sid,
			SlotType:   slotType,
			SlotIndex:  slotIndex,
			StackCount: consumedItem.StackCount,
			Deleted:    deleted,
		},
	}
}

func (h *battleItemHandler) resolveHealAmounts(templateID int, target *combatdomain.Participant) (int, int, int) {
	hpAmount, mpAmount, _ := appitem.PotionAmounts(templateID, target.Level, target.MaxHP, target.MaxMP)
	spAmount, _ := appitem.SPPotionAmount(templateID)
	if templateID == seedlessMelonID {
		return hpAmount / 2, mpAmount / 2, spAmount / 2
	}
	return hpAmount, mpAmount, spAmount
}
