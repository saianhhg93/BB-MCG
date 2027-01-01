// Atomic final boss reward flusher for every declared dungeon (EXP char-only, MoneyBind, and items) with full rollback.
package instance

import (
	"context"
	"errors"
	"fmt"
	"strings"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type DungeonRewardService struct {
	runs    *dungeonrun.Service
	charSvc *appchar.Service
	itemSvc *appitem.Service
	logger  *zap.Logger
}

func NewDungeonRewardService(runs *dungeonrun.Service, charSvc *appchar.Service, itemSvc *appitem.Service, logger *zap.Logger) *DungeonRewardService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &DungeonRewardService{
		runs:    runs,
		charSvc: charSvc,
		itemSvc: itemSvc,
		logger:  logger,
	}
}

func (s *DungeonRewardService) FlushPendingForChar(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character, sendCallbacks bool) (bool, string) {
	if s == nil || s.runs == nil || s.charSvc == nil || s.itemSvc == nil || char == nil || char.ID <= 0 {
		return false, ""
	}
	owedNotice := s.settleOwed(ctx, conn, char, sendCallbacks)
	bagFull, notice := s.flushRewards(ctx, conn, char, sendCallbacks)
	if owedNotice != "" {
		return true, strings.TrimSpace(owedNotice + " " + notice)
	}
	return bagFull, notice
}

func dungeonDisplayName(key string) string {
	if spec, ok := dungeonrun.SpecByKey(key); ok {
		return spec.Name
	}
	return "phó bản"
}

func (s *DungeonRewardService) flushRewards(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character, sendCallbacks bool) (bool, string) {
	records, err := s.runs.ListPendingRewards(ctx, char.ID)
	if err != nil {
		s.logger.Error("dungeon ListPendingRewards failed", zap.Int64("char_id", char.ID), zap.Error(err))
		return false, ""
	}
	if len(records) == 0 {
		return false, ""
	}

	bagFull := false
	notice := ""
	for _, rec := range records {
		unlock := s.itemSvc.LockCharacter(char.ID)
		grants := make([]appitem.BagGrant, 0, len(rec.Reward.Items))
		for _, it := range rec.Reward.Items {
			if it.TemplateID <= 0 || it.Qty <= 0 {
				continue
			}
			grants = append(grants, appitem.BagGrant{
				TemplateID: it.TemplateID,
				ItemType:   domainitem.ItemTypeConsumable,
				Count:      it.Qty,
				IsBound:    it.IsBound,
			})
		}

		ledger := s.itemSvc.OpenLedger(char.ID)
		if len(grants) > 0 {
			if roomErr := ledger.Room(ctx, grants...); roomErr != nil {
				unlock()
				if errors.Is(roomErr, pkgerrors.ErrInventoryFull) {
					bagFull = true
					notice = "Túi đồ đã đầy, phần thưởng phó bản được giữ lại cho lần sau."
					break
				}
				s.logger.Error("dungeon reward Room check failed", zap.Int64("char_id", char.ID), zap.Int64("run_id", rec.RunID), zap.Error(roomErr))
				continue
			}
			giveFailed := false
			for _, g := range grants {
				if _, gErr := ledger.Give(ctx, g); gErr != nil {
					_ = ledger.Undo(ctx)
					unlock()
					if errors.Is(gErr, pkgerrors.ErrInventoryFull) {
						bagFull = true
						notice = "Túi đồ đã đầy, phần thưởng phó bản được giữ lại cho lần sau."
					} else {
						s.logger.Error("dungeon reward Give failed", zap.Int64("char_id", char.ID), zap.Int64("run_id", rec.RunID), zap.Error(gErr))
					}
					giveFailed = true
					break
				}
			}
			if giveFailed {
				if bagFull {
					break
				}
				continue
			}
		}

		claimed, claimErr := s.runs.ClaimPendingReward(ctx, rec.RunID, char.ID)
		if claimErr != nil || !claimed {
			_ = ledger.Undo(ctx)
			unlock()
			if claimErr != nil {
				s.logger.Error("dungeon reward ClaimPendingReward failed", zap.Int64("char_id", char.ID), zap.Int64("run_id", rec.RunID), zap.Error(claimErr))
			}
			continue
		}

		fresh, fErr := s.charSvc.GetByID(ctx, char.ID)
		if fErr != nil || fresh == nil {
			_ = ledger.Undo(ctx)
			_, _ = s.runs.RevertPendingReward(ctx, rec.RunID, char.ID)
			unlock()
			s.logger.Error("dungeon reward load char failed", zap.Int64("char_id", char.ID), zap.Int64("run_id", rec.RunID), zap.Error(fErr))
			continue
		}
		fresh = fresh.Clone()
		if rec.Reward.MoneyBind > 0 {
			fresh.MoneyBind += rec.Reward.MoneyBind
		}
		leveledUp := false
		if rec.Reward.Exp > 0 {
			leveledUp = fresh.GainExperience(rec.Reward.Exp)
		}
		if uErr := s.charSvc.Update(ctx, fresh); uErr != nil {
			_ = ledger.Undo(ctx)
			_, _ = s.runs.RevertPendingReward(ctx, rec.RunID, char.ID)
			unlock()
			s.logger.Error("dungeon reward char update failed", zap.Int64("char_id", char.ID), zap.Int64("run_id", rec.RunID), zap.Error(uErr))
			continue
		}

		changes := ledger.Drain()
		unlock()

		*char = *fresh
		if sendCallbacks && conn != nil {
			rtmputils.SendLedgerBagUpdates(ctx, conn, s.itemSvc, char.ID, changes)
			if rec.Reward.MoneyBind > 0 {
				_ = conn.SendCallback("onAddMoney", float64(char.ID), "moneyBind", float64(rec.Reward.MoneyBind), fresh.MoneyBind)
			}
			if rec.Reward.Exp > 0 || leveledUp {
				rtmputils.SendExpAndLevelUpWithRefresh(ctx, conn, s.itemSvc, fresh, rec.Reward.Exp, leveledUp)
			}
			_ = conn.SendCallback("onSystemMidMsg", fmt.Sprintf("Nhận thưởng %s: %d EXP, %d bạc khoá.", dungeonDisplayName(rec.Dungeon), rec.Reward.Exp, rec.Reward.MoneyBind))
		}
	}
	return bagFull, notice
}
