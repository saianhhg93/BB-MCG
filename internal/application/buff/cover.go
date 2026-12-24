// Explicit replacement of a buff group. CoverLongBuff is the server's own decision (world boss inspiration).
// OfferCover and AcceptCover serve the selectCoverLongBuff prompt: a weaker buff only replaces a stronger one after the
// player agrees, and only the buff the server offered can be accepted, never one named by the client.
package buff

import (
	"context"
	"errors"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
)

const coverOfferLifetime = 2 * time.Minute

var ErrNoCoverOffer = errors.New("buff: no pending cover offer")

type PayFunc func(ctx context.Context) (refund func(ctx context.Context), err error)

type coverOffer struct {
	request AddRequest
	pay     PayFunc
	expires time.Time
}

func (s *Service) CoverLongBuff(ctx context.Context, characterID int64, bid int, req AddRequest) ([]int64, *domainbuff.Buff, error) {
	if s == nil || s.repo == nil {
		return nil, nil, ErrBuffNotFound
	}
	defer s.lockCharacter(characterID)()
	req.BuffID = bid
	if req.Duration <= 0 && s.gameData != nil {
		if tpl := s.gameData.GetBuff(bid); tpl != nil && tpl.EffectTime > 0 {
			req.Duration = time.Duration(tpl.EffectTime) * time.Second
		}
	}
	stored, err := s.store(ctx, characterID, req, true)
	if err != nil {
		return nil, nil, err
	}
	return stored.Replaced, stored, nil
}

func (s *Service) OfferCover(characterID int64, req AddRequest, pay PayFunc) map[string]interface{} {
	s.offers.Store(characterID, &coverOffer{request: req, pay: pay, expires: time.Now().Add(coverOfferLifetime)})
	return map[string]interface{}{
		"0": map[string]interface{}{"bid": req.BuffID, "type": req.BuffType, "timeLeft": int(req.Duration / time.Second)},
	}
}

func (s *Service) AcceptCover(ctx context.Context, characterID int64, bid int) ([]int64, *domainbuff.Buff, error) {
	if s == nil || s.repo == nil {
		return nil, nil, ErrBuffNotFound
	}
	value, ok := s.offers.Load(characterID)
	if !ok || value.(*coverOffer).request.BuffID != bid || !s.offers.CompareAndDelete(characterID, value) {
		return nil, nil, ErrNoCoverOffer
	}
	offer := value.(*coverOffer)
	if time.Now().After(offer.expires) {
		return nil, nil, ErrNoCoverOffer
	}
	var refund func(ctx context.Context)
	if offer.pay != nil {
		var err error
		if refund, err = offer.pay(ctx); err != nil {
			return nil, nil, err
		}
	}
	removed, stored, err := s.CoverLongBuff(ctx, characterID, bid, offer.request)
	if err != nil && refund != nil {
		refund(ctx)
	}
	return removed, stored, err
}
