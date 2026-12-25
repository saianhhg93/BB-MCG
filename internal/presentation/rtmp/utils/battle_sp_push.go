// Shared helpers to push a character's battle SP (on battle start) and saved outside-battle SP (on battle end) via onUPP.
// Matches participants strictly by character id and EntityType so multi-character battles (PvP) never mix players.
package utils

import (
	"strconv"

	combatdomain "mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

type BattleSPCallbackSender interface {
	SendCallback(method string, args ...interface{}) error
}

func findBattleCharacterParticipant(characterID string, participants []*combatdomain.Participant) *combatdomain.Participant {
	if characterID == "" {
		return nil
	}
	for _, p := range participants {
		if p == nil || p.EntityType != combatdomain.ParticipantTypeCharacter {
			continue
		}
		if p.ID == characterID || strconv.FormatInt(p.EntityID, 10) == characterID {
			return p
		}
	}
	return nil
}

func SendBattleStartCharacterSP(conn BattleSPCallbackSender, characterID string, participants []*combatdomain.Participant, logger *zap.Logger) {
	if conn == nil {
		return
	}
	target := findBattleCharacterParticipant(characterID, participants)
	if target == nil || target.MaxSP <= 0 {
		return
	}
	if err := conn.SendCallback("onUPP", map[string]interface{}{"currentSp": target.CurrentSP}); err != nil && logger != nil {
		logger.Warn("Failed to send battle-start character SP callback", zap.Error(err))
	}
}

func SendBattleEndCharacterSP(conn BattleSPCallbackSender, characterID string, participants []*combatdomain.Participant, logger *zap.Logger) {
	if conn == nil {
		return
	}
	target := findBattleCharacterParticipant(characterID, participants)
	if target == nil || target.MaxSP <= 0 {
		return
	}
	if err := conn.SendCallback("onUPP", map[string]interface{}{"currentSp": combatdomain.ClampSP(target.CurrentSP, target.MaxSP)}); err != nil && logger != nil {
		logger.Warn("Failed to send battle-end character SP callback", zap.Error(err))
	}
}
