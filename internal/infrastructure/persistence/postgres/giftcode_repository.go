// Postgres repository for campaign giftcodes (public.giftcode_*) and legacy giftcodes (player.gift_codes).
package postgres

import (
	"context"
	"encoding/json"

	appgiftcode "mcgame-server/internal/application/giftcode"
	pkgerrors "mcgame-server/pkg/errors"
)

type GiftCodeRepository struct {
	db *Database
}

func NewGiftCodeRepository(db *Database) *GiftCodeRepository {
	return &GiftCodeRepository{db: db}
}

func (r *GiftCodeRepository) PreviewCampaignCode(ctx context.Context, code string, charID int64) (*appgiftcode.CampaignPreview, error) {
	var (
		ok         bool
		reason     string
		campaignID int64
		codeID     int64
		rawRewards []byte
	)
	err := r.db.pool.QueryRow(
		ctx,
		"select ok, reason, campaign_id, code_id, rewards from public.preview_giftcode($1, $2)",
		code,
		charID,
	).Scan(&ok, &reason, &campaignID, &codeID, &rawRewards)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to preview giftcode")
	}
	rewards, err := decodeGiftCodeRewards(rawRewards)
	if err != nil {
		return nil, err
	}
	return &appgiftcode.CampaignPreview{
		OK:         ok,
		Reason:     reason,
		CampaignID: campaignID,
		CodeID:     codeID,
		Rewards:    rewards,
	}, nil
}

func (r *GiftCodeRepository) RedeemCampaignCode(ctx context.Context, code string, charID int64) (*appgiftcode.CampaignRedeem, error) {
	var (
		ok           bool
		reason       string
		redemptionID int64
		campaignID   int64
		codeID       int64
		rawRewards   []byte
	)
	err := r.db.pool.QueryRow(
		ctx,
		"select ok, reason, redemption_id, campaign_id, code_id, rewards from public.redeem_giftcode($1, $2)",
		code,
		charID,
	).Scan(&ok, &reason, &redemptionID, &campaignID, &codeID, &rawRewards)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to redeem giftcode")
	}
	rewards, err := decodeGiftCodeRewards(rawRewards)
	if err != nil {
		return nil, err
	}
	return &appgiftcode.CampaignRedeem{
		OK:           ok,
		Reason:       reason,
		RedemptionID: redemptionID,
		CampaignID:   campaignID,
		CodeID:       codeID,
		Rewards:      rewards,
	}, nil
}

func (r *GiftCodeRepository) RefundCampaignRedemption(ctx context.Context, redemptionID int64) (bool, error) {
	var refunded bool
	err := r.db.pool.QueryRow(
		ctx,
		"select public.refund_giftcode_redemption($1)",
		redemptionID,
	).Scan(&refunded)
	if err != nil {
		return false, pkgerrors.Wrap(err, "failed to refund giftcode redemption")
	}
	return refunded, nil
}

func (r *GiftCodeRepository) PreviewLegacyCode(ctx context.Context, code string, charID int64) (*appgiftcode.LegacyReward, error) {
	var (
		ok        bool
		reason    string
		moneyBind int64
		goldBind  int64
		itemID    int
		itemQty   int
	)
	err := r.db.pool.QueryRow(
		ctx,
		"select ok, reason, reward_money_bind, reward_gold_bind, reward_item_id, reward_item_qty from player.preview_gift_code_v2($1, $2)",
		code,
		charID,
	).Scan(&ok, &reason, &moneyBind, &goldBind, &itemID, &itemQty)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to preview legacy giftcode")
	}
	return &appgiftcode.LegacyReward{
		OK:        ok,
		Reason:    reason,
		MoneyBind: moneyBind,
		GoldBind:  goldBind,
		ItemID:    itemID,
		ItemQty:   itemQty,
	}, nil
}

func (r *GiftCodeRepository) RedeemLegacyCode(ctx context.Context, code string, charID int64) (*appgiftcode.LegacyReward, error) {
	var (
		ok        bool
		moneyBind int64
		goldBind  int64
		itemID    int
		itemQty   int
	)
	err := r.db.pool.QueryRow(
		ctx,
		"select ok, reward_money_bind, reward_gold_bind, reward_item_id, reward_item_qty from player.redeem_gift_code_v2($1, $2)",
		code,
		charID,
	).Scan(&ok, &moneyBind, &goldBind, &itemID, &itemQty)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to redeem legacy giftcode")
	}
	reason := "ok"
	if !ok {
		reason = "already_redeemed"
	}
	return &appgiftcode.LegacyReward{
		OK:        ok,
		Reason:    reason,
		MoneyBind: moneyBind,
		GoldBind:  goldBind,
		ItemID:    itemID,
		ItemQty:   itemQty,
	}, nil
}

func (r *GiftCodeRepository) RefundLegacyCode(ctx context.Context, code string, charID int64) (bool, error) {
	var refunded bool
	err := r.db.pool.QueryRow(
		ctx,
		"select player.refund_gift_code_v2($1, $2)",
		code,
		charID,
	).Scan(&refunded)
	if err != nil {
		return false, pkgerrors.Wrap(err, "failed to refund legacy giftcode")
	}
	return refunded, nil
}

func decodeGiftCodeRewards(raw []byte) ([]appgiftcode.RewardRow, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	var rows []appgiftcode.RewardRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		return nil, pkgerrors.Wrap(err, "failed to decode giftcode rewards")
	}
	return rows, nil
}

var _ appgiftcode.Repository = (*GiftCodeRepository)(nil)
