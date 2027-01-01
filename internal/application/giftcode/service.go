// Giftcode redemption service: preview, validate rewards and bag room before consuming, grant, and refund on error.
package giftcode

import (
	"context"
	"strings"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

type Service struct {
	repo        Repository
	charStore   CharacterStore
	itemService ItemService
	gameData    TemplateLookup
	contribSync GuildContribSync
	playerSaver PlayerSaver
	logger      *zap.Logger
}

func NewService(repo Repository, charStore CharacterStore, itemService ItemService, gameData TemplateLookup, logger *zap.Logger) *Service {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Service{
		repo:        repo,
		charStore:   charStore,
		itemService: itemService,
		gameData:    gameData,
		logger:      logger,
	}
}

func (s *Service) SetGuildContribSync(sync GuildContribSync) {
	s.contribSync = sync
}

func (s *Service) SetPlayerSaver(saver PlayerSaver) {
	s.playerSaver = saver
}

type resolvedItem struct {
	itemID    int
	tableType int
	itemType  domainitem.ItemType
	count     int
	isBound   bool
	name      string
	kind      int
}

type resolvedRewardPlan struct {
	currencies []RewardRow
	items      []resolvedItem
	bagSpecs   []appitem.BagRewardSpec
}

func (s *Service) Redeem(ctx context.Context, charID int64, rawCode string) (*RedeemResult, error) {
	code := strings.ToUpper(strings.TrimSpace(rawCode))
	if len(code) < 6 || len(code) > 12 {
		return nil, &RefusalError{Reason: ReasonNotFound, Message: "Mã kích hoạt không hợp lệ."}
	}
	if charID <= 0 || s == nil || s.repo == nil || s.charStore == nil {
		return nil, &RefusalError{Reason: "unavailable", Message: "Hệ thống mã quà tặng tạm bảo trì."}
	}
	if s.itemService != nil {
		defer s.itemService.LockCharacter(charID)()
	}

	preview, err := s.repo.PreviewCampaignCode(ctx, code, charID)
	if err != nil {
		s.logger.Error("giftcode: preview campaign failed", zap.String("code", code), zap.Int64("character_id", charID), zap.Error(err))
		return nil, &RefusalError{Reason: "error", Message: "Không thể kiểm tra mã quà tặng, vui lòng thử lại sau."}
	}
	if preview.Reason == ReasonNotFound {
		return s.redeemLegacy(ctx, charID, code)
	}
	if !preview.OK {
		return nil, &RefusalError{Reason: preview.Reason, Message: ReasonMessage(preview.Reason)}
	}

	plan, err := s.compileRewardPlan(code, preview.Rewards)
	if err != nil {
		return nil, err
	}
	if err := s.checkBagRoom(ctx, charID, plan.bagSpecs); err != nil {
		return nil, err
	}

	char, err := s.charStore.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, &RefusalError{Reason: "error", Message: "Không tìm thấy thông tin nhân vật."}
	}

	redeemed, err := s.repo.RedeemCampaignCode(ctx, code, charID)
	if err != nil {
		s.logger.Error("giftcode: redeem campaign failed", zap.String("code", code), zap.Int64("character_id", charID), zap.Error(err))
		return nil, &RefusalError{Reason: "error", Message: "Không thể đổi mã quà tặng, vui lòng thử lại sau."}
	}
	if !redeemed.OK {
		return nil, &RefusalError{Reason: redeemed.Reason, Message: ReasonMessage(redeemed.Reason)}
	}

	authPlan, err := s.compileRewardPlan(code, redeemed.Rewards)
	if err != nil {
		s.refundCampaign(ctx, redeemed.RedemptionID, charID, code)
		return nil, err
	}

	res, err := s.grantPlan(ctx, char, code, authPlan)
	if err != nil {
		s.refundCampaign(ctx, redeemed.RedemptionID, charID, code)
		return nil, err
	}
	s.flushPlayer(ctx, charID, code, redeemed.RedemptionID)
	s.notifyGrantedItems(ctx, charID, res.Items)
	return res, nil
}

