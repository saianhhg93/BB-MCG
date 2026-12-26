// Open-sourced by BaoLT

// Battle pet state callback helpers keep the client pet manager aligned with battle pet switches.
// A switch also moves the Hồn Khí bonuses, so the stat block of both pets is pushed. HP and MP are left out: during a
// battle the client tracks them from the playback.
package combat

import (
	"context"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func sendBattlePetStateCallbacks(conn battleStartCallbackSender, ownerID string, changes []appcombat.BattlePetStateChange, logger *zap.Logger) {
	if conn == nil || ownerID == "" || len(changes) == 0 {
		return
	}

	for _, change := range changes {
		if strconv.FormatInt(change.OwnerID, 10) != ownerID {
			continue
		}
		if err := conn.SendCallback("onUpdatePet", float64(change.PetID), "state", change.State); err != nil {
			if logger != nil {
				logger.Warn("Failed to send battle pet state callback",
					zap.String("owner_id", ownerID),
					zap.Int64("pet_id", change.PetID),
					zap.Int("state", change.State),
					zap.Error(err))
			}
			return
		}
	}
}

func (h *Handler) refreshSwappedPetProps(ctx context.Context, conn *rtmp.Connection, ownerID int64, changes []appcombat.BattlePetStateChange) {
	if h.petService == nil {
		return
	}
	for _, change := range changes {
		if change.OwnerID != ownerID {
			continue
		}
		pet, err := h.petService.GetPetDetail(ctx, ownerID, change.PetID)
		if err != nil {
			h.logger.Warn("Failed to refresh swapped pet stats", zap.Int64("pet_id", change.PetID), zap.Error(err))
			continue
		}
		rtmputils.SendPetPropRefresh(conn, pet)
	}
}
