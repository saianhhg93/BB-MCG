// Enemies that cast skills in turn: each creature id has its own cycle, one entry per round, 0 for a plain attack.
// Creatures of the same kind start one step apart by seat, so they do not all cast in the same round.
// A healing skill goes to the weakest wounded ally and becomes a plain attack when nobody is wounded.
package combat

import "slices"

func (b *Battle) seatOf(npc *Participant) int {
	seat := 0
	for _, p := range b.GetParticipantsBySide(SideEnemy) {
		if p.EntityID == npc.EntityID && p.Position < npc.Position {
			seat++
		}
	}
	return seat
}

func (b *Battle) weakestEnemy() *Participant {
	var weakest *Participant
	for _, p := range b.GetAliveParticipants(SideEnemy) {
		if p.CurrentHP >= p.MaxHP {
			continue
		}
		if weakest == nil || p.CurrentHP*weakest.MaxHP < weakest.CurrentHP*p.MaxHP {
			weakest = p
		}
	}
	return weakest
}

func (b *Battle) castInTurn(npc *Participant, rules *BattleRules) *BattleCommand {
	cycle := rules.EnemySkills[int(npc.EntityID)]
	if len(cycle) == 0 || !npc.IsNPC || npc.Side != SideEnemy {
		return nil
	}
	skillID := cycle[(max(b.CurrentRound, 1)-1+b.seatOf(npc))%len(cycle)]
	if skillID <= 0 {
		return nil
	}
	target := SelectFrontlineTarget(b, SidePlayer)
	if slices.Contains(rules.HealSkills, skillID) {
		target = b.weakestEnemy()
	}
	if target == nil {
		return nil
	}
	return &BattleCommand{ActorID: npc.ID, TargetID: target.ID, ActionType: ClientActionSkill, SkillID: skillID}
}
