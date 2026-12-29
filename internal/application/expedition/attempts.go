// Twenty fights a day and ten minutes of rest after each, both extendable with gold. The state keys are the ones the client reads back.
package expedition

import (
	"context"
	"fmt"
	"time"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/expedition"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

const (
	BuyFight    = -1
	BuyCooldown = -2
)

type Attempts struct {
	Day     string
	Limit   int
	Used    int
	Rested  bool
	LastAt  int64
	resting time.Duration
}

func (a Attempts) Left() int { return max(0, a.Limit-a.Used) }

func readAttempts(st map[string]interface{}, now time.Time) Attempts {
	a := Attempts{Day: gametime.DayKey(now), Limit: DailyFights, Rested: true}
	if day, _ := st["pve_day"].(string); day != a.Day {
		return a
	}
	a.Limit, a.Used = stagerun.ReadInt(st, "pve_valid", DailyFights), stagerun.ReadInt(st, "pve_fight", 0)
	a.Rested, a.LastAt = stagerun.ReadInt(st, "pve_cdnum", 1) != 0, stagerun.ReadInt64(st, "pve_ftime", 0)
	if !a.Rested {
		a.resting = max(0, time.UnixMilli(a.LastAt).Add(Cooldown).Sub(now))
	}
	return a
}

func (a Attempts) write(st map[string]interface{}) {
	rested := 0
	if a.Rested {
		rested = 1
	}
	st["pve_day"], st["pve_valid"], st["pve_fight"], st["pve_cdnum"], st["pve_ftime"] = a.Day, a.Limit, a.Used, rested, a.LastAt
}

func (s *Service) change(ctx context.Context, charID int64, edit func(a *Attempts) error) error {
	_, err := s.Attempts.Update(ctx, charID, domainfeature.FeatureCrossContention, func(st map[string]interface{}) (bool, error) {
		a := readAttempts(st, s.Now())
		if err := edit(&a); err != nil {
			return false, err
		}
		a.write(st)
		return true, nil
	})
	return err
}

func (s *Service) AttemptsOf(ctx context.Context, charID int64) (Attempts, error) {
	st, err := s.Attempts.Load(ctx, charID, domainfeature.FeatureCrossContention)
	if err != nil {
		return Attempts{}, s.fail("attempts not read", charID, err)
	}
	return readAttempts(st, s.Now()), nil
}

func (s *Service) spend(ctx context.Context, team []*domainchar.Character) (func(), error) {
	type taken struct {
		id     int64
		before Attempts
	}
	var done []taken
	refund := func() {
		for _, t := range done {
			err := s.change(context.WithoutCancel(ctx), t.id, func(a *Attempts) error {
				if a.Day == t.before.Day {
					a.Used, a.Rested, a.LastAt = max(0, a.Used-1), t.before.Rested, t.before.LastAt
				}
				return nil
			})
			if err != nil {
				_ = s.fail("attempt not given back", t.id, err)
			}
		}
	}
	for _, c := range team {
		var before Attempts
		err := s.change(ctx, c.ID, func(a *Attempts) error {
			before = *a
			if a.Left() == 0 {
				return appitem.Refusal(c.Name + " đã hết lượt Thảo Phạt Ác Ma hôm nay.")
			}
			if a.resting > 0 {
				return appitem.Refusal(fmt.Sprintf("%s còn phải chỉnh đốn %d phút nữa.", c.Name, int((a.resting+time.Minute-1)/time.Minute)))
			}
			a.Used, a.Rested, a.LastAt = a.Used+1, false, s.Now().UnixMilli()
			return nil
		})
		if err != nil {
			refund()
			return nil, err
		}
		done = append(done, taken{c.ID, before})
	}
	return refund, nil
}

func (s *Service) Buy(ctx context.Context, charID int64, what int, pve bool) (*domainchar.Character, error) {
	now := s.Now()
	switch {
	case what != BuyFight && what != BuyCooldown:
		return nil, appitem.Refusal(noteFailed)
	case !domain.EventAt(now).Open(now):
		return nil, appitem.Refusal(NoteClosed)
	case !pve:
		return nil, appitem.Refusal("Hiện chỉ có một server tham chiến, không có thành của server khác nên không cần mua lượt Rèn Luyện Đồng Đội.")
	}
	defer s.Items.LockCharacter(charID)()
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.fail("buyer not loaded", charID, err)
	}
	char = char.Clone()
	price := int64(FightGold)
	if what == BuyCooldown {
		price = CooldownGold
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, price); err != nil {
		return nil, appitem.Refusal(fmt.Sprintf("Không đủ %d vàng.", price))
	}
	var before Attempts
	err = s.change(ctx, charID, func(a *Attempts) error {
		before = *a
		if what == BuyFight {
			a.Limit++
			return nil
		}
		if a.resting == 0 {
			return appitem.Refusal("Đã chỉnh đốn xong, không cần mua.")
		}
		a.Rested = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	if err := s.Chars.Update(ctx, char); err != nil {
		undo := s.change(context.WithoutCancel(ctx), charID, func(a *Attempts) error {
			a.Limit, a.Rested = before.Limit, before.Rested
			return nil
		})
		if undo != nil {
			_ = s.fail("purchase not taken back", charID, undo)
		}
		return nil, s.fail("purchase not paid", charID, err)
	}
	return char, nil
}
