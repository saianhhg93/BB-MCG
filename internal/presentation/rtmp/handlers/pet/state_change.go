// changePetState handler. The state decides who receives the Hồn Khí bonuses, so the new stats of both pets follow the
// state updates: the pet sent to rest loses them and the pet sent to battle gains them without a relog.
package pet

import (
	"time"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) ChangePetState(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := requireArgs(args, 2); err != nil {
		return nil, err
	}

	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	petID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	newState, err := parseIntArg(args[1])
	if err != nil {
		return nil, err
	}

	h.logger.Info("ChangePetState called",
		zap.Int64("character_id", characterID),
		zap.Int64("pet_id", petID),
		zap.Int("new_state", newState))

	if newState != int(domainpet.PetStateBattle) && newState != int(domainpet.PetStateFollowing) && newState != int(domainpet.PetStateRest) {
		h.logger.Warn("Unknown pet state", zap.Int("state", newState))
		return nil, pkgerrors.ErrInvalidArgs
	}

	previous, _ := h.petService.GetActivePet(ctx.Context, characterID)

	p, err := h.petService.ChangeState(ctx.Context, characterID, petID, newState)
	if err != nil {
		h.logger.Error("Failed to change pet state", zap.Error(err))
		return rtmp.ErrorToResponse(err), nil
	}

	if p != nil {
		pets, listErr := h.petService.GetPetList(ctx.Context, characterID)
		if listErr != nil {
			h.logger.Warn("Failed to refresh pet list after ChangePetState",
				zap.Int64("character_id", characterID),
				zap.Error(listErr))
			pets = []*domainpet.Pet{p}
		}

		preloadMissingPetCreatures(ctx.Connection, pets, 400*time.Millisecond)
		h.sendPetUpdates(ctx, buildPetStateUpdatesForChange(pets, p.ID))
		for _, candidate := range pets {
			if candidate == nil {
				continue
			}
			if candidate.ID == p.ID || (previous != nil && candidate.ID == previous.ID) {
				utils.SendPetStats(ctx.Connection, candidate)
			}
		}
	}

	return nil, nil
}

type petUpdate struct {
	petID int64
	key   string
	value interface{}
}

func buildPetStateUpdatesForChange(pets []*domainpet.Pet, changedPetID int64) []petUpdate {
	updates := make([]petUpdate, 0, len(pets)+1)
	for _, candidate := range pets {
		if candidate == nil {
			continue
		}
		updates = append(updates, petUpdate{
			petID: candidate.ID,
			key:   "state",
			value: float64(candidate.ClientState()),
		})
		if candidate.ID == changedPetID && candidate.BindState() > 0 {
			updates = append(updates, petUpdate{
				petID: candidate.ID,
				key:   "binded",
				value: float64(candidate.BindState()),
			})
		}
	}
	return updates
}

func (h *Handler) sendPetUpdates(ctx *rtmp.RPCContext, updates []petUpdate) {
	for _, update := range updates {
		if err := ctx.Connection.SendCallback("onUpdatePet", float64(update.petID), update.key, update.value); err != nil {
			h.logger.Warn("Failed to send onUpdatePet callback",
				zap.Int64("pet_id", update.petID),
				zap.String("key", update.key),
				zap.Error(err))
		}
	}
}
