// Open-sourced by BaoLT

// "Đổi chất lượng" page: changePrefix({e, i1, i2, i3}) takes the full recipe in level 5 or level 6 materials plus
// reqLevel^2*10 silver and answers with a preview, sureChangePrefix(1 or -1) applies exactly that preview or drops it.
// Rules of EQUIPTFUNCPANEL_S[73]: level 5 costs one star, holes and gems stay. The price is paid for the preview, like
// on the element, soul and bound pages, so previews can not be repeated for free.
package item

import (
	"math/rand"
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	gamedatamodels "mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	changePrefixMoneyFactor   int64 = 10
	changePrefixMaterialLevel       = 5
	noticePrefixLevel               = "Để đổi thuộc tính cần sử dụng nguyên liệu cấp 5 trở lên！"
)

var changePrefixPrefixWeights = [...]int{22, 22, 22, 22, 12}

var remodelRolledKeys = []string{
	"q", "quality", "color", "preNameType", "element",
	"mainProp1", "mainPropNum1", "mainProp2", "mainPropNum2", "prop1", "propNum1", "prop2", "propNum2",
	"bindMainPropNum1", "bindMainPropNum2", "activeProp", "activePropNum",
}

type changePrefixRequest struct {
	equipmentID int64
	materials   [3]craftMaterialRef
}

type pendingPrefix struct {
	equipmentID int64
	templateID  int
	colorCode   int
	starLoss    int
	rolled      map[string]interface{}
}

func parseChangePrefixRequest(arg interface{}) (changePrefixRequest, bool) {
	requestMap, ok := arg.(map[string]interface{})
	if !ok {
		return changePrefixRequest{}, false
	}

	equipmentID, ok := parseFlexibleInt64(requestMap["e"])
	if !ok {
		return changePrefixRequest{}, false
	}

	request := changePrefixRequest{equipmentID: equipmentID}
	for slot := 1; slot <= len(request.materials); slot++ {
		entry, ok := requestMap["i"+strconv.Itoa(slot)].(map[string]interface{})
		if !ok {
			return changePrefixRequest{}, false
		}

		idx, ok := parseFlexibleInt64(entry["idx"])
		if !ok {
			return changePrefixRequest{}, false
		}

		flag, ok := parseFlexibleBool(entry["flag"])
		if !ok {
			flag, ok = parseFlexibleBool(entry["tempBagFlag"])
			if !ok {
				return changePrefixRequest{}, false
			}
		}

		request.materials[slot-1] = craftMaterialRef{idx: idx, tempBagFlag: flag}
	}

	return request, true
}

func changePrefixCost(equipTemplate *gamedatamodels.EquiptTemplateTemplate) int64 {
	if equipTemplate == nil {
		return 0
	}

	reqLevel := int(equipTemplate.ReqLevel)
	if reqLevel <= 0 {
		reqLevel = int(equipTemplate.ItemLevel)
	}
	if reqLevel <= 0 {
		reqLevel = 1
	}

	return int64(reqLevel*reqLevel) * changePrefixMoneyFactor
}

func changePrefixRandomPrefixType() int {
	total := 0
	for _, w := range changePrefixPrefixWeights {
		total += w
	}
	roll := rand.Intn(total)
	for idx, w := range changePrefixPrefixWeights {
		if roll < w {
			return idx + 1
		}
		roll -= w
	}
	return len(changePrefixPrefixWeights)
}

func (h *Handler) remodelGear(gear *domainitem.Item, tpl *gamedatamodels.EquiptTemplateTemplate, quality int) {
	soul, _ := changeSoulReadCurrentProp(gear)
	h.itemService.RefitEquipment(gear, tpl, quality)
	appitem.SetGearBound(gear)
	if soul > 0 {
		rolled := changeSoulRollPropType(int(tpl.Position))
		gear.Properties["activeProp"] = rolled
		gear.Properties["activePropNum"] = changeSoulRollPropNum(rolled, int(tpl.ActivePropNum))
	}
}

func (h *Handler) ChangePrefix(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 1 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	request, ok := parseChangePrefixRequest(args[0])
	if !ok {
		return nil, pkgerrors.ErrInvalidArgs
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	refuse := func(notice string) (interface{}, error) {
		if notice != "" {
			h.notify(ctx, notice)
		}
		return map[string]interface{}{"f": false}, nil
	}
	gear, tpl := table.gear(request.equipmentID)
	if gear == nil || !appitem.IsRemodelGear(tpl) {
		return refuse(noticeCraftWrongItems)
	}
	color := changePrefixCurrentColorCode(gear)
	if color < purpleColorCode {
		return refuse(noticeCraftNeedPurple)
	}
	refs := map[int]craftMaterialRef{1: request.materials[0], 2: request.materials[1], 3: request.materials[2]}
	selections, level, notice := table.recipeSelections(tpl, refs)
	if notice != "" {
		return refuse(notice)
	}
	if level < changePrefixMaterialLevel {
		return refuse(noticePrefixLevel)
	}
	quality, ok := appitem.RemodelQuality(level, changePrefixCurrentQuality(gear, color), changePrefixRandomPrefixType)
	if !ok {
		return refuse(noticeCraftWrongItems)
	}
	if !table.takeSelections(selections) || !table.payMoney(changePrefixCost(tpl)) {
		return refuse("")
	}

	preview := gear.Clone()
	h.remodelGear(preview, tpl, quality)
	pending := pendingPrefix{equipmentID: gear.ID, templateID: gear.TemplateID, colorCode: preview.ColorCode, rolled: make(map[string]interface{})}
	if level == changePrefixMaterialLevel {
		pending.starLoss = 1
	}
	appitem.SetGearStar(preview, gear.StarLevel-pending.starLoss)
	for _, key := range remodelRolledKeys {
		if value, exists := preview.Properties[key]; exists {
			pending.rolled[key] = value
		}
	}
	h.pendingPrefixes.put(table.charID, pending)
	table.finish(nil)
	h.logger.Info("ChangePrefix: preview", zap.Int64("char_id", table.charID), zap.Int64("equip_id", gear.ID), zap.Int("material_level", level), zap.Int("quality", quality))

	return map[string]interface{}{
		"f":         true,
		"equIns":    h.itemDTO(preview),
		"oldEquIns": h.itemDTO(gear),
		"sid":       float64(gear.CalculateSID()),
		"i":         float64(gear.ID),
	}, nil
}

func (h *Handler) SureChangePrefix(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, accepted, err := sureDecision(ctx, args)
	if err != nil {
		return nil, err
	}
	refused := map[string]interface{}{"f": false}
	pending, ok := h.pendingPrefixes.take(charID)
	if !ok || !accepted {
		return refused, nil
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	gear, _ := table.gear(pending.equipmentID)
	if gear == nil || gear.TemplateID != pending.templateID {
		return refused, nil
	}
	for key, value := range pending.rolled {
		gear.Properties[key] = value
	}
	gear.ColorCode = pending.colorCode
	appitem.SetGearBound(gear)
	appitem.SetGearStar(gear, gear.StarLevel-pending.starLoss)
	if !table.save(gear) {
		return refused, nil
	}
	table.finish(gear)
	h.broadcastOrangeEquipmentNotice(table.char.Name, gear)

	return map[string]interface{}{
		"f": true,
		"e": float64(gear.ID),
		"i": float64(gear.ID),
		"n": h.itemDTO(gear),
	}, nil
}
