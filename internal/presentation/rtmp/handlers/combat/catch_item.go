// Resolves in-battle catch items (use_type=3, buff prop 27 or 39) from gamedata and pushes bag inventory updates.
package combat

import (
	appitem "mcgame-server/internal/application/item"
	combatdomain "mcgame-server/internal/domain/combat"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

const (
	catchItemUseType = 3
	catchPropPoints  = 27
	catchPropRatePct = 39
)

func resolveCatchItemBuff(gameData *gamedata.Manager, templateID int) (*combatdomain.BuffSpec, int) {
	if gameData == nil || templateID <= 0 {
		return nil, 0
	}
	tpl := gameData.GetItem(templateID)
	if tpl == nil || int(tpl.UseType) != catchItemUseType || int(tpl.SkillID) <= 0 {
		return nil, 0
	}
	sk := gameData.GetSkill(int(tpl.SkillID))
	if sk == nil || int(sk.BuffID) <= 0 {
		return nil, 0
	}
	buffTpl := gameData.GetBuff(int(sk.BuffID))
	if buffTpl == nil {
		return nil, 0
	}
	pairs := [6][2]float64{
		{buffTpl.Prop1, buffTpl.PropNum1},
		{buffTpl.Prop2, buffTpl.PropNum2},
		{buffTpl.Prop3, buffTpl.PropNum3},
		{buffTpl.Prop4, buffTpl.PropNum4},
		{buffTpl.Prop5, buffTpl.PropNum5},
		{buffTpl.Prop6, buffTpl.PropNum6},
	}
	var props []combatdomain.BuffProp
	for _, pair := range pairs {
		propID := int(pair[0])
		if (propID == catchPropPoints || propID == catchPropRatePct) && pair[1] > 0 {
			props = append(props, combatdomain.BuffProp{ID: propID, Value: pair[1]})
		}
	}
	if len(props) == 0 {
		return nil, 0
	}
	rounds := int(sk.BuffRound)
	if rounds <= 0 {
		rounds = 1
	}
	spec := &combatdomain.BuffSpec{
		ID:      int(buffTpl.ID),
		Name:    buffTpl.Name,
		Status:  combatdomain.StatusNormal,
		Percent: int(buffTpl.PercentFlag) != 0,
		Props:   props,
		Harmful: false,
		HasIcon: int64(buffTpl.IconCode) > 0,
	}
	return spec, rounds
}

func sendRoundItemChanges(conn *rtmp.Connection, changes []combatdomain.ItemInventoryChange) {
	if conn == nil || len(changes) == 0 {
		return
	}
	converted := make([]appitem.InventoryChange, 0, len(changes))
	for _, ch := range changes {
		converted = append(converted, appitem.InventoryChange{
			Item: &domainitem.Item{
				ID:         ch.ItemID,
				SlotType:   domainitem.SlotType(ch.SlotType),
				SlotIndex:  ch.SlotIndex,
				StackCount: ch.StackCount,
			},
			Deleted: ch.Deleted,
		})
	}
	rtmputils.SendInventoryChanges(conn, converted)
}
