// "Đổi hồn" page: changeSoul(equSlotId, stoneSlotId, mode) for bound excellent purple or better gear that has a soul.
// Mode 1 costs one stone and 50000 silver, rolls type and value and waits for sureChangeSoul(1 or -1). Mode 2 costs twice
// that, keeps the type and never lowers the value (EQUIPTFUNCPANEL_S[72]). In a mode 2 reply "apro" is the rolled value
// and "apropnum" the old one, that is how the client draws "old -> new".
package item

import (
	"strconv"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const (
	changeSoulMoneyCost     int64 = 50000
	changeSoulMinQuality          = 20
	noticeSoulNeedQuality         = "Phải là trang bị trác việt tím trở lên đã khóa và có linh hồn!"
	noticeSoulNeedStone           = "Số lượng nguyên liệu không đủ!"
	noticeSoulGroupMismatch       = "Thuộc tính linh hồn hiện tại không thuộc nhóm của trang bị này, hãy dùng Đổi toàn bộ để đổi sang nhóm mới"
)

var changeSoulMaterialByLevel = [...]struct{ maxLevel, templateID int }{
	{60, 1659},
	{80, 1660},
	{100, 1661},
	{999, 1662},
}

type pendingSoul struct {
	equipmentID   int64
	activeProp    int
	activePropNum int
}

func changeSoulRequiredMaterial(reqLevel int) int {
	for _, entry := range changeSoulMaterialByLevel {
		if reqLevel <= entry.maxLevel {
			return entry.templateID
		}
	}
	return changeSoulMaterialByLevel[len(changeSoulMaterialByLevel)-1].templateID
}

func changeSoulReadCurrentProp(it *domainitem.Item) (int, int) {
	if it == nil || it.Properties == nil {
		return 0, 0
	}
	propType := changeSoulPropertyInt(it.Properties["activeProp"])
	propNum := changeSoulPropertyInt(it.Properties["activePropNum"])
	return propType, propNum
}

func changeSoulPropertyInt(value interface{}) int {
	switch v := value.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case nil:
		return 0
	default:
		return 0
	}
}

func changeSoulPoolForEquip(position, equipType int) []int {
	return appitem.SoulPoolForEquip(position, equipType)
}

func changeSoulPropRange(propType int) (int, int, bool) {
	return appitem.SoulPropRange(propType)
}

func changeSoulRollPropType(position, equipType int) int {
	return appitem.RollSoulPropType(position, equipType)
}

func changeSoulRollPropNum(propType int) int {
	return appitem.RollSoulPropNum(propType)
}

func (h *Handler) ChangeSoul(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if len(args) < 3 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	equipID, okEquip := parseFlexibleInt64(args[0])
	stoneID, okStone := parseFlexibleInt64(args[1])
	mode, okMode := parseFlexibleInt64(args[2])
	if !okEquip || !okStone || !okMode || (mode != 1 && mode != 2) {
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
	gear, tpl := table.gear(equipID)
	if gear == nil || !appitem.IsRemodelGear(tpl) {
		return refuse(noticeCraftWrongItems)
	}
	soul, value := changeSoulReadCurrentProp(gear)
	if !gear.IsBound || soul <= 0 || changePrefixCurrentQuality(gear, changePrefixCurrentColorCode(gear)) < changeSoulMinQuality {
		return refuse(noticeSoulNeedQuality)
	}
	if len(changeSoulPoolForEquip(int(tpl.Position), int(tpl.Type))) == 0 {
		return refuse(noticeCraftWrongItems)
	}
	if mode == 2 && !appitem.SoulPropAllowedForEquip(int(tpl.Position), int(tpl.Type), soul) {
		return refuse(noticeSoulGroupMismatch)
	}
	stone := table.recipeMaterial(craftMaterialRef{idx: stoneID}, changeSoulRequiredMaterial(int(tpl.ReqLevel)), 0)
	if stone == nil {
		return refuse(noticeCraftWrongItems)
	}
	if stone.StackCount < int(mode) {
		return refuse(noticeSoulNeedStone)
	}

	rolledType := soul
	if mode == 1 {
		rolledType = changeSoulRollPropType(int(tpl.Position), int(tpl.Type))
	}
	rolled := changeSoulRollPropNum(rolledType)
	if rolledType <= 0 || rolled <= 0 {
		return refuse(noticeCraftWrongItems)
	}
	if !table.take(stone.ID, int(mode)) || !table.payMoney(changeSoulMoneyCost*mode) {
		return refuse("")
	}
	reply := map[string]interface{}{
		"f":    true,
		"type": strconv.FormatInt(mode, 10),
		"ii":   float64(stoneID),
		"n":    float64(table.ledger.Left(stone.ID)),
		"ap":   soul,
		"apn":  value,
	}
	h.logger.Info("ChangeSoul: rolled", zap.Int64("char_id", table.charID), zap.Int64("equip_id", equipID),
		zap.Int64("mode", mode), zap.Int("old_type", soul), zap.Int("old_value", value), zap.Int("new_type", rolledType), zap.Int("new_value", rolled))

	if mode == 1 {
		h.pendingSouls.put(table.charID, pendingSoul{equipmentID: gear.ID, activeProp: rolledType, activePropNum: rolled})
		table.finish(nil)
		reply["apro"], reply["apropnum"] = rolledType, rolled
		return reply, nil
	}
	if rolled > value {
		gear.Properties["activePropNum"] = rolled
		if !table.save(gear) {
			return refuse("")
		}
	}
	table.finish(gear)
	reply["apro"], reply["apropnum"] = rolled, value
	return reply, nil
}

func (h *Handler) SureChangeSoul(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, accepted, err := sureDecision(ctx, args)
	if err != nil {
		return nil, err
	}
	refused := map[string]interface{}{"f": "false"}
	pending, ok := h.pendingSouls.take(charID)
	if !ok || !accepted {
		return refused, nil
	}
	table, err := h.openCraftTable(ctx)
	if err != nil {
		return nil, err
	}
	defer table.release()

	gear, _ := table.gear(pending.equipmentID)
	if gear == nil {
		return refused, nil
	}
	gear.Properties["activeProp"] = pending.activeProp
	gear.Properties["activePropNum"] = pending.activePropNum
	if !table.save(gear) {
		return refused, nil
	}
	table.finish(gear)
	return map[string]interface{}{"f": "true", "activeProp": pending.activeProp, "activePropNum": pending.activePropNum}, nil
}
