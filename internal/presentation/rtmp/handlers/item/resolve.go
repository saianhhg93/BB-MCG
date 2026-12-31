// "Phân giải" page: equResolve(equSlotId, md5 of the secondary password) destroys green or better gear and gives back the
// materials of its recipe, all bound. Material color = display color - 1, an excellent purple piece keeps purple
// (EQUIPTFUNCPANEL_S[63], the client previews the same numbers). Everything must fit in the bag or nothing happens.
package item

import (
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	gamedatamodels "mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	noticeResolveWorn  = "Hãy tháo trang bị trước khi phân giải!"
	noticeResolveColor = "Chỉ có trang bị xanh lá trở lên mới có thể phân giải!"
	purpleDisplayColor = 3
	excellentPrefix    = 5
)

func resolveMaterialColor(gear *domainitem.Item) (int, bool) {
	display := domainitem.EquipmentDisplayColorFromColorCode(changePrefixCurrentColorCode(gear))
	if display < 1 {
		return 0, false
	}
	prefix := domainitem.ResolveEquipmentPrefixType(gear.Properties["preNameType"], gear.ColorCode)
	if display == purpleDisplayColor && prefix == excellentPrefix {
		return display, true
	}
	return display - 1, true
}

func resolveGrants(tpl *gamedatamodels.EquiptTemplateTemplate, color int) []appitem.BagGrant {
	requirements := buildCraftRequirements(tpl)
	grants := make([]appitem.BagGrant, 0, len(requirements))
	for _, requirement := range requirements {
		grants = append(grants, appitem.BagGrant{
			TemplateID: requirement.templateID,
			ItemType:   domainitem.ItemTypeConsumable,
			Count:      requirement.requiredNum,
			IsBound:    true,
			ColorCode:  color,
		})
	}
	return grants
}

func (h *Handler) EquResolve(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	equipID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	passHash, ok := args[1].(string)
	if !ok || passHash == "" {
		return nil, nil
	}
	if err := rtmputils.VerifySecondaryPassword(ctx.Context, h.accountRepo, ctx.AccountID, passHash); err != nil {
		if notifyErr := rtmputils.NotifySecondaryPasswordFailure(ctx.Connection); notifyErr != nil {
			h.logger.Error("EquResolve: failed to notify password failure", zap.Error(notifyErr))
		}
		return nil, nil
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	refuse := func(notice string) (interface{}, error) {
		h.notify(ctx, notice)
		return nil, nil
	}
	gear, tpl := table.gear(equipID)
	if gear == nil || !appitem.IsRemodelGear(tpl) {
		return refuse(noticeCraftWrongItems)
	}
	if gear.SlotType != domainitem.SlotTypeBag {
		return refuse(noticeResolveWorn)
	}
	if gear.Guarded() {
		return refuse(pkgerrors.ErrItemGuarded.Error())
	}
	color, ok := resolveMaterialColor(gear)
	if !ok {
		return refuse(noticeResolveColor)
	}
	grants := resolveGrants(tpl, color)
	if len(grants) == 0 {
		return refuse(noticeCraftWrongItems)
	}
	if !table.take(gear.ID, 1) {
		return nil, nil
	}
	if err := table.ledger.Room(ctx.Context, grants...); err != nil {
		table.cancel(noticeCraftBagFull, nil)
		return nil, nil
	}
	for _, grant := range grants {
		if _, ok := table.give(grant); !ok {
			return nil, nil
		}
	}
	table.finish(nil)
	h.logger.Info("EquResolve: equipment disassembled",
		zap.Int64("char_id", table.charID), zap.Int64("equip_id", equipID), zap.Int("template_id", gear.TemplateID), zap.Int("material_color", color))
	return true, nil
}
