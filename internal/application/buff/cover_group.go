// Cover groups of long buffs. Both clients treat TBL_BUFF rows that share codeName as one effect at different tiers
// (LongBuffCanvas.upLongBuff), so a character holds at most one buff of a group: the highest level, then the one that
// lasts longest, then the newest. Kind must not be used here: thousands of unrelated rows share kind 3.
package buff

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"

	"go.uber.org/zap"
)

type WeakerBuffError struct {
	Current *domainbuff.Buff
	Request AddRequest
}

func (e *WeakerBuffError) Error() string {
	return fmt.Sprintf("buff: %d is weaker than active buff %d of the same group", e.Request.BuffID, e.Current.BuffID)
}

func (s *Service) lockCharacter(characterID int64) func() {
	value, _ := s.locks.LoadOrStore(characterID, &sync.Mutex{})
	mu := value.(*sync.Mutex)
	mu.Lock()
	return mu.Unlock
}

func (s *Service) coverGroup(buffID int) string {
	if s.gameData != nil {
		if tpl := s.gameData.GetBuff(buffID); tpl != nil {
			if code := strings.TrimSpace(tpl.CodeName); code != "" {
				return code
			}
		}
	}
	return "#" + strconv.Itoa(buffID)
}

func (s *Service) buffLevel(buffID int) int {
	if s.gameData != nil {
		if tpl := s.gameData.GetBuff(buffID); tpl != nil {
			return int(tpl.Level)
		}
	}
	return 0
}

func outlasts(a, b *domainbuff.Buff) bool {
	switch {
	case a.ExpiresAt == nil:
		return b.ExpiresAt != nil
	case b.ExpiresAt == nil:
		return false
	default:
		return a.ExpiresAt.After(*b.ExpiresAt)
	}
}

func (s *Service) outranks(a, b *domainbuff.Buff) bool {
	if la, lb := s.buffLevel(a.BuffID), s.buffLevel(b.BuffID); la != lb {
		return la > lb
	}
	if outlasts(a, b) != outlasts(b, a) {
		return outlasts(a, b)
	}
	return a.ID > b.ID
}

func (s *Service) keepStrongest(buffs []*domainbuff.Buff) (kept, covered []*domainbuff.Buff) {
	winners := make(map[string]*domainbuff.Buff, len(buffs))
	for _, b := range buffs {
		group := s.coverGroup(b.BuffID)
		if best := winners[group]; best == nil || s.outranks(b, best) {
			winners[group] = b
		}
	}
	for _, b := range buffs {
		if winners[s.coverGroup(b.BuffID)] == b {
			kept = append(kept, b)
		} else {
			covered = append(covered, b)
		}
	}
	return kept, covered
}

func (s *Service) removeCovered(ctx context.Context, characterID int64, covered []*domainbuff.Buff) []int64 {
	removed := make([]int64, 0, len(covered))
	for _, b := range covered {
		if err := s.repo.Delete(ctx, b.ID); err != nil {
			s.logger.Warn("buff: covered buff not deleted", zap.Int64("character_id", characterID), zap.Int("buff_id", b.BuffID), zap.Error(err))
		}
		removed = append(removed, b.ID)
	}
	return removed
}

func (s *Service) activeOfGroup(ctx context.Context, characterID int64, buffID int) ([]*domainbuff.Buff, error) {
	all, err := s.repo.ListByCharacter(ctx, characterID)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	group := s.coverGroup(buffID)
	same := make([]*domainbuff.Buff, 0, 1)
	for _, b := range all {
		if b != nil && !b.IsExpired(now) && s.coverGroup(b.BuffID) == group {
			same = append(same, b)
		}
	}
	return same, nil
}

func (s *Service) store(ctx context.Context, characterID int64, req AddRequest, force bool) (*domainbuff.Buff, error) {
	incoming, err := s.newBuff(characterID, req)
	if err != nil {
		return nil, err
	}
	same, err := s.activeOfGroup(ctx, characterID, req.BuffID)
	if err != nil {
		return nil, err
	}
	covered := make([]*domainbuff.Buff, 0, len(same))
	for _, b := range same {
		if !force && s.buffLevel(b.BuffID) > s.buffLevel(req.BuffID) {
			return nil, &WeakerBuffError{Current: b, Request: req}
		}
		if b.BuffID != req.BuffID {
			covered = append(covered, b)
		} else if !force && outlasts(b, incoming) {
			incoming.BuffType, incoming.ExpiresAt, incoming.DurationTotal = b.BuffType, b.ExpiresAt, b.DurationTotal
		}
	}
	stored, err := s.repo.Upsert(ctx, incoming)
	if err != nil {
		return nil, err
	}
	stored.Replaced = s.removeCovered(ctx, characterID, covered)
	return stored, nil
}
