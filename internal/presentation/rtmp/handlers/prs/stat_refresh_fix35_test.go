// FIX_35 handler test confirming PRS pushes onRefreshPetProp on AddSoulTreeLvl.
package prs

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
)

type stubPRSPetRefresher struct{ pet *domainpet.Pet }

func (s stubPRSPetRefresher) GetActivePet(context.Context, int64) (*domainpet.Pet, error) {
	return s.pet, nil
}

func TestFIX35_PRSAddSoulTreeLvlPushesRefreshPetProp(t *testing.T) {
	char := &domainchar.Character{ID: 101, RealSoulStone: 500}
	h, _, conn, tr := newPRSHarness(t, char)
	h.SetPetService(stubPRSPetRefresher{pet: &domainpet.Pet{ID: 44, CharacterID: 101, Property: map[string]interface{}{"state": 1}}})
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "101", Connection: conn}

	if _, err := h.AddSoulTreeLvl(ctx, []interface{}{float64(101)}); err != nil {
		t.Fatalf("AddSoulTreeLvl err=%v", err)
	}
	if tr.count("onRefreshPetProp") != 1 {
		t.Fatalf("expected 1 onRefreshPetProp callback after AddSoulTreeLvl, got %+v", tr.callbacks)
	}
}
