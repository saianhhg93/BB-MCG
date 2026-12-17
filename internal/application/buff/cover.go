// Long buff replacement helper for coverLongBuff RPC (removes overlapping CodeName/Kind buffs before upserting).
package buff

import (
	"context"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
)

func (s *Service) CoverLongBuff(ctx context.Context, characterID int64, bid int, req AddRequest) ([]int64, *domainbuff.Buff, error) {
	if s == nil || s.repo == nil {
		return nil, nil, ErrBuffNotFound
	}
	if bid <= 0 {
		return nil, nil, ErrUnknownBuffID
	}
	req.BuffID = bid
	var targetCode string
	var targetKind float64
	if s.gameData != nil {
		tpl := s.gameData.GetBuff(bid)
		if tpl == nil {
			return nil, nil, ErrUnknownBuffID
		}
		targetCode = tpl.CodeName
		targetKind = tpl.Kind
		if req.Duration <= 0 && tpl.EffectTime > 0 {
			req.Duration = time.Duration(tpl.EffectTime) * time.Second
		}
	}

	active, err := s.ListActive(ctx, characterID)
	if err != nil {
		return nil, nil, err
	}
	var removedIDs []int64
	for _, b := range active {
		if b == nil {
			continue
		}
		sameGroup := b.BuffID == bid
		if !sameGroup && s.gameData != nil {
			if existingTpl := s.gameData.GetBuff(b.BuffID); existingTpl != nil {
				if targetCode != "" && existingTpl.CodeName == targetCode {
					sameGroup = true
				} else if targetKind > 0 && existingTpl.Kind == targetKind {
					sameGroup = true
				}
			}
		}
		if sameGroup {
			if delErr := s.repo.Delete(ctx, b.ID); delErr == nil {
				removedIDs = append(removedIDs, b.ID)
			}
		}
	}

	stored, err := s.AddOrRefresh(ctx, characterID, req)
	if err != nil {
		return removedIDs, nil, err
	}
	return removedIDs, stored, nil
}
