// Open-sourced by BaoLT

// TurnTimeoutHandler processes battles when players fail to submit commands in time.
// Submits a timeout action and processes the round automatically.
// Commands other group members already sent keep their item and catch handlers through the
// configurator, and the after-round hook syncs pet summon or recall state like a normal round.
package battle

import (
	"context"
	"errors"

	"mcgame-server/internal/domain/combat"

	"go.uber.org/zap"
)

type ProcessorConfigurator func(ctx context.Context, battle *combat.Battle, processor *combat.TurnProcessor)

type AfterRoundHook func(ctx context.Context, battle *combat.Battle, result *combat.RoundResult)

type TimeoutHandler struct {
	skillGetter  combat.SkillGetter
	configurator ProcessorConfigurator
	afterRound   AfterRoundHook
	logger       *zap.Logger
}

func NewTimeoutHandler(logger *zap.Logger) *TimeoutHandler {
	return &TimeoutHandler{logger: logger}
}

func (h *TimeoutHandler) SetSkillGetter(sg combat.SkillGetter) {
	h.skillGetter = sg
}

func (h *TimeoutHandler) SetRoundHooks(configurator ProcessorConfigurator, afterRound AfterRoundHook) {
	h.configurator = configurator
	h.afterRound = afterRound
}

func (h *TimeoutHandler) HandleTurnTimeout(
	ctx context.Context,
	battle *combat.Battle,
	participantID string,
) (*combat.RoundResult, error) {
	if battle == nil {
		return nil, errors.New("battle is nil")
	}
	if participantID == "" {
		return nil, errors.New("participantID is empty")
	}

	processor := combat.NewTurnProcessor(battle, h.skillGetter)
	if h.configurator != nil {
		h.configurator(ctx, battle, processor)
	}
	pending := battle.GetPendingCommands()
	for _, command := range pending {
		processor.SetCommand(command)
	}
	for _, actorID := range battle.MissingPlayerCommandActors(pending) {
		processor.SetCommand(&combat.BattleCommand{
			ActorID:    actorID,
			ActionType: combat.ClientActionTimeout,
		})
	}

	battle.ClearPendingCommands()
	result := processor.ProcessRound()
	if h.afterRound != nil {
		h.afterRound(ctx, battle, result)
	}

	h.logger.Info("Turn timeout processed",
		zap.String("battle_id", battle.ID),
		zap.String("participant_id", participantID),
		zap.Int("round", result.Round),
		zap.Bool("battle_ended", result.BattleEnded))

	return result, nil
}
