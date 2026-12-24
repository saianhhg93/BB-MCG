// Sends what a wing operation changed, in the order both clients need: silver, spent stacks, new items, the wing
// itself, then the stats of the wearer and the pet, and last the look for everyone on the map. The clients have no
// onUpdateItem: onChangeEquiptInst replaces the stored wing, and onRefreshPetProp the stats of the pet.
package wing

import (
	"context"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appwing "mcgame-server/internal/application/wing"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type ActivePetProvider interface {
	GetActivePet(ctx context.Context, charID int64) (*domainpet.Pet, error)
}

func (h *Handler) SetStatRefreshDeps(charService *appchar.Service, itemService *appitem.Service) {
	h.charService = charService
	h.itemService = itemService
}

func (h *Handler) SetPetProvider(provider ActivePetProvider) {
	h.petProvider = provider
}

func (h *Handler) finish(ctx *rtmp.RPCContext, charID int64, outcome *appwing.Outcome, opErr error, failed interface{}) interface{} {
	if opErr != nil {
		h.log.Warn("Wing operation failed", zap.Int64("char_id", charID), zap.Error(opErr))
	}
	h.push(ctx, charID, outcome)
	if outcome == nil || outcome.Response == nil {
		return failed
	}
	return outcome.Response
}

func (h *Handler) push(ctx *rtmp.RPCContext, charID int64, outcome *appwing.Outcome) {
	if outcome == nil || ctx == nil || ctx.Connection == nil {
		return
	}
	conn := ctx.Connection
	if outcome.Char != nil {
		_ = conn.SendCallback("onUPP", map[string]interface{}{"moneyBind": outcome.Char.MoneyBind, "money": outcome.Char.Money})
	}
	rtmputils.SendInventoryChanges(conn, outcome.Stacks)
	for _, added := range outcome.Added {
		_ = conn.SendCallback("onAddCharactorSlot", h.wingService.ClientDTO(added))
	}
	if outcome.TempBag {
		h.pushTempBag(ctx, charID)
	}
	if outcome.Wing != nil {
		_ = conn.SendCallback("onChangeEquiptInst", h.wingService.ClientDTO(outcome.Wing))
		if outcome.Wing.SlotType == domainitem.SlotTypeEquipped {
			h.pushWingStatRefresh(ctx, charID)
			if outcome.PetFeathers {
				h.pushPetRefresh(ctx, charID)
			}
			if !h.isWingHidden(ctx, charID, outcome) {
				h.broadcastWingOn(ctx, charID, outcome.LookCode)
			}
		}
	}
	if outcome.Notice != "" {
		_ = conn.SendCallback("onSystemMidMsg", outcome.Notice)
	}
}

func (h *Handler) isWingHidden(ctx *rtmp.RPCContext, charID int64, outcome *appwing.Outcome) bool {
	if outcome != nil && outcome.Char != nil {
		return appitem.WingHiddenFromCharacter(outcome.Char)
	}
	if h.charService == nil || ctx == nil {
		return false
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return false
	}
	return appitem.WingHiddenFromCharacter(char)
}

func (h *Handler) pushTempBag(ctx *rtmp.RPCContext, charID int64) {
	if h.charService == nil || h.itemService == nil {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	items, err := h.itemService.GetAllItems(ctx.Context, charID)
	if err != nil {
		return
	}
	_ = ctx.Connection.SendCallback("updateTempBags", h.itemService.BuildTBagPayload(char, items))
}

func (h *Handler) pushPetRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h.petProvider == nil {
		return
	}
	pet, err := h.petProvider.GetActivePet(ctx.Context, charID)
	if err != nil || pet == nil {
		return
	}
	rtmputils.SendPetPropRefresh(ctx.Connection, pet)
}

func (h *Handler) pushWingStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if ctx == nil || ctx.Connection == nil || h.charService == nil || h.itemService == nil || charID <= 0 {
		return
	}
	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	h.itemService.ApplyCharacterElementState(ctx.Context, char)
	h.itemService.ApplyCharacterMakerSetState(ctx.Context, char)
	bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, char.ID)
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	_ = ctx.Connection.SendCallback("onInitViewProp", h.charService.BuildViewPropertiesWithEquipment(char, bonuses))
}

func (h *Handler) broadcastWingOn(ctx *rtmp.RPCContext, charID, resCode int64) {
	if ctx == nil || ctx.Connection == nil || resCode <= 0 {
		return
	}
	payload := map[string]interface{}{
		"cid":     charID,
		"resCode": resCode,
	}
	_ = ctx.Connection.SendCallback("onWingOn", payload)
	if h.sceneManager == nil {
		return
	}
	roomID, _ := ctx.Connection.GetSceneInfo()
	if roomID > 0 {
		h.sceneManager.BroadcastToScene(ctx.Connection.GetChannelID(), roomID, ctx.ConnID, "onWingOn", payload)
	}
}
