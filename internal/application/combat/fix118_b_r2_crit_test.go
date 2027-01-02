// FIX_118 Track B Round 2 F1 tests ensuring prop 13 preserves decimals across sheet, Participant, and Effective without double-counting FinalAdds[13].
package combat

import (
	"context"
	"math"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/stats"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFix118B_R2_Prop13PreservesDecimals(t *testing.T) {
	cases := []struct {
		name      string
		setup     func(*domainchar.EquipmentStatBonuses)
		wantCrit  int
		wantExact float64
		wantEff   int64
	}{
		{
			name: "awakening_2_46",
			setup: func(b *domainchar.EquipmentStatBonuses) {
				b.AddFlatFloat(domainchar.PropCritical, 2.46)
			},
			wantCrit:  2,
			wantExact: 2.46,
			wantEff:   25,
		},
		{
			name: "soul_0_49",
			setup: func(b *domainchar.EquipmentStatBonuses) {
				b.AddFlatFloat(domainchar.PropCritical, 0.49)
			},
			wantCrit:  0,
			wantExact: 0.49,
			wantEff:   5,
		},
		{
			name: "120_sources_x_0_06",
			setup: func(b *domainchar.EquipmentStatBonuses) {
				for i := 0; i < 120; i++ {
					b.AddFlatFloat(domainchar.PropCritical, 0.06)
				}
			},
			wantCrit:  7,
			wantExact: 7.20,
			wantEff:   72,
		},
		{
			name: "flat_and_final_add_no_double_count",
			setup: func(b *domainchar.EquipmentStatBonuses) {
				b.AddFlatFloat(domainchar.PropCritical, 2.46)
				b.AddFinal(13, 1.54)
			},
			wantCrit:  2,
			wantExact: 4.00,
			wantEff:   40,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := domainchar.NewEquipmentStatBonuses()
			tc.setup(&b)

			char := &domainchar.Character{ID: 1, Name: "CritTest", Level: 50, CriticalDmg: 150}
			char.RecalculateStats()
			baseCrit := char.Critical

			view := domainchar.BuildViewPropertiesWithEquipment(char, b)
			applied := char.Clone()
			applied.ApplyEquipmentBonuses(b)
			eff := applied.Effective()

			gotCritDelta := applied.Critical - baseCrit
			if gotCritDelta != tc.wantCrit {
				t.Errorf("Critical int delta = %d, want %d", gotCritDelta, tc.wantCrit)
			}
			gotExact := applied.FinalCritical - float64(baseCrit)
			if math.Abs(gotExact-tc.wantExact) > 1e-6 {
				t.Errorf("FinalCritical delta = %.6f, want %.2f", gotExact, tc.wantExact)
			}
			var viewCrit float64
			switch v := view["finalCritical"].(type) {
			case float64:
				viewCrit = v
			case int:
				viewCrit = float64(v)
			default:
				t.Fatalf("unexpected view[finalCritical] type %T (%v)", view["finalCritical"], view["finalCritical"])
			}
			if math.Abs((viewCrit-float64(baseCrit))-tc.wantExact) > 1e-6 {
				t.Errorf("view[finalCritical] delta = %.6f, want %.2f", viewCrit-float64(baseCrit), tc.wantExact)
			}
			wantEffTotal := int64(math.Round((float64(baseCrit) + tc.wantExact) * 10))
			if got := eff.Get(stats.PropCritRate); got != wantEffTotal {
				t.Errorf("Effective PropCritRate = %d, want %d (delta want %d)", got, wantEffTotal, tc.wantEff)
			}

			combatSvc := NewService(fix118EmptyBattleRepo{}, nil, nil, memrepo.NewCharacters(char), nil, mapPetRepo{}, zap.NewNop())
			combatSvc.SetEquipmentStatsProvider(fix118CharBonusStub{b: b})
			battle, err := combatSvc.StartPVEBattleWithTemplate(context.Background(), 1, 1, 0, NPCTemplateData{ID: 1, Name: "Dummy", Level: 1, Life: 1000}, true)
			if err != nil {
				t.Fatalf("StartPVEBattleWithTemplate failed: %v", err)
			}
			p := battle.GetParticipant("1")
			if p == nil {
				t.Fatal("missing player participant")
			}
			if math.Abs((p.CriticalPct-float64(baseCrit))-tc.wantExact) > 1e-6 {
				t.Errorf("Participant.CriticalPct delta = %.6f, want %.2f", p.CriticalPct-float64(baseCrit), tc.wantExact)
			}
		})
	}
}
