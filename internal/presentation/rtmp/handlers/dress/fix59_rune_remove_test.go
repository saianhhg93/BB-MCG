// FIX_59 regression tests on the real rune and Hon Khi services: a rune taken out with a full rune bag goes back to its hole,
// closed or open, and is moved to the bag once there is room. A closed hole still refuses a new rune.
package dress

import (
	"context"
	"errors"
	"strconv"
	"testing"

	appdress "mcgame-server/internal/application/dress"
	apprune "mcgame-server/internal/application/rune"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"go.uber.org/zap"
)

func TestFix59_RuneSurvivesRemovalWithFullBag(t *testing.T) {
	const charID, runeID = int64(10), 21
	for name, slotIdx := range map[string]int{"character hole": 0, "pet hole": 1} {
		t.Run(name, func(t *testing.T) {
			ctx := context.Background()
			bagType := apprune.BagTypeCha
			if slotIdx%2 == 1 {
				bagType = apprune.BagTypePet
			}
			repo := &decoEquipMemRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
			deco := appdress.NewDecoHoleService(repo, fix49Chars{&domainchar.Character{ID: charID}}, fix57Holes{}, zap.NewNop())
			runes := apprune.NewService(repo, zap.NewNop())
			runes.SetDecoRuneSlotWriter(deco)

			if _, _, err := deco.SetRuneSlot(ctx, charID, 1, slotIdx, runeID); !errors.Is(err, appdress.ErrRuneSlotLocked) {
				t.Fatalf("closed hole accepted a new rune: %v", err)
			}
			if err := deco.RestoreRuneSlot(ctx, charID, 1, slotIdx, runeID); err != nil {
				t.Fatal(err)
			}

			full := map[string]apprune.RuneSlot{}
			for i := 0; i < apprune.MaxRuneBagSlots; i++ {
				full[strconv.Itoa(i)] = apprune.RuneSlot{N: 1, R: 1000 + i}
			}
			bag := apprune.RuneBag{ChaBag: full, PetBag: full}
			if err := runes.SaveRuneBag(ctx, charID, bag); err != nil {
				t.Fatal(err)
			}
			if _, err := runes.RuneRemove(ctx, charID, slotIdx+1, -1, bagType, 1); !errors.Is(err, apprune.ErrBagFull) {
				t.Fatalf("full bag: err %v", err)
			}
			state, err := deco.GetDecoHoleState(ctx, charID)
			if err != nil {
				t.Fatal(err)
			}
			if hole := state.Positions[1]; hole.R[slotIdx] != runeID || hole.N != 1 {
				t.Fatalf("rune lost: hole %v count %d", hole.R, hole.N)
			}

			delete(full, "7")
			if err := runes.SaveRuneBag(ctx, charID, bag); err != nil {
				t.Fatal(err)
			}
			if _, err := runes.RuneRemove(ctx, charID, slotIdx+1, -1, bagType, 1); err != nil {
				t.Fatal(err)
			}
			state, _ = deco.GetDecoHoleState(ctx, charID)
			stored, _ := runes.GetRuneBag(ctx, charID)
			target := stored.ChaBag
			if bagType == apprune.BagTypePet {
				target = stored.PetBag
			}
			if state.Positions[1].R[slotIdx] != 0 || target["7"].R != runeID || target["7"].N != 1 {
				t.Fatalf("not moved to the bag: hole %v slot %v", state.Positions[1].R, target["7"])
			}
		})
	}
}
