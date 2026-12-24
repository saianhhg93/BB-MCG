// Open-sourced by BaoLT

// "Trang bị" tab: getMakeColor(materials, templateId) previews the four quality rates, newMake(materials, templateId)
// makes the piece. Only makable templates are allowed, like the client list; class and level are filters there, not
// conditions. Bag room is checked before the roll, a crafted piece is signed and gets its quality in one write.
package item

import (
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	gamedatamodels "mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const defaultLevelFiveOrangeRate = 5

type craftPlan struct {
	tpl        *gamedatamodels.EquiptTemplateTemplate
	selections []craftMaterialSelection
	rates      craftPreviewRates
	needsLevel bool
}

func (h *Handler) craftPlan(table *craftTable, refs map[int]craftMaterialRef, templateID int) (craftPlan, bool) {
	tpl := h.gameData.GetEquipment(templateID)
	if tpl == nil || int(tpl.Makable) != 1 {
		return craftPlan{}, false
	}
	chosen, ok := table.selections(tpl, refs)
	if !ok {
		return craftPlan{}, false
	}
	plan := craftPlan{tpl: tpl, selections: chosen}
	orangeRate := defaultLevelFiveOrangeRate
	if h.configStore != nil {
		orangeRate = h.configStore.RateTuning().CraftLv5OrangeRate
	}
	rates, known, blocked := resolveCustomCraftPreviewRatesWithOrange(h.gameData, chosen, tpl, orangeRate)
	if blocked {
		plan.needsLevel = true
		return plan, false
	}
	if !known {
		rates, known = craftPreviewRatesFromRecipePlans(h.gameData.GetRecipePlansByRecipeID(templateID))
	}
	if !known {
		index := max(1, craftPreviewIndexFromResultColorCode(fallbackCraftTier(chosen, tpl)))
		rates = craftPreviewRates{}
		rates[index-1] = 100
	}
	plan.rates = rates
	return plan, true
}

func parseCraftArgs(args []interface{}) (map[int]craftMaterialRef, int, error) {
	if len(args) < 2 {
		return nil, 0, pkgerrors.ErrInvalidArgs
	}
	materials, okMaterials := args[0].(map[string]interface{})
	templateID, okTemplate := parseFlexibleInt64(args[1])
	if !okMaterials || !okTemplate {
		return nil, 0, pkgerrors.ErrInvalidArgs
	}
	return parseCraftMaterialRefs(materials), int(templateID), nil
}

func (h *Handler) GetMakeColor(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	refs, templateID, err := parseCraftArgs(args)
	if err != nil {
		return nil, err
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	plan, ok := h.craftPlan(table, refs, templateID)
	if !ok {
		flag := 0
		if plan.needsLevel {
			flag = 1
		}
		return map[string]interface{}{"canMake": false, "flag": flag}, nil
	}
	return map[string]interface{}{"canMake": true, "colorPerList": craftPreviewRatesToDTO(plan.rates), "flag": 0}, nil
}

func (h *Handler) NewMake(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	refs, templateID, err := parseCraftArgs(args)
	if err != nil {
		return nil, err
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	refused := map[string]interface{}{"flag": false}
	plan, ok := h.craftPlan(table, refs, templateID)
	if !ok {
		h.notify(ctx, noticeCraftWrongItems)
		return refused, nil
	}
	if !table.takeSelections(plan.selections) {
		return refused, nil
	}
	grant := appitem.BagGrant{TemplateID: templateID, ItemType: domainitem.ItemTypeEquipment, Count: 1, IsBound: table.ledger.UsedBound()}
	if err := table.ledger.Room(ctx.Context, grant); err != nil {
		table.cancel(noticeCraftBagFull, nil)
		return refused, nil
	}
	index, success, _ := selectCraftPreviewIndexWithFailure(plan.rates, craftRoll())
	if !success {
		table.finish(nil)
		h.logger.Info("NewMake: crafting failed", zap.Int64("char_id", table.charID), zap.Int("template_id", templateID))
		return refused, nil
	}
	grant.ColorCode = craftResultColorCodeFromPreviewIndex(index)
	product, ok := table.give(grant)
	if !ok {
		return refused, nil
	}

	gear := product.Clone()
	quality := craftQualityFromPreviewSelection(index, plan.rates, craftRoll())
	h.itemService.RefitEquipment(gear, plan.tpl, quality)
	appitem.ApplyCraftedHoles(gear.Properties, appitem.RollCraftedHoleCount())
	gear.Properties["maker"] = table.char.Name
	if !table.save(gear) {
		return refused, nil
	}
	table.finish(gear)
	h.broadcastOrangeEquipmentNotice(table.char.Name, gear)
	h.checkBagCapacityWarning(ctx, table.charID)
	h.logger.Info("NewMake: item crafted", zap.Int64("char_id", table.charID), zap.Int("template_id", templateID),
		zap.Int64("item_id", gear.ID), zap.Int("quality", quality), zap.Bool("bound", gear.IsBound))
	return map[string]interface{}{"flag": true}, nil
}
