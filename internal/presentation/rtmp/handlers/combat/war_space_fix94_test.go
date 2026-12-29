// FIX_94 tests: creature 591 meets players on map 47, and drops the parts of Dê Con there at the balance rate but nowhere else.
package combat

import (
	"context"
	"testing"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata/models"
)

func TestWarSpaceMonsterIsMetOnMap47(t *testing.T) {
	rows := []*models.MapCreatureTemplate{{Cid: 587, EndRate: 99}, {Cid: 591, StartRate: 99, EndRate: 100, BossFlag: 2}, {Cid: 999, BossFlag: 1}}
	if got := filterRandomEncounterCreatures(47, rows); len(got) != 2 || int(got[1].Cid) != 591 {
		t.Fatalf("map 47 meets %+v", got)
	}
}

func TestWarSpacePartsDropOnlyOnMap47(t *testing.T) {
	for _, mapID := range []int{47, 577} {
		h, svc, _, items := setupMap577CombatHandler(t, mapID, 100, -1, true)
		gd := h.gameData
		loadKGJSONTable(t, gd, models.TableItemTemplate, []models.ItemTemplateTemplate{{ID: 1879, Name: "Đầu Quái Vật", StackMax: 99, Type: 508}})
		loadKGJSONTable(t, gd, models.TableCreatureLoot, []models.CreatureLootTemplate{{ID: 1, Cid: 591, ItemID: 1879, Rate: 0, QtyMin: 1, QtyMax: 1, Type: 29, Qid: -1}})
		svc.SetLootRateRule(dungeonrun.WarSpaceLootRate)
		const kills = 300
		for i := 0; i < kills; i++ {
			b := combatdomain.NewBattle(combatdomain.BattleTypePVE, mapID)
			hero := combatdomain.NewParticipant("77", "Hero", combatdomain.SidePlayer, false)
			hero.EntityType, hero.EntityID, hero.IsAlive = combatdomain.ParticipantTypeCharacter, 77, true
			mob := combatdomain.NewParticipant("m", "591", combatdomain.SideEnemy, true)
			mob.EntityType, mob.EntityID, mob.IsAlive = combatdomain.ParticipantTypeCreature, 591, false
			b.AddParticipant(hero)
			b.AddParticipant(mob)
			svc.EndBattle(context.Background(), b, combatdomain.SidePlayer)
		}
		all, err := items.GetAllItems(context.Background(), 77)
		if err != nil {
			t.Fatal(err)
		}
		got := 0
		for _, it := range all {
			if it.TemplateID == 1879 {
				got += it.StackCount
			}
		}
		if mapID == 577 && got != 0 {
			t.Fatalf("map 577 dropped %d parts", got)
		}
		if mapID == 47 && (got < 75 || got > 165) {
			t.Fatalf("map 47 dropped %d parts in %d kills, want about 120", got, kills)
		}
	}
}
