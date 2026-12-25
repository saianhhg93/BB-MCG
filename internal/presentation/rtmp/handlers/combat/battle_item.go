// Open-sourced by BaoLT

// Battle item handler bridges the combat domain ItemHandler interface
// with the application item service for in-battle item usage. The seedless
// melon restores half as much in battle, as its text says.
package combat

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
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

func (h *battleItemHandler) ExecuteItemUse(ownerID int64, target *combatdomain.Participant, itemID int) (int, int, int, bool) {
	if ownerID <= 0 || target == nil {
		h.logger.Warn("Battle item use: could not resolve owner",
			zap.Int("item_id", itemID))
		return 0, 0, 0, false
	}

	it, err := h.itemService.GetItemByID(h.ctx, ownerID, int64(itemID))
	if err != nil || it == nil {
		h.logger.Warn("Battle item use: item not found",
			zap.Int64("owner_id", ownerID),
			zap.Int("item_id", itemID),
			zap.Error(err))
		return 0, 0, 0, false
	}

	if !it.IsConsumable() {
		h.logger.Debug("Battle item use: item not consumable",
			zap.Int("item_id", itemID),
			zap.Int("template_id", it.TemplateID))
		return 0, 0, 0, false
	}

	hpAmount, mpAmount, spAmount := h.resolveHealAmounts(it.TemplateID, target)
	if hpAmount <= 0 && mpAmount <= 0 && spAmount <= 0 {
		h.logger.Debug("Battle item use: no heal effect",
			zap.Int("item_id", itemID),
			zap.Int("template_id", it.TemplateID))
		return 0, 0, 0, false
	}

	if err := h.itemService.ConsumeItemByID(h.ctx, ownerID, int64(itemID)); err != nil {
		h.logger.Warn("Battle item use: failed to consume",
			zap.Int("item_id", itemID),
			zap.Error(err))
		return 0, 0, 0, false
	}

	h.logger.Info("Battle item used",
		zap.Int64("owner_id", ownerID),
		zap.String("target_id", target.ID),
		zap.Int("item_id", itemID),
		zap.Int("hp_amount", hpAmount),
		zap.Int("mp_amount", mpAmount),
		zap.Int("sp_amount", spAmount))

	return hpAmount, mpAmount, spAmount, true
}

func (h *battleItemHandler) resolveHealAmounts(templateID int, target *combatdomain.Participant) (int, int, int) {
	hpAmount, mpAmount, _ := appitem.PotionAmounts(templateID, target.Level, target.MaxHP, target.MaxMP)
	spAmount, _ := appitem.SPPotionAmount(templateID)
	if templateID == seedlessMelonID {
		return hpAmount / 2, mpAmount / 2, spAmount / 2
	}
	return hpAmount, mpAmount, spAmount
}
