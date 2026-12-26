// FIX_27 regression tests verifying Double Exp 18:00-22:00 ICT multiplier in combat service.
package combat

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

type fixedExpRateProvider struct {
	mult float64
}

func (p fixedExpRateProvider) ExpMultiplier() float64            { return p.mult }
func (p fixedExpRateProvider) DropMultiplier() float64           { return 1.0 }
func (p fixedExpRateProvider) GoldMultiplier() float64           { return 1.0 }
func (p fixedExpRateProvider) QuestDropMultiplier() int          { return 1 }
func (p fixedExpRateProvider) PetExpShareRatio() float64         { return 0.5 }
func (p fixedExpRateProvider) PetCatchRates() PetCatchRateConfig { return DefaultPetCatchRateConfig() }

func TestDoubleExpWindowICT(t *testing.T) {
	svc := &Service{}
	svc.SetRateProvider(fixedExpRateProvider{mult: 1.5})

	svc.SetNowFunc(func() time.Time { return time.Date(2026, 12, 18, 17, 59, 59, 0, gametime.ICT) })
	if got := svc.expMultiplier(); got != 1.5 {
		t.Fatalf("at 17:59 ICT expMultiplier = %v, want 1.5", got)
	}

	svc.SetNowFunc(func() time.Time { return time.Date(2026, 12, 18, 18, 0, 0, 0, gametime.ICT) })
	if got := svc.expMultiplier(); got != 3.0 {
		t.Fatalf("at 18:00 ICT expMultiplier = %v, want 3.0", got)
	}

	svc.SetNowFunc(func() time.Time { return time.Date(2026, 12, 18, 21, 59, 59, 0, gametime.ICT) })
	if got := svc.expMultiplier(); got != 3.0 {
		t.Fatalf("at 21:59 ICT expMultiplier = %v, want 3.0", got)
	}

	svc.SetNowFunc(func() time.Time { return time.Date(2026, 12, 18, 22, 0, 0, 0, gametime.ICT) })
	if got := svc.expMultiplier(); got != 1.5 {
		t.Fatalf("at 22:00 ICT expMultiplier = %v, want 1.5", got)
	}
}
