// Chance of the rare box at the end of a dungeon. The specs carry the original 50%, the GM setting replaces it for the
// drops marked as rare box.
package dungeonrun

import "sync/atomic"

var rareBoxRate atomic.Pointer[func() float64]

func SetRareBoxRate(rate func() float64) {
	if rate == nil {
		rareBoxRate.Store(nil)
		return
	}
	rareBoxRate.Store(&rate)
}

func (d RewardDrop) chance() float64 {
	if rate := rareBoxRate.Load(); d.RareBox && rate != nil {
		return (*rate)()
	}
	return d.Rate
}
