// Open-sourced by BaoLT

// "Chữ ký" page: changeName(equSlotId, materialRef, tempBagFlag) signs bound purple or better gear with the player's
// name for one level 4 or better material and 10000 silver or bound silver (EQUIPTFUNCPANEL_S[50]).
package item

import (
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	gamedatamodels "mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	changeNameMoneyCost     int64 = 10000
	changeNameMaterialLevel       = 4
	purpleColorCode               = 4
)

type changeRequest struct {
	equipID int64
	ref     craftMaterialRef
}

func parseChangeRequest(args []interface{}) (changeRequest, bool) {
	if len(args) < 3 {
		return changeRequest{}, false
	}
	equipID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return changeRequest{}, false
	}
	idx, ok := parseFlexibleInt64(args[1])
	if !ok {
		return changeRequest{}, false
	}
	tempBag, ok := parseFlexibleBool(args[2])
	if !ok {
		return changeRequest{}, false
	}
	return changeRequest{equipID: equipID, ref: craftMaterialRef{idx: idx, tempBagFlag: tempBag}}, true
}

func (t *craftTable) boundGear(equipID int64, minColor int) (*domainitem.Item, *gamedatamodels.EquiptTemplateTemplate, string) {
	gear, tpl := t.gear(equipID)
	if gear == nil || !appitem.IsRemodelGear(tpl) {
		return nil, nil, noticeCraftWrongItems
	}
	if !gear.IsBound {
		return nil, nil, noticeCraftNeedBound
	}
	if changePrefixCurrentColorCode(gear) < minColor {
		return nil, nil, noticeCraftNeedPurple
	}
	return gear, tpl, ""
}

func (t *craftTable) recipeMaterial(ref craftMaterialRef, templateID, minLevel int) *domainitem.Item {
	it := t.material(ref)
	if it == nil || templateID <= 0 || it.TemplateID != templateID || craftMaterialLevel(t.h.gameData, it) < minLevel {
		return nil
	}
	return it
}

func (h *Handler) ChangeName(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	request, ok := parseChangeRequest(args)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	fail := map[string]interface{}{"f": false}
	gear, tpl, notice := table.boundGear(request.equipID, purpleColorCode)
	if notice != "" {
		h.notify(ctx, notice)
		return fail, nil
	}
	material := table.recipeMaterial(request.ref, int(tpl.RequireItem3), changeNameMaterialLevel)
	if material == nil {
		h.notify(ctx, noticeCraftWrongItems)
		return fail, nil
	}
	gear.Properties["maker"] = table.char.Name
	if !table.take(material.ID, 1) || !table.payMoney(changeNameMoneyCost) || !table.save(gear) {
		return fail, nil
	}
	table.finish(gear)
	h.logger.Info("ChangeName: equipment signed", zap.Int64("char_id", table.charID), zap.Int64("equip_id", request.equipID))

	return map[string]interface{}{
		"f":  true,
		"ii": float64(request.ref.idx),
		"n":  float64(table.ledger.Left(material.ID)),
	}, nil
}
