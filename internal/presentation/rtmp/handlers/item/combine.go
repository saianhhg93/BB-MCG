// Open-sourced by BaoLT

// "Ng.liệu" and "Bảo thạch" tabs: N equal items become one of the next grade. Both tabs share one flow, the "all" button
// repeats it while N items are left. Room for every possible product is checked before the first roll, so a full bag costs
// nothing and can not be used to re-roll. Rates follow the client labels: 20% per item, 6% per item from level 5 to 6.
package item

import (
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	combineMinItems        = 2
	combineMaxItems        = 5
	combineBaseRate        = 20.0
	combineTopMaterialRate = 6.0
	materialItemKind       = 6
	materialExtraID        = 2039
	materialMaxColor       = 5
	noticeCombineMaxed     = "Vật phẩm đã đạt cấp cao nhất!"
)

type combineRequest struct {
	count int
	ref   craftMaterialRef
}

type combineRecipe struct {
	grant   appitem.BagGrant
	name    string
	color   int
	kind    int
	perItem float64
}

type combineLookup func(source *domainitem.Item) (recipe combineRecipe, notice string)

func parseCombineRequest(args []interface{}) (combineRequest, bool) {
	if len(args) < 3 {
		return combineRequest{}, false
	}
	count, ok := parseFlexibleInt64(args[0])
	if !ok {
		return combineRequest{}, false
	}
	idx, ok := parseFlexibleInt64(args[1])
	if !ok {
		return combineRequest{}, false
	}
	tempBag, _ := parseFlexibleBool(args[2])
	return combineRequest{count: int(count), ref: craftMaterialRef{idx: idx, tempBagFlag: tempBag}}, true
}

func (h *Handler) MaterialMixOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.combineItems(ctx, args, false, h.materialRecipe)
}

func (h *Handler) MaterialMixAll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.combineItems(ctx, args, true, h.materialRecipe)
}

func (h *Handler) JewelUpdateOne(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.combineItems(ctx, args, false, h.jewelRecipe)
}

func (h *Handler) JewelUpdateAll(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.combineItems(ctx, args, true, h.jewelRecipe)
}

func (h *Handler) materialRecipe(source *domainitem.Item) (combineRecipe, string) {
	tpl := h.gameData.GetItem(source.TemplateID)
	if tpl == nil || (int(tpl.Kind) != materialItemKind && source.TemplateID != materialExtraID) {
		return combineRecipe{}, noticeCraftWrongItems
	}
	color := source.ColorCode
	if color <= 0 {
		color = max(0, int(tpl.Color))
	}
	if color >= materialMaxColor {
		return combineRecipe{}, noticeCombineMaxed
	}
	recipe := combineRecipe{name: tpl.Name, color: color + 1, kind: int(tpl.Kind), perItem: combineBaseRate}
	if color == materialMaxColor-1 {
		recipe.perItem = combineTopMaterialRate
	}
	recipe.grant = appitem.BagGrant{TemplateID: source.TemplateID, ItemType: source.ItemType, IsBound: source.IsBound, ColorCode: color + 1}
	return recipe, ""
}

func (h *Handler) jewelRecipe(source *domainitem.Item) (combineRecipe, string) {
	tpl := h.gameData.GetItem(source.TemplateID)
	if tpl == nil || int(tpl.Type) != jewelItemType {
		return combineRecipe{}, noticeCraftWrongItems
	}
	next := h.gameData.GetItem(int(tpl.NextJewelTid))
	if tpl.NextJewelTid <= 0 || next == nil || int(next.Type) != jewelItemType {
		return combineRecipe{}, noticeCombineMaxed
	}
	recipe := combineRecipe{name: next.Name, color: int(next.Color), kind: int(next.Kind), perItem: combineBaseRate}
	if h.configStore != nil {
		recipe.perItem = h.configStore.RateTuning().JewelUpgradeBaseRate
	}
	recipe.grant = appitem.BagGrant{TemplateID: int(next.ID), ItemType: source.ItemType, IsBound: source.IsBound}
	return recipe, ""
}

func (h *Handler) combineItems(ctx *rtmp.RPCContext, args []interface{}, all bool, lookup combineLookup) (interface{}, error) {
	request, ok := parseCombineRequest(args)
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	refused := map[string]interface{}{"flag": false}
	source := table.material(request.ref)
	if source == nil {
		h.notify(ctx, noticeCraftWrongItems)
		return refused, nil
	}
	left := source.StackCount
	refused["slotId"], refused["num"], refused["finalNum"] = float64(request.ref.idx), float64(left), float64(0)
	if request.count < combineMinItems || request.count > combineMaxItems || left < request.count {
		return refused, nil
	}
	recipe, notice := lookup(source)
	if notice != "" {
		h.notify(ctx, notice)
		return refused, nil
	}

	tries := 1
	if all {
		tries = left / request.count
	}
	if !table.take(source.ID, tries*request.count) {
		return refused, nil
	}
	recipe.grant.Count = tries
	if err := table.ledger.Room(ctx.Context, recipe.grant); err != nil {
		table.cancel(noticeCraftBagFull, nil)
		return refused, nil
	}

	made := 0
	for i := 0; i < tries; i++ {
		if craftRoll()*100 < recipe.perItem*float64(request.count) {
			made++
		}
	}
	if made > 0 {
		recipe.grant.Count = made
		if _, ok := table.give(recipe.grant); !ok {
			return refused, nil
		}
		ctx.Connection.SendCallback("onAddItem", map[string]interface{}{
			"t": 29, "i": recipe.grant.TemplateID, "n": recipe.name, "c": recipe.color, "q": recipe.color, "tt": recipe.kind, "s": "",
		})
	}
	left = table.ledger.Left(source.ID)
	table.finish(nil)
	if made > 0 {
		h.checkBagCapacityWarning(ctx, table.charID)
	}

	h.logger.Info("Combine finished",
		zap.Int64("char_id", table.charID),
		zap.Int("source_template", source.TemplateID),
		zap.Int("result_template", recipe.grant.TemplateID),
		zap.Int("per_try", request.count),
		zap.Int("tries", tries),
		zap.Int("made", made),
		zap.Int("left", left))

	return map[string]interface{}{
		"slotId":   float64(request.ref.idx),
		"num":      float64(left),
		"flag":     made > 0,
		"finalNum": float64(made),
	}, nil
}
