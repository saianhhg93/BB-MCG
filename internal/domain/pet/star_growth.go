// Pet star growth rules: each star adds the growth of the consumed pill, stars 9-12 add a milestone bonus,
// and dropping back to zero stars removes the pill growth earned by stars while keeping growth from other sources.
package pet

import (
	"math"
	"time"
)

const petStarGrowthKey = "starGrowAdd"

func PetStarMilestoneBonus(stars int) float64 {
	switch {
	case stars >= 12:
		return 0.4
	case stars == 11:
		return 0.35
	case stars == 10:
		return 0.3
	case stars == 9:
		return 0.1
	default:
		return 0
	}
}

func (p *Pet) EffectiveGrowRateAdd() float64 {
	return roundPetGrowth(p.GrowRateAdd + PetStarMilestoneBonus(p.UpgradeNum))
}

func (p *Pet) AddStarGrowth(gain float64) bool {
	if gain < 0 || !p.AddStar() {
		return false
	}
	if p.Property == nil {
		p.Property = make(map[string]interface{})
	}
	p.GrowRateAdd = roundPetGrowth(p.GrowRateAdd + gain)
	p.Property[petStarGrowthKey] = roundPetGrowth(petStatNumberValue(p.Property[petStarGrowthKey]) + gain)
	return true
}

func (p *Pet) ClearStars() {
	p.UpgradeNum = 0
	if p.Property != nil {
		earned := petStatNumberValue(p.Property[petStarGrowthKey])
		p.GrowRateAdd = roundPetGrowth(math.Max(0, p.GrowRateAdd-earned))
		delete(p.Property, petStarGrowthKey)
	}
	p.UpdatedAt = time.Now()
}

func roundPetGrowth(value float64) float64 {
	return math.Round(value*1000) / 1000
}
