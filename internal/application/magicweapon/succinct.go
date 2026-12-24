// Open-sourced by BaoLT
// "Tẩy luyện" of a sub artifact. The client marks a line true when it must stay (locked or not opened yet) and false when it
// is rolled. Price per round: one Đá Tẩy Luyện per open line plus one per locked line; missing stones cost 5 gold each when
// the player ticked auto buy. The VIP button runs ten rounds at ten times the price and the player keeps one of them.
// Saving a line at its maximum gives the piece one star per such line (4/12/24% on all lines).
package magicweapon

import (
	"context"
	"math"
	"time"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
	"mcgame-server/internal/gamedata/models"
)

const (
	refuseSubPiece = appitem.Refusal("Chỉ có thần khí phụ khóa phẩm chất xanh lam mới có thể tẩy luyện")
	refuseSubLevel = appitem.Refusal("Cần người chơi cấp 50 mới có thể kích hoạt thuộc tính thần khí này")
	refuseNoLine   = appitem.Refusal("Không có thuộc tính để tẩy luyện")
	refuseNoStone  = appitem.Refusal("Không đủ Đá Tẩy Luyện")
	refuseVIP      = appitem.Refusal("Chỉ có VIP mới sử dụng được chức năng Tẩy Luyện Hàng Loạt")
	refuseOpenLine = appitem.Refusal("Cần kích hoạt 1 dòng thuộc tính")
)

var lineTierWeight = [...]float64{0.60, 0.30, 0.09, 0.01}

type refinePreview struct {
	itemID int64
	rounds []*domainmw.SubFlag
}

type RefineResult struct {
	*Outcome
	Old    *domainmw.SubFlag
	Rounds []*domainmw.SubFlag
}

func (s *Service) SubFlag(ctx context.Context, charID, itemID int64) (*domainmw.SubFlag, error) {
	gear, tpl, err := s.view(ctx, charID, itemID)
	if err != nil {
		return nil, err
	}
	if !domainmw.IsSubTemplate(tpl) {
		return &domainmw.SubFlag{}, nil
	}
	return domainmw.ParseSubFlag(domainmw.PropString(gear, domainmw.PropKeyFlag)), nil
}

func (s *Service) subArtifact(ctx context.Context, bench *appitem.Bench, itemID int64) (*domainitem.Item, error) {
	gear, tpl, err := s.artifact(ctx, bench, itemID)
	if err != nil {
		return nil, err
	}
	if !domainmw.IsSubTemplate(tpl) || !gear.IsBound || subDisplayColor(gear, tpl) != domainmw.SubMWDisplayColor {
		return nil, refuseSubPiece
	}
	if bench.Char.Level < domainmw.UnlockPlayerLevel {
		return nil, refuseSubLevel
	}
	return gear, nil
}

func subDisplayColor(gear *domainitem.Item, tpl *models.EquiptTemplateTemplate) int {
	if gear.ColorCode > 0 {
		return domainitem.EquipmentDisplayColorFromColorCode(gear.ColorCode)
	}
	return int(tpl.Color)
}

func (s *Service) Refine(ctx context.Context, charID, itemID int64, keep [3]bool, autoBuy, vip bool) (*RefineResult, error) {
	res := &RefineResult{}
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		if vip && bench.Char.CurrentPMLevel(time.Now()) <= 0 {
			return nil, refuseVIP
		}
		gear, err := s.subArtifact(ctx, bench, itemID)
		if err != nil {
			return nil, err
		}
		res.Old = domainmw.ParseSubFlag(domainmw.PropString(gear, domainmw.PropKeyFlag))
		price, rolling := 0, 0
		for i := range keep {
			if res.Old.Get(i) == nil {
				continue
			}
			price++
			if keep[i] {
				price++
			} else {
				rolling++
			}
		}
		if rolling == 0 {
			return nil, refuseNoLine
		}
		rounds := 1
		if vip {
			rounds = domainmw.SuccinctRounds
		}
		price *= rounds
		have, stacks, err := bench.Stock(ctx, domainmw.StoneSuccinct, 0)
		if err != nil {
			return nil, err
		}
		if have < price && !autoBuy {
			return nil, refuseNoStone
		}
		if err := bench.PayGold(ctx, int64(max(price-have, 0))*domainmw.StoneSuccinctGold); err != nil {
			return nil, err
		}
		if err := bench.TakeStacks(ctx, stacks, min(price, have)); err != nil {
			return nil, err
		}
		for range rounds {
			res.Rounds = append(res.Rounds, s.rollLines(res.Old, keep))
		}
		return nil, nil
	})
	res.Outcome = out
	if err != nil {
		return res, err
	}
	s.mu.Lock()
	s.refines[charID] = &refinePreview{itemID: itemID, rounds: res.Rounds}
	s.mu.Unlock()
	return res, nil
}

func (s *Service) rollLines(old *domainmw.SubFlag, keep [3]bool) *domainmw.SubFlag {
	next := &domainmw.SubFlag{}
	for i := range keep {
		line := old.Get(i)
		if line != nil && !keep[i] {
			next.Set(i, s.rollLine())
		} else if line != nil {
			copied := *line
			next.Set(i, &copied)
		}
	}
	return next
}

func (s *Service) rollLine() *domainmw.SuccinctSlot {
	types := domainmw.ActivatePropTypes()
	r, _ := domainmw.ActivatePropRange(types[s.pick(len(types))])
	step := 1.0
	if r.Decimal() {
		step = 0.1
	}
	tops := [...]float64{r.Top0, r.Top1, r.Top2, r.Top3}
	tier, chance := 0, s.roll()
	for tier < len(tops)-1 && chance >= lineTierWeight[tier] {
		chance -= lineTierWeight[tier]
		tier++
	}
	low := r.ValMin
	if tier > 0 {
		low = tops[tier-1] + step
	}
	steps := int(math.Round((tops[tier] - low) / step))
	value := low + float64(s.pick(steps+1))*step
	return &domainmw.SuccinctSlot{PropType: r.PropType, PropVal: math.Round(value*10) / 10}
}

func (s *Service) ConfirmRefine(ctx context.Context, charID int64, accept bool, round int) (*domainmw.SubFlag, *Outcome, error) {
	s.mu.Lock()
	preview := s.refines[charID]
	if preview != nil && (!accept || round >= 0 && round < len(preview.rounds)) {
		delete(s.refines, charID)
	}
	s.mu.Unlock()
	if preview == nil {
		return nil, nil, nil
	}
	if !accept {
		flag, err := s.SubFlag(ctx, charID, preview.itemID)
		return flag, nil, err
	}
	if round < 0 || round >= len(preview.rounds) {
		return nil, nil, appitem.Refusal("Chọn thuộc tính cần lưu")
	}
	flag := preview.rounds[round]
	out, err := s.work(ctx, charID, func(bench *appitem.Bench) (*domainitem.Item, error) {
		gear, err := s.subArtifact(ctx, bench, preview.itemID)
		if err != nil {
			return nil, err
		}
		return gear, s.saveLines(ctx, bench, gear, flag)
	})
	return flag, out, err
}

func (s *Service) saveLines(ctx context.Context, bench *appitem.Bench, gear *domainitem.Item, flag *domainmw.SubFlag) error {
	encoded, err := flag.Encode()
	if err != nil {
		return err
	}
	domainmw.SetPropString(gear, domainmw.PropKeyFlag, encoded)
	appitem.SetGearStar(gear, flag.MaxedSlots())
	return bench.Save(ctx, gear)
}
