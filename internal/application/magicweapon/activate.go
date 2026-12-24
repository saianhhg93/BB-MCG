// Open-sourced by BaoLT
// "Kích hoạt": opens the next refinement line of a sub artifact for 20 gold. An open preview is dropped, as the client warns.
package magicweapon

import (
	"context"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

func (s *Service) OpenLine(ctx context.Context, charID, itemID int64, index int) (*domainmw.SuccinctSlot, *Outcome, error) {
	var line *domainmw.SuccinctSlot
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, err := s.subArtifact(ctx, bench, itemID)
		if err != nil {
			return nil, err
		}
		flag := domainmw.ParseSubFlag(domainmw.PropString(gear, domainmw.PropKeyFlag))
		if index < 0 || index >= domainmw.SuccinctSlots || flag.Get(index) != nil || index > 0 && flag.Get(index-1) == nil {
			return nil, refuseOpenLine
		}
		if err := bench.PayGold(ctx, domainmw.ActivateGoldCost); err != nil {
			return nil, err
		}
		line = s.rollLine()
		flag.Set(index, line)
		return gear, s.saveLines(ctx, bench, gear, flag)
	})
	if err == nil {
		s.mu.Lock()
		delete(s.refines, charID)
		s.mu.Unlock()
	}
	return line, out, err
}
