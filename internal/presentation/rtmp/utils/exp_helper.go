package utils

import (
	"context"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
)

type ExpCallbackSender interface {
	SendCallback(method string, args ...interface{}) error
	AddExpSkill(amount int64) int64
}

func SendExpAndLevelUpWithRefresh(ctx context.Context, sender ExpCallbackSender, service StatRefreshService, char *domainchar.Character, expGained int64, leveledUp bool) *domainchar.Character {
	if sender == nil || char == nil {
		return char
	}
	snapshot := char.Clone()
	if !isNilStatRefreshService(service) {
		service.ApplyCharacterElementState(ctx, snapshot)
		service.ApplyCharacterMakerSetState(ctx, snapshot)
		bonuses := service.AggregateEquipmentStats(ctx, snapshot.ID)
		SendExpAndLevelUpCallbacksWithEquipment(sender, snapshot, expGained, leveledUp, &bonuses)
	} else {
		SendExpAndLevelUpCallbacks(sender, snapshot, expGained, leveledUp)
	}
	return snapshot
}

func SendExpAndLevelUpCallbacks(sender ExpCallbackSender, char *domainchar.Character, expGained int64, leveledUp bool) {
	SendExpAndLevelUpCallbacksWithEquipment(sender, char, expGained, leveledUp, nil)
}

func SendExpAndLevelUpCallbacksWithEquipment(sender ExpCallbackSender, char *domainchar.Character, expGained int64, leveledUp bool, bonuses *domainchar.EquipmentStatBonuses) {
	sender.AddExpSkill(expGained)

	var uppData map[string]interface{}
	if bonuses != nil {
		uppData = domainchar.BuildUPPPayloadWithEquipment(char, *bonuses)
	} else {
		uppData = domainchar.BuildUPPPayload(char)
	}
	if expGained > 0 || leveledUp {
		uppData["expSkill"] = char.Experience
	}
	for _, key := range []string{
		"bagSlotNum", "bankSlotNum", "petMaxNum",
		"honor", "chival", "pop",
		"expRe", "expBattle",
		"cl",
	} {
		delete(uppData, key)
	}
	_ = sender.SendCallback("onUPP", uppData)

	if leveledUp {
		sendInitViewPropPayload(sender, uppData["property"])
		_ = sender.SendCallback("onPlayerLevelUp", map[string]interface{}{
			"id":         strconv.FormatInt(char.ID, 10),
			"exp":        char.CumulativeExpCapped(),
			"lp":         strconv.Itoa(char.AttrPoints),
			"maxMovePnt": 110,
			"maxAct":     1160,
			"maxVigor":   char.MaxVigor,
			"level":      char.Level,
		})
		_ = sender.SendCallback("lvUp", map[string]interface{}{}, 1, nil)
	}
}

var _ ExpCallbackSender = (*rtmp.Connection)(nil)
