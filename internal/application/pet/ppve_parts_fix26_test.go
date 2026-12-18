// Open-sourced by BaoLT

// FIX_26 tests for PPVE carve part normalization: guarantees p.s0..p.s7 exist with
// icon keys "0".."5" on fresh states, legacy array states, and panel operations so the
// client never opens the PET_PVE_PANEL[13] data-error dialog.
package pet

import (
	"context"
	"strconv"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestPPVEDataNormalizesAllEightParts(t *testing.T) {
	svc := NewPPVEService(newPPVEFeatureRepo(), nil, zap.NewNop())
	data := svc.PPVEData(defaultPPVEState())
	p, ok := data["p"].(map[string]interface{})
	if !ok {
		t.Fatalf("p type = %T, want map[string]interface{}", data["p"])
	}
	for i := 0; i < 8; i++ {
		key := "s" + strconv.Itoa(i)
		part, ok := p[key].(map[string]interface{})
		if !ok || len(part) != 6 {
			t.Fatalf("%s invalid: %#v", key, p[key])
		}
		for j := 0; j < 6; j++ {
			if part[strconv.Itoa(j)] != 0 {
				t.Fatalf("%s[%d] = %v, want 0", key, j, part[strconv.Itoa(j)])
			}
		}
	}
}

func TestPPVEDataPreservesExistingMapAndLegacyArray(t *testing.T) {
	svc := NewPPVEService(newPPVEFeatureRepo(), nil, zap.NewNop())
	st := defaultPPVEState()
	st.P = map[string]interface{}{
		"s0": map[string]interface{}{"0": float64(1101)},
		"s2": []interface{}{float64(3105), 0, float64(3302)},
	}
	data := svc.PPVEData(st)
	p := data["p"].(map[string]interface{})
	if p["s0"].(map[string]interface{})["0"] != 1101 {
		t.Fatalf("s0[0] not preserved: %#v", p["s0"])
	}
	s2 := p["s2"].(map[string]interface{})
	if s2["0"] != 3105 || s2["2"] != 3302 || s2["1"] != 0 {
		t.Fatalf("s2 legacy array not normalized: %#v", s2)
	}
	for i := 0; i < 8; i++ {
		if _, exists := p["s"+strconv.Itoa(i)]; !exists {
			t.Fatalf("missing s%d", i)
		}
	}
}

func TestPPVEPanelInitAndExchangesKeepPartsNormalized(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "PVEHero", 1, 0)
	c.ID, c.Gold = 9, 500
	chars := &ppveCharRepo{chars: map[int64]*domainchar.Character{9: c}}
	svc := NewPPVEService(newPPVEFeatureRepo(), chars, zap.NewNop())
	ctx := context.Background()

	st, err := svc.InitPanel(ctx, 9)
	if err != nil {
		t.Fatalf("InitPanel err=%v", err)
	}
	if _, err := svc.ExchangeKPFree(ctx, 9); err != nil {
		t.Fatalf("ExchangeKPFree err=%v", err)
	}
	st, err = svc.IncreaseChallengeTime(ctx, 9)
	if err != nil {
		t.Fatalf("IncreaseChallengeTime err=%v", err)
	}
	p := svc.PPVEData(st)["p"].(map[string]interface{})
	for i := 0; i < 8; i++ {
		if p["s"+strconv.Itoa(i)] == nil {
			t.Fatalf("missing s%d after operations", i)
		}
	}
	_ = domainfeature.FeaturePetPVE
}
