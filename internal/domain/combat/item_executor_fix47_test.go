// FIX_47 regression tests: a battle potion reaches the chosen ally, and a pet's order spends its owner's item.
package combat

import "testing"

type fix47Potion struct {
	owner  int64
	target string
	uses   int
}

func (p *fix47Potion) ExecuteItemUse(req ItemUseRequest) ItemUseResult {
	p.owner, p.target = req.OwnerID, req.Target.ID
	p.uses++
	return ItemUseResult{HPRestored: 300, MPRestored: 40, Consumed: true}
}

func TestFix47_BattlePotionReachesTheChosenAlly(t *testing.T) {
	for _, c := range []struct{ actor, target, want string }{
		{"1", "pet_9", "pet_9"},
		{"1", "15", "pet_9"},
		{"pet_9", "pet_9", "pet_9"},
		{"pet_9", "1", "1"},
		{"1", "npc_1", "1"},
	} {
		b, player, pet, _ := fix45Battle()
		for _, p := range []*Participant{player, pet} {
			p.CurrentHP, p.MaxMP = 100, 100
		}
		potion := &fix47Potion{}
		tp := NewTurnProcessor(b, nil)
		tp.SetItemHandler(potion)
		actions := tp.executeCommand(b.GetParticipant(c.actor), &BattleCommand{ActorID: c.actor, TargetID: c.target, ActionType: ClientActionItem, ItemSlot: 5})
		got := b.GetParticipant(c.want)
		if potion.uses != 1 || potion.owner != 1 || potion.target != c.want || got.CurrentHP != 400 || got.CurrentMP != 40 {
			t.Fatalf("%+v: %+v, hp %d mp %d", c, potion, got.CurrentHP, got.CurrentMP)
		}
		assertPlayable(t, actions)
	}
}
