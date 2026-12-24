// Runtime of the levelling books: timed activation and the battle experience multiplier.
// Reading a second book of the same kind adds its time to what is left, so no book is wasted. Every rate of the X3
// group (x1.5, x3, x4...) shares one slot, so rates never multiply or add up.
package buff

import (
	"context"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
)

func (s *Service) ExtendTimed(ctx context.Context, characterID int64, buffID int, duration time.Duration, source string) (*domainbuff.Buff, error) {
	if s == nil || s.repo == nil {
		return nil, ErrBuffNotFound
	}
	defer s.lockCharacter(characterID)()
	active, err := s.listActive(ctx, characterID)
	if err != nil {
		return nil, err
	}
	for _, b := range active {
		if b != nil && b.BuffID == buffID && b.ExpiresAt != nil {
			if left := time.Until(*b.ExpiresAt).Round(time.Second); left > 0 {
				duration += left
			}
		}
	}
	return s.store(ctx, characterID, AddRequest{
		BuffID:     buffID,
		BuffType:   domainbuff.TypeTimed,
		Source:     source,
		Duration:   duration,
		StackCount: 1,
	}, false)
}

func (s *Service) isBattleExpBuff(buffID int) bool {
	return s.coverGroup(buffID) == s.coverGroup(domainbuff.TripleExpBuffID)
}

func (s *Service) BattleExpMultipliers(ctx context.Context, characterID int64) (float64, float64) {
	character, pet := 1.0, 1.0
	if s == nil || s.gameData == nil {
		return character, pet
	}
	active, err := s.ListActive(ctx, characterID)
	if err != nil {
		return character, pet
	}
	for _, b := range active {
		if !s.isBattleExpBuff(b.BuffID) {
			continue
		}
		tpl := s.gameData.GetBuff(b.BuffID)
		if tpl == nil {
			continue
		}
		for _, prop := range [][2]float64{{tpl.Prop1, tpl.PropNum1}, {tpl.Prop2, tpl.PropNum2}} {
			if prop[1] <= 100 {
				continue
			}
			if domainbuff.IsCharacterExpProp(int(prop[0])) {
				character = prop[1] / 100
			}
			if domainbuff.IsPetExpProp(int(prop[0])) {
				pet = prop[1] / 100
			}
		}
	}
	return character, pet
}
