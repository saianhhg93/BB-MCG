// Runtime of the levelling books: timed activation and the battle experience multiplier.
// Reading a second book of the same kind adds its time to what is left, so no book is wasted.
package buff

import (
	"context"
	"time"

	domainbuff "mcgame-server/internal/domain/buff"
)

func (s *Service) ExtendTimed(ctx context.Context, characterID int64, buffID int, duration time.Duration, source string) (*domainbuff.Buff, error) {
	active, err := s.ListActive(ctx, characterID)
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
	return s.AddOrRefresh(ctx, characterID, AddRequest{
		BuffID:     buffID,
		BuffType:   domainbuff.TypeTimed,
		Source:     source,
		Duration:   duration,
		StackCount: 1,
	})
}

func (s *Service) BattleExpMultipliers(ctx context.Context, characterID int64) (float64, float64) {
	character, pet := 1.0, 1.0
	if s == nil || s.gameData == nil || !s.HasActiveBuff(ctx, characterID, domainbuff.TripleExpBuffID) {
		return character, pet
	}
	tpl := s.gameData.GetBuff(domainbuff.TripleExpBuffID)
	if tpl == nil {
		return character, pet
	}
	props := [][2]float64{{tpl.Prop1, tpl.PropNum1}, {tpl.Prop2, tpl.PropNum2}}
	for _, prop := range props {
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
	return character, pet
}