func (s *Service) redeemLegacy(ctx context.Context, charID int64, code string) (*RedeemResult, error) {
	preview, err := s.repo.PreviewLegacyCode(ctx, code, charID)
	if err != nil {
		s.logger.Error("giftcode: preview legacy failed", zap.String("code", code), zap.Int64("character_id", charID), zap.Error(err))
		return nil, &RefusalError{Reason: "error", Message: "Không thể kiểm tra mã quà tặng, vui lòng thử lại sau."}
	}
	if !preview.OK {
		return nil, &RefusalError{Reason: preview.Reason, Message: ReasonMessage(preview.Reason)}
	}

	plan, err := s.compileRewardPlan(code, buildLegacyRewardRows(preview))
	if err != nil {
		return nil, err
	}
	if err := s.checkBagRoom(ctx, charID, plan.bagSpecs); err != nil {
		return nil, err
	}

	char, err := s.charStore.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, &RefusalError{Reason: "error", Message: "Không tìm thấy thông tin nhân vật."}
	}

	redeemed, err := s.repo.RedeemLegacyCode(ctx, code, charID)
	if err != nil {
		s.logger.Error("giftcode: redeem legacy failed", zap.String("code", code), zap.Int64("character_id", charID), zap.Error(err))
		return nil, &RefusalError{Reason: "error", Message: "Không thể đổi mã quà tặng, vui lòng thử lại sau."}
	}
	if !redeemed.OK {
		return nil, &RefusalError{Reason: redeemed.Reason, Message: ReasonMessage(redeemed.Reason)}
	}

	authPlan, err := s.compileRewardPlan(code, buildLegacyRewardRows(redeemed))
	if err != nil {
		s.refundLegacy(ctx, charID, code)
		return nil, err
	}

	res, err := s.grantPlan(ctx, char, code, authPlan)
	if err != nil {
		s.refundLegacy(ctx, charID, code)
		return nil, err
	}
	s.flushPlayer(ctx, charID, code, 0)
	s.notifyGrantedItems(ctx, charID, res.Items)
	return res, nil
}

func (s *Service) flushPlayer(ctx context.Context, charID int64, code string, redemptionID int64) {
	if s.playerSaver == nil {
		return
	}
	if err := s.playerSaver.SavePlayer(ctx, charID); err != nil {
		s.logger.Error("giftcode: SavePlayer failed after reward grant",
			zap.Int64("redemption_id", redemptionID),
			zap.Int64("character_id", charID),
			zap.String("code", code),
			zap.Error(err))
	}
}

func (s *Service) notifyGrantedItems(ctx context.Context, charID int64, items []ItemGrant) {
	if s.itemService == nil || len(items) == 0 {
		return
	}
	order := make([]int, 0, len(items))
	totals := make(map[int]int, len(items))
	for _, it := range items {
		if it.Item == nil || it.AddedQty <= 0 {
			continue
		}
		tid := it.Item.TemplateID
		if _, seen := totals[tid]; !seen {
			order = append(order, tid)
		}
		totals[tid] += it.AddedQty
	}
	for _, tid := range order {
		s.itemService.NotifyItemCollected(ctx, charID, tid, totals[tid])
	}
}

func (s *Service) refundCampaign(ctx context.Context, redemptionID, charID int64, code string) {
	refunded, err := s.repo.RefundCampaignRedemption(ctx, redemptionID)
	if err != nil || !refunded {
		s.logger.Error("giftcode: failed to refund redemption after grant failure",
			zap.Int64("redemption_id", redemptionID),
			zap.Int64("character_id", charID),
			zap.String("code", code),
			zap.Bool("refunded", refunded),
			zap.Error(err))
	}
}

func (s *Service) refundLegacy(ctx context.Context, charID int64, code string) {
	refunded, err := s.repo.RefundLegacyCode(ctx, code, charID)
	if err != nil || !refunded {
		s.logger.Error("giftcode: failed to refund legacy redemption after grant failure",
			zap.Int64("character_id", charID),
			zap.String("code", code),
			zap.Bool("refunded", refunded),
			zap.Error(err))
	}
}
