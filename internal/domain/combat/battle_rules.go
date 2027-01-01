// Special rules one battle may carry: its own round limit, a round window in which it must be won, enemies that must live,
// die early or die in order, twins that revive each other, a tide that heals the team, a boss that changes phase,
// players who are stronger for this battle only, and enemies that cast skills in turn (battle_enemy_skills.go).
//
// A battle without rules behaves exactly as before, with the usual 30 rounds.
package combat

import "slices"

type BattleCard struct {
	Type  int
	Stage int
	Floor int
}

type BattleRules struct {
	MaxRounds      int
	WinFrom        int
	WinTo          int
	CaptiveID      int
	DeadlineID     int
	DeadlineRound  int
	KillOrder      []int
	TeamHealPct    int
	TwinID         int
	TwinHPPct      int
	ReflectPct     int
	Mirror         bool
	PlayerBoostPct int
	LeadHP         int
	PhaseHPPct     int
	PhaseSkills    [][]int
	EnemySkills    map[int][]int
	HealSkills     []int
	Card           *BattleCard
}

type ruleState struct {
	broken   bool
	phase    int
	twinDown map[string]int
}

func (b *Battle) Rules() *BattleRules {
	if b == nil || b.BossCtx == nil {
		return nil
	}
	return b.BossCtx.Rules
}

func (r *BattleRules) RoundLimit() int {
	switch {
	case r == nil:
		return MaxRounds
	case r.WinTo > 0:
		return r.WinTo
	case r.MaxRounds > 0:
		return r.MaxRounds
	}
	return MaxRounds
}

func (b *Battle) LeadEnemy() *Participant {
	for _, p := range b.GetParticipantsBySide(SideEnemy) {
		if p.BossFlag == 1 {
			return p
		}
	}
	return nil
}

func (r *BattleRules) captive(p *Participant) bool {
	return r != nil && r.CaptiveID > 0 && p.IsNPC && p.Side == SideEnemy && p.EntityID == int64(r.CaptiveID)
}

func (b *Battle) enemiesOf(creatureID int) (alive, dead int) {
	for _, p := range b.GetParticipantsBySide(SideEnemy) {
		if p.EntityID != int64(creatureID) {
			continue
		}
		if p.IsAlive {
			alive++
		} else {
			dead++
		}
	}
	return alive, dead
}

func (b *Battle) outOfOrder(order []int) bool {
	waiting := false
	for _, creatureID := range order {
		alive, dead := b.enemiesOf(creatureID)
		if dead > 0 && waiting {
			return true
		}
		waiting = waiting || alive > 0
	}
	return false
}

func (b *Battle) verdict(ended bool, winner Side) (bool, Side) {
	rules := b.Rules()
	if rules == nil {
		return ended, winner
	}
	if ended && winner == SideEnemy {
		return true, SideEnemy
	}
	if rules.CaptiveID > 0 {
		if _, dead := b.enemiesOf(rules.CaptiveID); dead > 0 {
			return true, SideEnemy
		}
		ended = !slices.ContainsFunc(b.GetAliveParticipants(SideEnemy), func(p *Participant) bool { return !rules.captive(p) })
	}
	if b.ruleState.broken || b.outOfOrder(rules.KillOrder) {
		return true, SideEnemy
	}
	if ended && b.CurrentRound < rules.WinFrom {
		return true, SideEnemy
	}
	return ended, SidePlayer
}

func (b *Battle) ruledTarget(side Side) *Participant {
	rules := b.Rules()
	if rules == nil || side != SideEnemy {
		return nil
	}
	alive := b.GetAliveParticipants(SideEnemy)
	for _, creatureID := range append([]int{rules.DeadlineID}, rules.KillOrder...) {
		if i := slices.IndexFunc(alive, func(p *Participant) bool { return creatureID > 0 && p.EntityID == int64(creatureID) }); i >= 0 {
			return alive[i]
		}
	}
	if rules.CaptiveID > 0 {
		if i := slices.IndexFunc(alive, func(p *Participant) bool { return !rules.captive(p) }); i >= 0 {
			return alive[i]
		}
	}
	return nil
}

