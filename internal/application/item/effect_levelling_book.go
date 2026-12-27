// Levelling books (item type 500) that start a timed buff instead of teleporting.
// 1140 triple experience, 329 constant encounters, 2056 full enemy field; each lasts exactly one hour.
package item

import (
	"context"
	"fmt"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"
)

const levellingBookSource = "levelling_book"

type levellingBook struct {
	buffID   int
	duration time.Duration
}

var levellingBooks = map[int]levellingBook{
	1140: {buffID: domainbuff.TripleExpBuffID, duration: time.Hour},
	329:  {buffID: domainbuff.ConstantEncounterID, duration: time.Hour},
	2056: {buffID: domainbuff.FullEnemyFieldBuffID, duration: time.Hour},
	2951: {buffID: domainbuff.DoubleSpiritualityBuffID, duration: time.Hour},
}

type timedBuffExtender interface {
	ExtendTimed(ctx context.Context, characterID int64, buffID int, duration time.Duration, source string) (*domainbuff.Buff, error)
}

func (s *Service) readLevellingBook(ctx context.Context, charID int64, tpl *models.ItemTemplateTemplate, book levellingBook) (*ItemEffectResult, error) {
	if s == nil || s.buffService == nil {
		return nil, pkgerrors.ErrSystemError
	}
	var (
		stored *domainbuff.Buff
		err    error
	)
	if extender, ok := s.buffService.(timedBuffExtender); ok {
		stored, err = extender.ExtendTimed(ctx, charID, book.buffID, book.duration, levellingBookSource)
	} else {
		stored, err = s.buffService.AddOrRefresh(ctx, charID, appbuff.AddRequest{
			BuffID: book.buffID, BuffType: domainbuff.TypeTimed, Source: levellingBookSource, Duration: book.duration, StackCount: 1,
		})
	}
	if err != nil {
		return nil, err
	}
	result := NewEffectResult()
	result.GrantedBuffs = append(result.GrantedBuffs, stored)
	result.Message = fmt.Sprintf("Đã sử dụng %s.", tpl.Name)
	return result, nil
}
