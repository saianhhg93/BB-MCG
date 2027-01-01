// Shared 1-minute sweep loop that hard-deletes expired equipped character/pet gear and refreshes expired mount dresses.
package item

import (
	"context"
	"fmt"
	"strconv"
	"time"

	apppet "mcgame-server/internal/application/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

type PetExpiryPurger interface {
	PurgeExpiredPetEquipment(ctx context.Context, charID int64) ([]apppet.PurgedPetEquipment, error)
}

type MountDressPurger interface {
	PurgeExpiredDresses(ctx context.Context, charID int64) (bool, error)
}

type ExpirySweeper struct {
	rtmpServer  *rtmp.Server
	itemHandler *Handler
	petPurger   PetExpiryPurger
	mountPurger MountDressPurger
	inBattle    func(int64) bool
	logger      *zap.Logger
	interval    time.Duration
}

func NewExpirySweeper(server *rtmp.Server, itemHandler *Handler, logger *zap.Logger) *ExpirySweeper {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ExpirySweeper{
		rtmpServer:  server,
		itemHandler: itemHandler,
		logger:      logger,
		interval:    time.Minute,
	}
}

func (s *ExpirySweeper) SetPetPurger(p PetExpiryPurger) {
	s.petPurger = p
}

func (s *ExpirySweeper) SetMountPurger(p MountDressPurger) {
	s.mountPurger = p
}

func (s *ExpirySweeper) SetInBattleCheck(fn func(int64) bool) {
	s.inBattle = fn
}

func (s *ExpirySweeper) Run(ctx context.Context) {
	if s == nil {
		return
	}
	interval := s.interval
	if interval <= 0 {
		interval = time.Minute
	}
	guard.Go(s.logger, "equipped expiry sweep", func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				s.SweepAllOnline(ctx)
			}
		}
	})
}

func (s *ExpirySweeper) SweepAllOnline(ctx context.Context) {
	if s == nil || s.rtmpServer == nil {
		return
	}
	for _, conn := range s.rtmpServer.SnapshotConnections() {
		if conn == nil {
			continue
		}
		charID := conn.GetCharacterID()
		if charID <= 0 {
			continue
		}
		s.SweepCharacter(ctx, conn, charID)
	}
}

func (s *ExpirySweeper) SweepCharacterByID(ctx context.Context, charID int64) {
	if s == nil || s.rtmpServer == nil || charID <= 0 {
		return
	}
	conn := s.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
	if conn == nil {
		return
	}
	s.SweepCharacter(ctx, conn, charID)
}

func (s *ExpirySweeper) SweepCharacter(ctx context.Context, conn *rtmp.Connection, charID int64) {
	if s == nil || conn == nil || charID <= 0 {
		return
	}
	if s.inBattle != nil && s.inBattle(charID) {
		return
	}
	rpcCtx := &rtmp.RPCContext{
		Context:     ctx,
		Connection:  conn,
		CharacterID: strconv.FormatInt(charID, 10),
	}

	if s.itemHandler != nil && s.itemHandler.itemService != nil {
		purged, err := s.itemHandler.itemService.PurgeExpiredEquipped(ctx, charID)
		if err != nil {
			s.logger.Warn("expiry sweep: character gear purge failed",
				zap.Int64("character_id", charID),
				zap.Error(err))
		} else {
			for _, p := range purged {
				s.itemHandler.NotifyExpiredEquippedDeleted(rpcCtx, charID, p)
			}
		}
	}

	if s.petPurger != nil {
		purgedPet, err := s.petPurger.PurgeExpiredPetEquipment(ctx, charID)
		if err != nil {
			s.logger.Warn("expiry sweep: pet gear purge failed",
				zap.Int64("character_id", charID),
				zap.Error(err))
		} else {
			for _, p := range purgedPet {
				rtmputils.SendPetEquipRemovalCallbacks(conn, p.Pet, p.Slot, p.Item.ID, func() {
					_ = conn.SendCallback("onDelCharactorSlot", float64(p.Item.ID), float64(p.SID))
				})
				_ = conn.SendCallback("onSystemMidMsg", fmt.Sprintf("%s của bạn đã hết hạn!", p.Name))
			}
		}
	}

	if s.mountPurger != nil && s.itemHandler != nil && s.itemHandler.charService != nil {
		removed, err := s.mountPurger.PurgeExpiredDresses(ctx, charID)
		if err != nil {
			s.logger.Warn("expiry sweep: mount dress purge failed",
				zap.Int64("character_id", charID),
				zap.Error(err))
		} else if removed {
			if char, cErr := s.itemHandler.charService.GetByID(ctx, charID); cErr == nil && char != nil {
				rtmputils.RefreshAndPushCharacterStats(rpcCtx, s.itemHandler.itemService, char)
			}
		}
	}
}