func (b *Battle) ruledCommand(npc *Participant) *BattleCommand {
	rules := b.Rules()
	if rules == nil {
		return nil
	}
	if cmd := b.castInTurn(npc, rules); cmd != nil {
		return cmd
	}
	if rules.captive(npc) {
		return &BattleCommand{ActorID: npc.ID, ActionType: ClientActionTimeout}
	}
	if npc.FocusID != "" {
		if foe := b.GetParticipant(npc.FocusID); foe != nil && foe.IsAlive {
			return &BattleCommand{ActorID: npc.ID, TargetID: foe.ID, ActionType: ClientActionAttack}
		}
	}
	if npc.BossFlag != 1 || b.ruleState.phase >= len(rules.PhaseSkills) {
		return nil
	}
	cycle := rules.PhaseSkills[b.ruleState.phase]
	if len(cycle) == 0 || cycle[b.CurrentRound%len(cycle)] <= 0 {
		return nil
	}
	target := SelectFrontlineTarget(b, SidePlayer)
	if target == nil {
		return nil
	}
	return &BattleCommand{ActorID: npc.ID, TargetID: target.ID, ActionType: ClientActionSkill, SkillID: cycle[b.CurrentRound%len(cycle)]}
}

func (tp *TurnProcessor) endRoundByRules(result *RoundResult) {
	rules := tp.battle.Rules()
	if rules == nil {
		return
	}
	round := tp.battle.CurrentRound
	if alive, _ := tp.battle.enemiesOf(rules.DeadlineID); rules.DeadlineRound > 0 && alive > 0 && round+1 >= rules.DeadlineRound {
		tp.battle.ruleState.broken = true
		result.BattleEnded, result.Winner = true, SideEnemy
		return
	}
	if rules.TeamHealPct > 0 {
		for _, p := range tp.battle.GetAliveParticipants(SidePlayer) {
			if tp.heal(p, p.MaxHP*rules.TeamHealPct/100) > 0 {
				tp.showRule(result, tp.stateAction(p, map[string]interface{}{"rHp": p.CurrentHP}))
			}
		}
	}
	tp.reviveTwins(result, rules, round)
	tp.changePhase(result, rules)
}

func (tp *TurnProcessor) showRule(result *RoundResult, action *BattleAction) {
	tp.battle.AddAction(action)
	result.Actions = append(result.Actions, action)
}

func (tp *TurnProcessor) reviveEnemy(result *RoundResult, p *Participant, hpPct int) {
	p.IsAlive = true
	p.CurrentHP = max(p.MaxHP*hpPct/100, 1)
	tp.statusManager.ClearEffects(p.ID)
	tp.showRule(result, tp.stateAction(p, map[string]interface{}{"reborn": p.CurrentHP}))
}

func (tp *TurnProcessor) reviveTwins(result *RoundResult, rules *BattleRules, round int) {
	if rules.TwinID <= 0 {
		return
	}
	alive, _ := tp.battle.enemiesOf(rules.TwinID)
	state := &tp.battle.ruleState
	for _, p := range tp.battle.GetParticipantsBySide(SideEnemy) {
		if p.EntityID != int64(rules.TwinID) || p.IsAlive || alive == 0 {
			continue
		}
		fell, known := state.twinDown[p.ID]
		if !known {
			if state.twinDown == nil {
				state.twinDown = make(map[string]int)
			}
			state.twinDown[p.ID] = round
			continue
		}
		if round > fell {
			delete(state.twinDown, p.ID)
			tp.reviveEnemy(result, p, rules.TwinHPPct)
		}
	}
}

func (tp *TurnProcessor) changePhase(result *RoundResult, rules *BattleRules) {
	lead := tp.battle.LeadEnemy()
	if rules.PhaseHPPct <= 0 || tp.battle.ruleState.phase > 0 || lead == nil || !lead.IsAlive || lead.CurrentHP*100 > lead.MaxHP*rules.PhaseHPPct {
		return
	}
	tp.battle.ruleState.phase = 1
	for _, p := range tp.battle.GetParticipantsBySide(SideEnemy) {
		if !p.IsAlive {
			tp.reviveEnemy(result, p, 100)
		}
	}
}

func (b *Battle) StartInPhase(phase int) {
	b.ruleState.phase = phase
}

func (tp *TurnProcessor) keepBodies(actions []*BattleAction) {
	rules := tp.battle.Rules()
	if rules == nil || (rules.TwinID <= 0 && rules.PhaseHPPct <= 0) {
		return
	}
	for _, action := range actions {
		if action != nil && action.ActionType == ActionTypeDie {
			action.IsNPC = false
		}
	}
}
