// FIX_55: main and sub artifacts carry skills, the worn ones are in the skill list and in the stats, and a piece that is
// taken off, swapped or broken takes them away again. Template rows are those of the live tables.
package magicweapon

import (
	"context"
	"slices"
	"testing"

	appitem "mcgame-server/internal/application/item"
	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type altar struct {
	ctx     context.Context
	items   *memrepo.Items
	skills  *memrepo.Skills
	data    *gamedata.Manager
	item    *appitem.Service
	granter *SkillGranter
}

func newAltar(t *testing.T, items ...*domainitem.Item) *altar {
	t.Helper()
	data := memrepo.GameData(t, map[string][]string{
		"TBL_EQUIPT_TEMPLATE": {
			`{"id":1348,"kind":8,"type":800,"position":15,"color":-1,"artifactSkill":"4879|7-2|7-3|7-4","stackMax":1}`,
			`{"id":1418,"kind":8,"type":801,"position":16,"color":0,"artifactSkill":"7-11","stackMax":1}`,
			`{"id":1430,"kind":8,"type":801,"position":17,"color":2,"artifactSkill":"7-22","stackMax":1}`,
			`{"id":1663,"kind":8,"type":801,"position":20,"color":2,"artifactSkill":"7-25","stackMax":1}`,
		},
		"TBL_SKILL": {
			`{"id":401,"kind":1,"level":1,"use_env":1}`,
			`{"id":4879,"kind":1,"level":1,"use_env":5}`,
			`{"id":4771,"kind":2,"level":1,"use_env":5,"buff_id":1555}`,
			`{"id":4764,"kind":2,"level":1,"use_env":5,"buff_id":1546}`,
			`{"id":4786,"kind":2,"level":1,"use_env":5,"buff_id":1567}`,
			`{"id":4907,"kind":2,"level":1,"use_env":5,"buff_id":1659}`,
			`{"id":4918,"kind":2,"level":1,"use_env":5,"buff_id":1649}`,
			`{"id":5394,"kind":2,"level":1,"use_env":5,"buff_id":1964}`,
		},
		"TBL_BUFF": {
			`{"id":1555,"kind":3,"percent_flag":1,"prop1":1,"prop_num1":5}`, `{"id":1546,"kind":3,"percent_flag":1,"prop1":4,"prop_num1":5}`,
			`{"id":1567,"kind":3,"percent_flag":1}`, `{"id":1659,"kind":3,"percent_flag":1,"prop1":1,"prop_num1":17}`,
			`{"id":1649,"kind":3,"percent_flag":1,"prop1":1,"prop_num1":7}`, `{"id":1964,"kind":3,"percent_flag":-1,"prop1":34,"prop_num1":9}`,
		},
	})
	a := &altar{ctx: context.Background(), items: memrepo.NewItems(items...), skills: memrepo.NewSkills(1, 401), data: data}
	a.item = appitem.NewService(a.items, zap.NewNop())
	a.item.SetGameDataManager(data)
	a.granter = NewSkillGranter(a.item, appskill.NewService(a.skills, zap.NewNop()), data, zap.NewNop())
	a.granter.skills.SetGameDataManager(data)
	a.item.AddCharacterBonusProvider(a.granter)
	return a
}

func (a *altar) hero() *domainchar.Character {
	hero := &domainchar.Character{ID: 1, MaxHP: 1000, Attack: 1000}
	hero.ApplyEquipmentBonuses(a.item.AggregateEquipmentStats(a.ctx, 1))
	return hero
}

func (a *altar) expect(t *testing.T, step string, hp, attack int, skills ...int) {
	t.Helper()
	if err := a.granter.Sync(a.ctx, 1); err != nil {
		t.Fatal(err)
	}
	slices.Sort(skills)
	if hero := a.hero(); hero.MaxHP != hp || hero.Attack != attack || !slices.Equal(a.skills.IDs(1), skills) {
		t.Fatalf("%s: hp %d attack %d skills %v, want %d %d %v", step, hero.MaxHP, hero.Attack, a.skills.IDs(1), hp, attack, skills)
	}
}

func relic(id int64, tid, position int, skills ...int) *domainitem.Item {
	it := &domainitem.Item{ID: id, CharacterID: 1, TemplateID: tid, ItemType: domainitem.ItemTypeEquipment, SlotType: domainitem.SlotTypeBag, SlotIndex: int(id),
		StackCount: 1, Properties: map[string]interface{}{}}
	for index, skill := range skills {
		domainmw.SetTSlot(it, index+1, skill)
	}
	if position > 0 {
		it.SlotType, it.SlotIndex = domainitem.SlotTypeEquipped, position-1
	}
	return it
}

func (a *altar) move(t *testing.T, id int64, slotType domainitem.SlotType, index int) {
	t.Helper()
	if err := a.items.MoveItem(a.ctx, id, slotType, index); err != nil {
		t.Fatal(err)
	}
}

func TestFIX55_WornArtifactsGiveTheirPassives(t *testing.T) {
	a := newAltar(t, relic(10, 1348, 0, 4879, 4771, 4764, 4786), relic(11, 1418, 0, 4918), relic(12, 1430, 0, 4907), relic(13, 1663, 0, 4907))
	a.expect(t, "nothing worn", 1000, 1000, 401)
	a.move(t, 10, domainitem.SlotTypeEquipped, domainmw.SlotPositionMain-1)
	a.expect(t, "main", 1050, 1050, 401, 4879, 4771, 4764, 4786)
	if got := a.hero().FinalDebuffResiRate; got != 5 {
		t.Fatalf("Thần Hựu gives %v debuff resistance, want 5", got)
	}
	a.move(t, 11, domainitem.SlotTypeEquipped, domainmw.SlotPositionSub1-1)
	a.expect(t, "main and sub", 1120, 1050, 401, 4879, 4771, 4764, 4786, 4918)
	a.move(t, 12, domainitem.SlotTypeEquipped, domainmw.SlotPositionSub2-1)
	a.move(t, 13, domainitem.SlotTypeEquipped, domainmw.SlotPositionSub5-1)
	a.expect(t, "two subs with one skill", 1290, 1050, 401, 4879, 4771, 4764, 4786, 4918, 4907)
	a.move(t, 12, domainitem.SlotTypeBag, 12)
	a.expect(t, "one of them left", 1290, 1050, 401, 4879, 4771, 4764, 4786, 4918, 4907)

	zero, full := 0, 100
	main := a.items.Get(10)
	main.Durability, main.MaxDurability = &zero, &full
	a.items.Put(main)
	a.expect(t, "broken main", 1240, 1000, 401, 4918, 4907)

	for _, id := range []int64{10, 11, 13} {
		a.move(t, id, domainitem.SlotTypeBag, int(id))
	}
	a.expect(t, "all off", 1000, 1000, 401)
}

func TestFIX55_OldPiecesGetTheirSkillsOnce(t *testing.T) {
	a := newAltar(t, relic(10, 1348, domainmw.SlotPositionMain), relic(11, 1418, domainmw.SlotPositionSub1), relic(12, 1430, domainmw.SlotPositionSub2))
	if err := a.granter.Sync(a.ctx, 1); err != nil {
		t.Fatal(err)
	}
	main, white, blue := domainmw.Skills(a.items.Get(10)), domainmw.Skills(a.items.Get(11)), domainmw.Skills(a.items.Get(12))
	if len(main) != 4 || main[0] != 4879 || len(white) != 1 || len(blue) != 1 {
		t.Fatalf("skills %v %v %v", main, white, blue)
	}
	for _, id := range main[1:] {
		if domainmw.IsSubPassive(id) {
			t.Fatalf("main artifact rolled sub passive %d", id)
		}
	}
	if !slices.Contains([]int{4908, 4909, 4910, 4915, 4916, 4917, 4918, 5392}, white[0]) || !slices.Contains([]int{4897, 4898, 4899, 4904, 4905, 4906, 4907, 5394}, blue[0]) {
		t.Fatalf("sub passives %v %v are not of the grade of the colour", white, blue)
	}
	if err := a.granter.Sync(a.ctx, 1); err != nil {
		t.Fatal(err)
	}
	if again := domainmw.Skills(a.items.Get(10)); !slices.Equal(again, main) {
		t.Fatalf("skills rolled again: %v then %v", main, again)
	}
}

func TestFIX55_NewPiecesAreMadeWithSkills(t *testing.T) {
	a := newAltar(t)
	for tid, count := range map[int]int{1348: 4, 1418: 1, 1663: 1} {
		made, err := a.item.AddItem(a.ctx, 1, tid, domainitem.ItemTypeEquipment, 1)
		if err != nil {
			t.Fatal(err)
		}
		if got := domainmw.Skills(made); len(got) != count {
			t.Fatalf("artifact %d made with skills %v, want %d", tid, got, count)
		}
	}
}
