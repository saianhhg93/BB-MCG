// Open-sourced by BaoLT

// "Khảm nạm" page: getJewelData, jewelSet(equSlotId, {hole: {idx, tempBagFlag}}) and jewelDel(equSlotId, hole).
// A bound gem binds the gear. Taking a gem out costs 20% of its gold price (EQUIPTFUNCPANEL_S[39] and [66]) and gives
// the gem back; nothing is charged when the bag has no room for it.
package item

import (
	"math"
	"sort"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	jewelItemType        = 503
	jewelRemovalCostRate = 0.2
)

type jewelPlacement struct {
	hole int
	ref  craftMaterialRef
}

func parseJewelPlacements(raw map[string]interface{}) []jewelPlacement {
	placements := make([]jewelPlacement, 0, len(raw))
	for key, value := range raw {
		hole, err := strconv.Atoi(key)
		if err != nil || hole < 1 || hole > appitem.MaxHoles {
			continue
		}
		entry, ok := value.(map[string]interface{})
		if !ok {
			continue
		}
		idx, ok := parseFlexibleInt64(entry["idx"])
		if !ok {
			continue
		}
		tempBag, _ := parseFlexibleBool(entry["tempBagFlag"])
		placements = append(placements, jewelPlacement{hole: hole, ref: craftMaterialRef{idx: idx, tempBagFlag: tempBag}})
	}
	sort.Slice(placements, func(i, j int) bool { return placements[i].hole < placements[j].hole })
	return placements
}

func (h *Handler) GetJewelData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	equSlotID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	it, err := h.itemService.GetItemByID(ctx.Context, characterID, equSlotID)
	if err != nil || it == nil || !it.IsEquipment() {
		return map[string]interface{}{"holeNum": 0}, nil
	}
	return appitem.BuildJewelDataResponse(it.Properties), nil
}

func (h *Handler) JewelSet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return 0, pkgerrors.ErrInvalidArgs
	}
	equipID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return 0, pkgerrors.ErrInvalidArgs
	}
	raw, ok := args[1].(map[string]interface{})
	if !ok {
		return 0, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return 0, err
	}
	defer table.release()

	gear, tpl := table.gear(equipID)
	if gear == nil || !appitem.IsRemodelGear(tpl) {
		h.notify(ctx, noticeCraftWrongItems)
		return 0, nil
	}
	placed := 0
	for _, placement := range parseJewelPlacements(raw) {
		if appitem.GetHoleGemTemplateID(gear.Properties, placement.hole) != 0 {
			continue
		}
		gem := table.material(placement.ref)
		if gem == nil {
			continue
		}
		gemTpl := h.gameData.GetItem(gem.TemplateID)
		if gemTpl == nil || int(gemTpl.Type) != jewelItemType {
			continue
		}
		if !table.take(gem.ID, 1) {
			return 0, nil
		}
		gear.Properties["t"+strconv.Itoa(placement.hole)] = gem.TemplateID
		placed++
	}
	if placed == 0 {
		return 0, nil
	}
	if table.ledger.UsedBound() {
		appitem.SetGearBound(gear)
	}
	if !table.save(gear) {
		return 0, nil
	}
	table.finish(gear)
	h.logger.Info("JewelSet: gems placed", zap.Int64("char_id", table.charID), zap.Int64("equip_id", equipID), zap.Int("count", placed))
	return placed, nil
}

func (h *Handler) JewelDel(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 2 {
		return false, pkgerrors.ErrInvalidArgs
	}
	equipID, ok := parseFlexibleInt64(args[0])
	if !ok {
		return false, pkgerrors.ErrInvalidArgs
	}
	hole, ok := parseFlexibleInt64(args[1])
	if !ok || hole < 1 || hole > int64(appitem.MaxHoles) {
		return false, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return false, err
	}
	defer table.release()

	gear, _ := table.gear(equipID)
	if gear == nil {
		return false, nil
	}
	gemID := appitem.GetHoleGemTemplateID(gear.Properties, int(hole))
	if gemID <= 0 {
		return false, nil
	}
	gemTpl := h.gameData.GetItem(gemID)
	if gemTpl == nil {
		return false, nil
	}
	if !table.payGold(int64(math.Round(gemTpl.Gold * jewelRemovalCostRate))) {
		return false, nil
	}
	grant := appitem.BagGrant{TemplateID: gemID, ItemType: domainitem.ItemTypeConsumable, Count: 1, IsBound: gear.IsBound}
	if _, ok := table.give(grant); !ok {
		return false, nil
	}
	gear.Properties["t"+strconv.Itoa(int(hole))] = 0
	if !table.save(gear) {
		return false, nil
	}
	table.finish(gear)
	h.checkBagCapacityWarning(ctx, table.charID)
	return true, nil
}
