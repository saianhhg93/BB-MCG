// Adapter bridging config store rate snapshots to application service rate interfaces.
package main

import (
	appcombat "mcgame-server/internal/application/combat"
	configstore "mcgame-server/internal/infrastructure/config/store"
)

type configStoreRateAdapter struct {
	store *configstore.Store
}

func (a configStoreRateAdapter) MonsterHeartRates() (int, int) {
	if a.store == nil {
		return 20, 20
	}
	rt := a.store.RateTuning()
	return rt.MonsterHeartBaseRate, rt.MonsterHeartJingshiBonus
}

func (a configStoreRateAdapter) WingStarRates() [11]int {
	if a.store == nil {
		return configstore.DefaultRateTuning().WingStarRates
	}
	return a.store.RateTuning().WingStarRates
}

func (a configStoreRateAdapter) WingJoinRates() [4]int {
	if a.store == nil {
		return configstore.DefaultRateTuning().WingJoinRates
	}
	return a.store.RateTuning().WingJoinRates
}

func (a configStoreRateAdapter) WingEvoCritX5Rate() int {
	if a.store == nil {
		return configstore.DefaultRateTuning().WingEvoCritX5Rate
	}
	return a.store.RateTuning().WingEvoCritX5Rate
}

func (a configStoreRateAdapter) WingFeatherUpdateRates() [4]int {
	if a.store == nil {
		return configstore.DefaultRateTuning().WingFeatherUpdateRates
	}
	return a.store.RateTuning().WingFeatherUpdateRates
}

func (a configStoreRateAdapter) WingFeatherUpdateLuckBonus() int {
	if a.store == nil {
		return configstore.DefaultRateTuning().WingFeatherUpdateLuckBonus
	}
	return a.store.RateTuning().WingFeatherUpdateLuckBonus
}

func (a configStoreRateAdapter) WingFeatherMixRates() (int, int, int) {
	if a.store == nil {
		rt := configstore.DefaultRateTuning()
		return rt.WingFeatherMixRateNormal, rt.WingFeatherMixRateRare, rt.WingFeatherMixLuckBonus
	}
	rt := a.store.RateTuning()
	return rt.WingFeatherMixRateNormal, rt.WingFeatherMixRateRare, rt.WingFeatherMixLuckBonus
}

func (a configStoreRateAdapter) PetEquColorRates() [4]int {
	if a.store == nil {
		return configstore.DefaultRateTuning().PetEquColorRates
	}
	return a.store.RateTuning().PetEquColorRates
}

func (a configStoreRateAdapter) MountFeedCritRate() int {
	if a.store == nil {
		return configstore.DefaultRateTuning().MountFeedCritRate
	}
	return a.store.RateTuning().MountFeedCritRate
}

func (a configStoreRateAdapter) WorldBossSilverRates() [5]int {
	if a.store == nil {
		return configstore.DefaultRateTuning().WorldBossSilverRates
	}
	return a.store.RateTuning().WorldBossSilverRates
}

func (a configStoreRateAdapter) PetFeatherRateMultiplier() float64 {
	return a.store.RateTuning().PetFeatherRateMultiplier
}

func (a configStoreRateAdapter) FairyCritRates() (big, small int) {
	rates := a.store.RateTuning()
	return rates.FairyBigCritRate, rates.FairySmallCritRate
}

func (a configStoreRateAdapter) DungeonRareBoxRate() float64 {
	return float64(a.store.RateTuning().DungeonRareBoxRate) / 100
}

func (a configStoreRateAdapter) ExpMultiplier() float64 {
	if a.store == nil {
		return 1.0
	}
	return a.store.ExpMultiplier()
}

func (a configStoreRateAdapter) DropMultiplier() float64 {
	if a.store == nil {
		return 1.0
	}
	return a.store.DropMultiplier()
}

func (a configStoreRateAdapter) GoldMultiplier() float64 {
	if a.store == nil {
		return 1.0
	}
	return a.store.GoldMultiplier()
}

func (a configStoreRateAdapter) QuestDropMultiplier() int {
	if a.store == nil {
		return configstore.DefaultRateTuning().QuestDropMultiplier
	}
	return a.store.RateTuning().QuestDropMultiplier
}

func (a configStoreRateAdapter) PetExpShareRatio() float64 {
	if a.store == nil {
		return configstore.DefaultRateTuning().PetExpShareRatio
	}
	return a.store.RateTuning().PetExpShareRatio
}

func (a configStoreRateAdapter) PetCatchRates() appcombat.PetCatchRateConfig {
	var rt configstore.RateTuning
	if a.store == nil {
		rt = configstore.DefaultRateTuning()
	} else {
		rt = a.store.RateTuning()
	}
	return appcombat.PetCatchRateConfig{
		BaseHigher:     rt.PetCatchBaseHigher,
		BaseEqual:      rt.PetCatchBaseEqual,
		BaseLower:      rt.PetCatchBaseLower,
		MissingHPBonus: rt.PetCatchMissingHPBonus,
		DeficitPenalty: rt.PetCatchDeficitPenalty,
	}
}
