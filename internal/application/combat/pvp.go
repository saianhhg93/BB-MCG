// Open-sourced by BaoLT

package combat

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/combat"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (s *Service) StartPVPBattle(ctx context.Context, attackerID, targetID int64, mapID, channelID int) (*combat.Battle, error) {
	if attackerID == 0 || targetID == 0 || attackerID == targetID {
		return nil, pkgerrors.ErrInvalidArgs
	}

	for _, charID := range []int64{attackerID, targetID} {
		existing, _ := s.battleRepo.GetByParticipant(fmt.Sprintf("%d", charID))
		if existing != nil && existing.IsActive() {
			if !s.resolveDefeatedPlayerBattle(ctx, charID, existing) {
				return nil, pkgerrors.ErrInBattle
			}
		}
	}

	battle := combat.NewBattle(combat.BattleTypePVP, mapID)
	battle.ChannelID = channelID

	attackerChar, err := s.buildPlayerParticipant(ctx, attackerID, combat.PosPlayerCharCenter.ToInt())
	if err != nil {
		return nil, err
	}
	battle.AddParticipant(attackerChar)
	s.addPetParticipant(ctx, battle, attackerID, combat.PosPlayerPetCenter.ToInt())

	targetChar, err := s.buildPlayerParticipant(ctx, targetID, combat.PosEnemyCharCenter.ToInt())
	if err != nil {
		return nil, err
	}
	targetChar.Side = combat.SideEnemy
	battle.AddParticipant(targetChar)

	if targetPet, _ := s.getBattlePet(ctx, targetID); targetPet != nil {
		targetPetParticipant := s.buildPetParticipantFromPet(targetPet, targetID, combat.PosEnemyPetCenter.ToInt())
		if targetPetParticipant != nil {
			targetPetParticipant.Side = combat.SideEnemy
			battle.AddParticipant(targetPetParticipant)
		}
	}

	s.applyBattleClassPassives(ctx, battle)
	battle.Start()
	s.initBattleFieldID(ctx, battle, attackerID)

	if err := s.battleRepo.Store(battle); err != nil {
		return nil, err
	}

	s.logger.Info("PVP battle started",
		zap.String("battle_id", battle.ID),
		zap.String("battle_field_id", battle.BattleFieldID),
		zap.Int64("attacker", attackerID),
		zap.Int64("target", targetID),
		zap.Int("map_id", mapID))

	return battle, nil
}

func (s *Service) StartTeamPVPBattle(ctx context.Context, teamA, teamB []int64, mapID, channelID int) (*combat.Battle, error) {
	if len(teamA) == 0 || len(teamB) == 0 || len(teamA) > 5 || len(teamB) > 5 {
		return nil, pkgerrors.ErrInvalidArgs
	}
	seen := make(map[int64]bool, len(teamA)+len(teamB))
	allIDs := make([]int64, 0, len(teamA)+len(teamB))
	for _, cid := range teamA {
		if cid <= 0 || seen[cid] {
			return nil, pkgerrors.ErrInvalidArgs
		}
		seen[cid] = true
		allIDs = append(allIDs, cid)
	}
	for _, cid := range teamB {
		if cid <= 0 || seen[cid] {
			return nil, pkgerrors.ErrInvalidArgs
		}
		seen[cid] = true
		allIDs = append(allIDs, cid)
	}
	for _, charID := range allIDs {
		existing, _ := s.battleRepo.GetByParticipant(fmt.Sprintf("%d", charID))
		if existing != nil && existing.IsActive() {
			if !s.resolveDefeatedPlayerBattle(ctx, charID, existing) {
				return nil, pkgerrors.ErrInBattle
			}
		}
	}

	battle := combat.NewBattle(combat.BattleTypePVP, mapID)
	battle.ChannelID = channelID

	for i, charID := range teamA {
		pChar, err := s.buildPlayerParticipant(ctx, charID, combat.PlayerCharPositions[i].ToInt())
		if err != nil {
			return nil, err
		}
		pChar.Side = combat.SidePlayer
		battle.AddParticipant(pChar)
		s.addPetParticipant(ctx, battle, charID, combat.PlayerPetPositions[i].ToInt())
	}

	for i, charID := range teamB {
		pChar, err := s.buildPlayerParticipant(ctx, charID, combat.EnemyCharPositions[i].ToInt())
		if err != nil {
			return nil, err
		}
		pChar.Side = combat.SideEnemy
		battle.AddParticipant(pChar)
		if pet, _ := s.getBattlePet(ctx, charID); pet != nil {
			pPet := s.buildPetParticipantFromPet(pet, charID, combat.EnemyPetPositions[i].ToInt())
			if pPet != nil {
				pPet.Side = combat.SideEnemy
				battle.AddParticipant(pPet)
			}
		}
	}

	s.applyBattleClassPassives(ctx, battle)
	battle.Start()
	s.initBattleFieldID(ctx, battle, teamA[0])
	if err := s.battleRepo.Store(battle); err != nil {
		return nil, err
	}

	s.logger.Info("Team PVP battle started",
		zap.String("battle_id", battle.ID),
		zap.Int("team_a_size", len(teamA)),
		zap.Int("team_b_size", len(teamB)),
		zap.Int("map_id", mapID))

	return battle, nil
}
