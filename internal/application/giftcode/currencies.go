// Currency registry mapping giftcode reward_type keys to domain/character fields and Vietnamese labels.
package giftcode

import (
	"fmt"

	domainchar "mcgame-server/internal/domain/character"
)

type currencyKind int

const (
	kindExp currencyKind = iota + 1
	kindBasic
	kindGame
)

type currencySpec struct {
	kind   currencyKind
	typeID int
}

var supportedCurrencies = map[string]currencySpec{
	"exp":                 {kind: kindExp},
	"gold":                {kind: kindBasic, typeID: domainchar.BasicCurrencyGold},
	"gold_bind":           {kind: kindBasic, typeID: domainchar.BasicCurrencyGoldBind},
	"silver":              {kind: kindBasic, typeID: domainchar.BasicCurrencyMoney},
	"silver_bind":         {kind: kindBasic, typeID: domainchar.BasicCurrencyMoneyBind},
	"banggong":            {kind: kindGame, typeID: domainchar.CurrencyNormalContrib},
	"arena_point":         {kind: kindGame, typeID: domainchar.CurrencyArenaPoint},
	"pet_arena_point":     {kind: kindGame, typeID: domainchar.CurrencyPetArena},
	"pet_arena_act_point": {kind: kindGame, typeID: domainchar.CurrencyPetArenaAct},
	"pet_chip":            {kind: kindGame, typeID: domainchar.CurrencyPetChip},
	"shop_gold":           {kind: kindGame, typeID: domainchar.CurrencyShopGold},
	"mc_beans":            {kind: kindGame, typeID: domainchar.CurrencyMCBeans},
	"new_year_point":      {kind: kindGame, typeID: domainchar.CurrencyNewYearPoint},
	"luna_point":          {kind: kindGame, typeID: domainchar.CurrencyLunaPoint},
	"valentine_point":     {kind: kindGame, typeID: domainchar.CurrencyValentinePoint},
	"lantern_point":       {kind: kindGame, typeID: domainchar.CurrencyLanternPoint},
	"labor_point":         {kind: kindGame, typeID: domainchar.CurrencyLaborPoint},
	"fishing_point":       {kind: kindGame, typeID: domainchar.CurrencyFishingPoint},
	"qixi_point":          {kind: kindGame, typeID: domainchar.CurrencyQixiPoint},
	"summer_point":        {kind: kindGame, typeID: domainchar.CurrencySummerPoint},
	"annual_third":        {kind: kindGame, typeID: domainchar.CurrencyAnnualThird},
	"xmas_point":          {kind: kindGame, typeID: domainchar.CurrencyXmasPoint},
	"national_day_point":  {kind: kindGame, typeID: domainchar.CurrencyNationalDayPoint},
	"world_cup_point":     {kind: kindGame, typeID: domainchar.CurrencyWorldCup},
	"gold_world_cup":      {kind: kindGame, typeID: domainchar.CurrencyGoldWorldCup},
	"summer_game_point":   {kind: kindGame, typeID: domainchar.CurrencySummerGame},
	"anniversary_point":   {kind: kindGame, typeID: domainchar.CurrencyAnniversary},
	"double11_point":      {kind: kindGame, typeID: domainchar.CurrencyDouble11},
	"show_time_point":     {kind: kindGame, typeID: domainchar.CurrencyShowTime},
	"anni_consume_point":  {kind: kindGame, typeID: domainchar.CurrencyAnniConsume},
	"show_time2_point":    {kind: kindGame, typeID: domainchar.CurrencyShowTime2},
}

func IsSupportedCurrency(rewardType string) bool {
	_, ok := supportedCurrencies[rewardType]
	return ok
}

func applyCurrencyReward(char *domainchar.Character, rewardType string, amount int64) (CurrencyGrant, int64, bool, error) {
	spec, ok := supportedCurrencies[rewardType]
	if !ok {
		return CurrencyGrant{}, 0, false, fmt.Errorf("unsupported giftcode reward type: %s", rewardType)
	}
	if amount <= 0 {
		return CurrencyGrant{}, 0, false, fmt.Errorf("invalid giftcode reward amount for %s: %d", rewardType, amount)
	}
	switch spec.kind {
	case kindExp:
		oldLevel := char.Level
		char.GainExperience(amount)
		return CurrencyGrant{Label: "Kinh nghiệm", Delta: amount}, amount, char.Level > oldLevel, nil
	case kindBasic:
		desc, ok := domainchar.BasicCurrencyDescriptor(spec.typeID)
		if !ok {
			return CurrencyGrant{}, 0, false, fmt.Errorf("unknown basic currency %d", spec.typeID)
		}
		total, applied := char.AddBasicCurrency(spec.typeID, amount)
		if !applied {
			return CurrencyGrant{}, 0, false, fmt.Errorf("failed to apply basic currency %s", rewardType)
		}
		return CurrencyGrant{
			ClientKey: desc.ClientKey,
			Label:     desc.Label,
			Delta:     amount,
			Total:     float64(total),
		}, 0, false, nil
	case kindGame:
		desc, ok := domainchar.GameCurrencyDescriptor(spec.typeID)
		if !ok {
			return CurrencyGrant{}, 0, false, fmt.Errorf("unknown game currency %d", spec.typeID)
		}
		if err := char.AddCurrency(spec.typeID, int(amount)); err != nil {
			return CurrencyGrant{}, 0, false, err
		}
		total, _ := char.GetGameCurrencyTotal(spec.typeID)
		return CurrencyGrant{
			ClientKey: desc.ClientKey,
			Label:     desc.Label,
			Delta:     amount,
			Total:     float64(total),
		}, 0, false, nil
	default:
		return CurrencyGrant{}, 0, false, fmt.Errorf("invalid currency kind for %s", rewardType)
	}
}
