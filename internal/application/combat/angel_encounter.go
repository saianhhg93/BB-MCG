// Optional wild-victory encounter hook for Angel Blessing (Thiên Sứ Hạ Phàm).
package combat

import (
	"context"
	"sort"

	domcombat "mcgame-server/internal/domain/combat"
)

type AngelEncounterRoller interface {
	OnWildBattleVictory(ctx context.Context, charIDs []int64, levels []int)
}

func (s *Service) SetAngelEncounterRoller(r AngelEncounterRoller) {
	s.angelRoller = r
}

func (s *Service) rollAngelEncounters(ctx context.Context, battle *domcombat.Battle, winner domcombat.Side) {
	if s.angelRoller == nil || battle == nil || !battle.IsWildEncounter || winner != domcombat.SidePlayer || battle.PlayerFled || battle.BattleType == domcombat.BattleTypePVP || battle.BossCtx != nil {
		return
	}
	levelByChar := make(map[int64]int)
	for _, p := range battle.GetParticipantsBySide(domcombat.SidePlayer) {
		if p == nil || p.EntityType != domcombat.ParticipantTypeCharacter || p.EntityID <= 0 {
			continue
		}
		if _, seen := levelByChar[p.EntityID]; seen {
			continue
		}
		level := p.Level
		if s.charRepo != nil {
			if c, err := s.charRepo.FindByID(ctx, p.EntityID); err == nil && c != nil && c.Level > 0 {
				level = c.Level
			}
		}
		levelByChar[p.EntityID] = level
	}
	if len(levelByChar) == 0 {
		return
	}
	charIDs := make([]int64, 0, len(levelByChar))
	for id := range levelByChar {
		charIDs = append(charIDs, id)
	}
	sort.Slice(charIDs, func(i, j int) bool { return charIDs[i] < charIDs[j] })
	levels := make([]int, len(charIDs))
	for i, id := range charIDs {
		levels[i] = levelByChar[id]
	}
	s.angelRoller.OnWildBattleVictory(ctx, charIDs, levels)
}
