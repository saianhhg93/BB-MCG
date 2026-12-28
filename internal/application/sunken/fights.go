// Builds the enemy side of a Sunken City battle: creatures from the NPC's rows, stats from the M42 table, the week's curse.
package sunken

import (
	"fmt"
	"slices"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata/models"
)

const creatureCaptive = 2346

type GameData interface {
	dungeonrun.CreatureSource
	GetNpcCreaturesByNid(nid int) []*models.NpcCreatureTemplate
	GetMap(id int) *models.MapTemplate
	ListAnswers() []*models.AnswerTemplate
}

func special(creatureID int, rules *combatdomain.BattleRules) bool {
	return creatureID == rules.CaptiveID || creatureID == rules.DeadlineID || creatureID == rules.TwinID || slices.Contains(rules.KillOrder, creatureID)
}

func (s *Service) creatures(f *Fight, followers int) (lead int, rest []int, err error) {
	rows := slices.Clone(s.data.GetNpcCreaturesByNid(f.NPC))
	slices.SortFunc(rows, func(a, b *models.NpcCreatureTemplate) int { return int(a.ID - b.ID) })
	var plain []int
	for _, row := range rows {
		creatureID := int(row.Cid)
		switch {
		case int(row.BossFlag) == 1:
			lead = creatureID
		case special(creatureID, &f.Rules):
			rest = append(rest, creatureID)
		default:
			plain = append(plain, creatureID)
		}
	}
	if lead == 0 {
		return 0, nil, fmt.Errorf("npc %d has no leader creature", f.NPC)
	}
	if len(plain) == 0 {
		plain = []int{lead}
	}
	for i := 0; len(rest) < followers; i++ {
		rest = append(rest, plain[i%len(plain)])
	}
	return lead, rest[:followers], nil
}

func (s *Service) Enemies(c *City, f *Fight, players int) ([]appcombat.NPCTemplateData, error) {
	followers := M42StageFollowers
	switch {
	case f.NPC == npcBoss:
		followers = M42BossFollowers
	case f.Rules.Mirror:
		followers = max(players-1, 0)
	}
	lead, rest, err := s.creatures(f, followers)
	if err != nil {
		return nil, err
	}
	hp, atk := f.HPPct, f.AtkPct
	switch c.Curse {
	case CurseHealth:
		hp += hp * CurseHPPct / 100
	case CurseAttack:
		atk += atk * CurseAtkPct / 100
	}
	fighters := make([]dungeonrun.Fighter, 0, 1+followers)
	for i, creatureID := range append([]int{lead}, rest...) {
		fighter := dungeonrun.Fighter{CreatureID: creatureID, Lead: i == 0, HPPct: hp, AtkPct: atk, DefPct: f.DefPct}
		asLeadHP, asLeadAtk := 1, 1
		if i > 0 {
			asLeadHP, asLeadAtk = 100/dungeonrun.M40FollowerHPPct, 100/dungeonrun.M40FollowerAtkPct
		}
		switch creatureID {
		case f.Rules.TwinID:
			fighter.HPPct, fighter.AtkPct = hp*TwinHPPct/100, atk*TwinAtkPct/100
			if i > 0 {
				fighter.HPPct = fighter.HPPct * 100 / dungeonrun.M40FollowerHPPct
				fighter.AtkPct *= asLeadAtk
			}
		case f.Rules.CaptiveID:
			fighter.HPPct *= asLeadHP
		}
		fighters = append(fighters, fighter)
	}
	return dungeonrun.BuildFormation(s.data, c.Level, M42Stages[c.Stage-1], fighters)
}

func (c *City) BattleContext(runID int64, f *Fight) *combatdomain.BossContext {
	rules := f.Rules
	rules.MaxRounds = c.RoundLimit(f.Rounds)
	rules.Card = &combatdomain.BattleCard{Type: BattleCardType, Stage: c.Stage, Floor: c.FloorNo()}
	return &combatdomain.BossContext{
		BossNID:       f.NPC,
		Source:        "stage",
		StageKey:      StageKey,
		StageFloor:    c.FloorNo(),
		InstanceRunID: runID,
		SpawnSlot:     f.Slot,
		Rules:         &rules,
	}
}
