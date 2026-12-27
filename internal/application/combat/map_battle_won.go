// Notice of ordinary map battles won by players, sent once per battle, for map objectives such as hunted creatures.
package combat

import (
	"context"

	"mcgame-server/internal/domain/combat"
)

type MapBattleRecorder interface {
	OnMapBattleWon(ctx context.Context, mapID int, playerIDs []int64, creatureIDs []int)
}

func (s *Service) SetMapBattleRecorder(r MapBattleRecorder) {
	s.mapBattle = r
}

func (s *Service) recordMapBattleWon(ctx context.Context, battle *combat.Battle, winner combat.Side) {
	if s.mapBattle == nil || winner != combat.SidePlayer || battle.PlayerFled || battle.BattleType == combat.BattleTypePVP {
		return
	}
	if battle.BossCtx != nil && battle.BossCtx.Source == "stage" {
		return
	}
	if !battle.MarkStageRecorded() {
		return
	}
	var playerIDs []int64
	for _, p := range battle.GetParticipantsBySide(combat.SidePlayer) {
		if p != nil && p.EntityType == combat.ParticipantTypeCharacter && p.EntityID > 0 {
			playerIDs = append(playerIDs, p.EntityID)
		}
	}
	var creatureIDs []int
	for _, p := range battle.GetParticipantsBySide(combat.SideEnemy) {
		if p != nil && p.EntityType == combat.ParticipantTypeCreature {
			creatureIDs = append(creatureIDs, int(p.EntityID))
		}
	}
	if len(playerIDs) > 0 && len(creatureIDs) > 0 {
		s.mapBattle.OnMapBattleWon(ctx, battle.MapID, playerIDs, creatureIDs)
	}
}
