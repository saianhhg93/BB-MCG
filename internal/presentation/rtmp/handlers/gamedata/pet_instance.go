// Pet instances for the client data store (TBL_PET, 39). The pet tooltip of both clients, the pet cells of the bag-like
// panels and the panels that reload a pet after an upgrade all ask gdc(39, petId), and links ask getDataPackageClient.
// They read every value from the root of the answer: close, life, att*, apt*, apt*Ex, growRate, skill1..15 and so on.
// The stored row (player.get_pet_client) has no close, life or att* and keeps the skills inside property, so it cannot be
// sent as it is: the answer is the same DTO the pet panel gets.
//
// envo is the one field only the tooltip reads: the gains of an evolved pet as "aptStrengthEvolution:12,...". A pet that
// did not evolve must not carry it. A pet of another player is answered too (auction, trade, mail and chat links).
package gamedata

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	petInstanceTable = 39
	creatureTable    = 12
)

type petViewer interface {
	GetPetForDisplay(ctx context.Context, petID int64) (*domainpet.Pet, error)
}

func (h *Handler) SetPetService(pets petViewer) {
	h.pets = pets
}

func evolutionText(p *domainpet.Pet) string {
	var parts []string
	for _, name := range []string{"Strength", "Agility", "Stamina", "Intelligence", "Energy"} {
		key := "apt" + name + "Evolution"
		if gain, err := strconv.ParseFloat(fmt.Sprint(p.Property[key]), 64); err == nil && gain > 0 {
			parts = append(parts, fmt.Sprintf("%s:%d", key, int(gain)))
		}
	}
	return strings.Join(parts, ",")
}

func (h *Handler) petInstance(ctx *rtmp.RPCContext, petID int) map[string]interface{} {
	if h.pets == nil || petID <= 0 {
		return nil
	}
	pet, err := h.pets.GetPetForDisplay(ctx.Context, int64(petID))
	if err != nil || pet == nil {
		h.logger.Warn("Pet instance not found", zap.Int("pet_id", petID), zap.Error(err))
		return nil
	}
	data, ok := pet.ToDTO()["data"].(map[string]interface{})
	if !ok {
		return nil
	}
	if text := evolutionText(pet); text != "" {
		data["envo"] = text
	}
	return data
}

func (h *Handler) petConfig(ctx *rtmp.RPCContext, petID int) map[string]interface{} {
	answer := map[string]interface{}{"type": petInstanceTable, "data": nil}
	if data := h.petInstance(ctx, petID); data != nil {
		answer["data"] = data
	}
	return answer
}

func (h *Handler) petPackage(ctx *rtmp.RPCContext, petID int) map[string]interface{} {
	data := h.petInstance(ctx, petID)
	if data == nil {
		return nil
	}
	answer := map[string]interface{}{"type": petInstanceTable, "index": petID, "inst": data, "temp": data["creatureData"]}
	repo := h.gameData.GetRepository()
	if repo == nil {
		return answer
	}
	raw, err := repo.GetByTableAndID(ctx.Context, models.TableIDToName[creatureTable], safeInterfaceToInt(data["tid"]))
	if err != nil || raw == nil {
		return answer
	}
	if template, err := normalizeJSONRecord(raw); err == nil {
		answer["temp"] = template
	}
	return answer
}
