// Applies the special rules of a stage battle to its fighters before the first round, and reads back the leader's health.
package combat

import "mcgame-server/internal/domain/combat"

const mirrorNamePrefix = "Bóng Nước "

func applyBattleRules(battle *combat.Battle) {
	rules := battle.Rules()
	if rules == nil {
		return
	}
	boostPlayers(battle, rules.PlayerBoostPct)
	enemies := battle.GetParticipantsBySide(combat.SideEnemy)
	if rules.Mirror {
		mirrorPlayers(battle, enemies)
	}
	for _, enemy := range enemies {
		enemy.ReflectPct = rules.ReflectPct
	}
	if lead := battle.LeadEnemy(); lead != nil && rules.LeadHP > 0 {
		lead.CurrentHP = min(rules.LeadHP, lead.MaxHP)
		if rules.PhaseHPPct > 0 && lead.CurrentHP*100 <= lead.MaxHP*rules.PhaseHPPct {
			battle.StartInPhase(1)
		}
	}
}

func boostPlayers(battle *combat.Battle, pct int) {
	if pct <= 0 {
		return
	}
	for _, p := range battle.GetParticipantsBySide(combat.SidePlayer) {
		for _, stat := range []*int{&p.Attack, &p.MagicAttack, &p.Defense, &p.MagicDefense, &p.Speed, &p.MaxHP, &p.CurrentHP} {
			*stat += *stat * pct / 100
		}
	}
}

func mirrorPlayers(battle *combat.Battle, enemies []*combat.Participant) {
	next := 0
	for _, player := range battle.GetParticipantsBySide(combat.SidePlayer) {
		if player.EntityType != combat.ParticipantTypeCharacter || next >= len(enemies) {
			continue
		}
		shadow := enemies[next]
		next++
		copied := *player
		copied.ID, copied.Side, copied.IsNPC = shadow.ID, shadow.Side, true
		copied.Name = mirrorNamePrefix + player.Name
		copied.EntityType, copied.EntityID = shadow.EntityType, shadow.EntityID
		copied.ResCode, copied.IconCode, copied.ColorCode = shadow.ResCode, shadow.IconCode, shadow.ColorCode
		copied.BossFlag, copied.WithCloud, copied.Position = shadow.BossFlag, shadow.WithCloud, shadow.Position
		copied.ExpReward, copied.OwnerID = shadow.ExpReward, 0
		copied.CurrentHP, copied.CurrentMP = player.MaxHP, player.MaxMP
		copied.LearnedSkillIDs, copied.FairySkills = nil, nil
		copied.SkillOverrides, copied.PetSkills = nil, nil
		copied.SkillRampCounts, copied.ElementChain, copied.DecoInfo = nil, nil, nil
		copied.FocusID = player.ID
		*shadow = copied
	}
}

func leadEnemyHP(battle *combat.Battle) int {
	if lead := battle.LeadEnemy(); lead != nil {
		return lead.CurrentHP
	}
	return 0
}
