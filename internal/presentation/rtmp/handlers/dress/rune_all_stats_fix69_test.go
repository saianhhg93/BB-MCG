// FIX_69: every orange rune, socketed, replaced by its next level and removed through the real RPCs on Flash and H5. The
// pushed panel must move by exactly the printed value, decimals included, for the right owner only, and hold after a relog.
package dress

import (
	"context"
	"fmt"
	"math"
	"testing"

	apprune "mcgame-server/internal/application/rune"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/stats"
)

type fix69Rune struct {
	prop int
	lv1  float64
	keys []string
}

var fix69Runes = []fix69Rune{
	{1, 1500, []string{"finalHp"}},
	{4, 375, []string{"finalAttack"}},
	{5, 300, []string{"finalMAttack"}},
	{6, 1200, []string{"finalDefence"}},
	{7, 1200, []string{"finalMDefence"}},
	{11, 150, []string{"finalSpeed"}},
	{8, 0.6, []string{"finalHit"}},
	{9, 0.6, []string{"finalDodge"}},
	{13, 0.3, []string{"finalCritical"}},
	{31, 0.3, []string{"finalResiCritical"}},
	{14, 0.25, []string{"finalDefy"}},
	{61, 0.25, []string{"finalResiDefy"}},
	{32, 0.3, append([]string{stats.KeyDebuffAccuracy}, stats.DebuffAccuracyRows...)},
	{58, 0.3, append([]string{stats.KeyDebuffResist}, stats.DebuffResistRows...)},
	{62, 0.5, []string{"finalEnhPhyHurt"}},
	{59, 0.5, []string{"finalPraDef"}},
	{63, 0.5, []string{"finalEnhMagicHurt"}},
	{60, 0.5, []string{"finalPraMagDef"}},
	{34, 0.5, []string{"finalRebornRate"}},
}

func fix69Number(t *testing.T, value interface{}) float64 {
	t.Helper()
	switch v := value.(type) {
	case nil:
		return 0
	case int:
		return float64(v)
	case int64:
		return float64(v)
	case float64:
		return v
	}
	t.Fatalf("panel value has type %T", value)
	return 0
}

func fix69Expect(t *testing.T, step string, before, after map[string]interface{}, moved []string, by float64) {
	t.Helper()
	want := map[string]float64{}
	for _, key := range moved {
		want[key] = by
	}
	for _, r := range fix69Runes {
		for _, key := range r.keys {
			got := fix69Number(t, after[key]) - fix69Number(t, before[key])
			if math.Abs(got-want[key]) > 1e-6 {
				t.Errorf("%s: %s moved by %v, want %v", step, key, got, want[key])
			}
		}
	}
}

func (b *fix68Bench) petPanel(t *testing.T, petID int64) map[string]interface{} {
	t.Helper()
	list, err := b.pets.GetPetList(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list {
		if p.ID == petID {
			return fix69PetProps(p)
		}
	}
	t.Fatalf("pet %d missing", petID)
	return nil
}

func fix69PetProps(p *domainpet.Pet) map[string]interface{} {
	return p.ToDTO()["data"].(map[string]interface{})["property"].(map[string]interface{})
}

func (b *fix68Bench) charPanel(t *testing.T) map[string]interface{} {
	t.Helper()
	player, err := b.cache.LoadPlayer(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	return domainchar.BuildViewPropertiesWithEquipment(player.Character, b.items.AggregateEquipmentStats(context.Background(), 10))
}

func (b *fix68Bench) pushedPanels(t *testing.T) (upp, view, pet map[string]interface{}) {
	t.Helper()
	for _, call := range b.wire.sent {
		switch call.method {
		case "onUPP":
			upp = call.args[0].(map[string]interface{})
		case "onInitViewProp":
			view = call.args[0].(map[string]interface{})
		case "onRefreshPetProp":
			payload := call.args[0].(map[string]interface{})
			if payload["id"] != int64(101) {
				t.Fatalf("pushed pet %v, want the fielded one", payload["id"])
			}
			pet = payload["s"].(map[string]interface{})
		}
	}
	if view == nil || pet == nil {
		t.Fatalf("missing push: onInitViewProp %v, onRefreshPetProp %v", view != nil, pet != nil)
	}
	return upp, view, pet
}

func TestFIX69_EveryRuneMovesTheRightPanelRow(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		b := newFix68Bench(t, kind)
		ctx := context.Background()
		for i := 0; ; i++ {
			b.call(t, "addDecoHoleLevelTenTimes", float64(2))
			state, err := b.deco.GetDecoHoleState(ctx, 10)
			if err != nil || i > 500 {
				t.Fatalf("level 50 not reached: %v", err)
			}
			if state.Positions[2].Hid == 104 {
				break
			}
		}
		charBase, petBase, restBase := b.charPanel(t), b.petPanel(t, 101), b.petPanel(t, 102)
		for i, r := range fix69Runes {
			for _, own := range []string{"char", "pet"} {
				t.Run(fmt.Sprintf("%s/%s/prop %d", kind, own, r.prop), func(t *testing.T) {
					runeID, hole, bagType := 31+40*i, 1, apprune.BagTypeCha
					slots := map[string]apprune.RuneSlot{"0": {N: 1, R: runeID}, "1": {N: 1, R: runeID + 1}}
					bag := apprune.RuneBag{ChaBag: slots}
					if own == "pet" {
						runeID, hole, bagType = runeID+760, 2, apprune.BagTypePet
						slots = map[string]apprune.RuneSlot{"0": {N: 1, R: runeID}, "1": {N: 1, R: runeID + 1}}
						bag = apprune.RuneBag{PetBag: slots}
					}
					if err := b.runes.SaveRuneBag(ctx, 10, bag); err != nil {
						t.Fatal(err)
					}
					expect := func(step string, by float64) {
						t.Helper()
						upp, view, pet := b.pushedPanels(t)
						charBy, petBy := by, 0.0
						if own == "pet" {
							charBy, petBy = 0, by
						}
						if upp != nil {
							fix69Expect(t, step+" onUPP", charBase, upp, r.keys, charBy)
						}
						fix69Expect(t, step+" onInitViewProp", charBase, view, r.keys, charBy)
						fix69Expect(t, step+" onRefreshPetProp", petBase, pet, r.keys, petBy)
						fix69Expect(t, step+" resting pet", restBase, b.petPanel(t, 102), r.keys, 0)
					}
					b.call(t, "runeSet", float64(0), float64(hole), float64(bagType), float64(2))
					expect("Lv1", r.lv1)
					b.call(t, "runeSet", float64(1), float64(hole), float64(bagType), float64(2))
					expect("Lv2", 2*r.lv1)
					b.relog(t)
					charBy, petBy := 2*r.lv1, 0.0
					if own == "pet" {
						charBy, petBy = petBy, charBy
					}
					fix69Expect(t, "relog character", charBase, b.charPanel(t), r.keys, charBy)
					fix69Expect(t, "relog pet", petBase, b.petPanel(t, 101), r.keys, petBy)
					b.call(t, "runeRemove", float64(hole), float64(-1), float64(bagType), float64(2))
					expect("removed", 0)
				})
			}
		}
	}
}
