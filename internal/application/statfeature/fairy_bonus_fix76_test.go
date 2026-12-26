// FIX_76: the guarding fairy raises its owner, a resting one does not, and the bonus follows level, satiety and skills.
package statfeature

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFIX76_GuardingFairyRaisesItsOwner(t *testing.T) {
	ctx := context.Background()
	features := memrepo.NewFeatures()
	svc := NewService(features, zap.NewNop())
	svc.SetGameDataManager(memrepo.GameData(t, memrepo.FairyTables(t)))
	owner := func(change map[string]interface{}) *domainchar.Character {
		t.Helper()
		entry := map[string]interface{}{"id": 1, "tid": 11, "state": 1, "exp": 1, "gexp": 500, "doh": 7500, "ste": 50.0, "steG": 5.0, "sta": 60.0, "staG": 6.0, "ener": 150.0, "enerG": 15.0}
		for key, value := range change {
			entry[key] = value
		}
		if err := features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{CharacterID: 1, FeatureKey: "fairy", State: map[string]interface{}{"fairy": map[string]interface{}{"1": entry}}}); err != nil {
			t.Fatal(err)
		}
		hero := &domainchar.Character{ID: 1, Level: 80, Strength: 100, Stamina: 100, Spirit: 100}
		hero.RecalculateStats()
		hero.ApplyEquipmentBonuses(svc.AggregateCharacterStatBonuses(ctx, 1))
		return hero
	}
	rest := owner(map[string]interface{}{"state": 0})
	guard := owner(nil)
	if guard.Attack <= rest.Attack || guard.MaxHP <= rest.MaxHP {
		t.Fatalf("guarding: attack %d -> %d, hp %d -> %d", rest.Attack, guard.Attack, rest.MaxHP, guard.MaxHP)
	}
	if hungry := owner(map[string]interface{}{"doh": 0}); hungry.Attack != rest.Attack || hungry.MaxHP != rest.MaxHP {
		t.Fatalf("satiety 0 converts nothing: %d %d", hungry.Attack, rest.Attack)
	}
	for name, change := range map[string]map[string]interface{}{
		"level": {"exp": 123500}, "growth": {"exp": 123500, "gexp": 10437500}, "passive": {"skillFlag": map[string]interface{}{"s1": 5917}},
	} {
		if better := owner(change); better.Attack <= guard.Attack {
			t.Errorf("%s: attack %d, was %d", name, better.Attack, guard.Attack)
		}
	}
	if active := owner(map[string]interface{}{"skillFlag": map[string]interface{}{"s1": 6236}}); active.Attack != guard.Attack {
		t.Errorf("an active skill is only for battle: %d", active.Attack)
	}
	if again := owner(nil); again.Attack != guard.Attack || again.MaxHP != guard.MaxHP {
		t.Error("the same row gives other stats after a relog")
	}
}
