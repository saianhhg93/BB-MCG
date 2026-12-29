// The three awards of a finished week: forts taken first, time spent holding forts, and battle points. They are paid from Saturday 23:59
// until the next event starts, once each, all or nothing.
package expedition

import (
	"context"
	"time"

	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/expedition"
)

const (
	KindFirst = "first"
	KindTime  = "time"
	KindScore = "score"
)

const NoteRunning = "Phần thưởng chỉ được nhận sau khi sự kiện tuần này kết thúc (23:59 thứ bảy)."

type Tally struct {
	First  map[int]map[int]int
	Held   [domain.Colours + 1]time.Duration
	Scores []Score
}

func (t Tally) firstPve() int {
	points := 0
	for _, colours := range t.First {
		for _, n := range colours {
			points += n
		}
	}
	return points * firstAwardPve
}

func (t Tally) timePve() int {
	total := time.Duration(0)
	for colour, held := range t.Held {
		total += held * time.Duration(domain.ColourPoints(colour))
	}
	return int(total/timeAwardPer) * timeAwardPve
}

func (t Tally) Points() int {
	points := 0
	for _, s := range t.Scores {
		points += s.Wins*WinPoints + s.Losses*LossPoints
	}
	return points
}

func (s *Service) Tally(ctx context.Context, charID int64) (Tally, error) {
	out := Tally{First: map[int]map[int]int{}}
	war, err := s.War(ctx)
	if err != nil {
		return out, err
	}
	until := s.Now()
	if end := war.End(); until.After(end) {
		until = end
	}
	for _, h := range war.Holds {
		if h.CharID != charID || h.Fort == domain.BossFort {
			continue
		}
		colour := domain.Colour(h.Area, h.Fort)
		if h.First {
			if out.First[h.Area] == nil {
				out.First[h.Area] = map[int]int{}
			}
			out.First[h.Area][colour] += domain.ColourPoints(colour)
		}
		left := until
		if h.LeftAt != nil {
			left = *h.LeftAt
		}
		out.Held[colour] += max(0, left.Sub(h.TakenAt))
	}
	if out.Scores, err = s.Store.Scores(ctx, war.Key(), charID); err != nil {
		return out, s.fail("battle points not read", charID, err)
	}
	return out, nil
}

func (s *Service) prizeFor(kind string, t Tally) (int, *Good) {
	switch kind {
	case KindFirst:
		return t.firstPve(), nil
	case KindTime:
		return t.timePve(), nil
	case KindScore:
		if t.Points() >= ScoreAwardFloor {
			return scoreAwardPve, &Good{ItemID: scoreAwardItem, Count: scoreAwardCount}
		}
	}
	return 0, nil
}

func (s *Service) ClaimAward(ctx context.Context, charID int64, kind string) (*Payout, error) {
	now := s.Now()
	event := domain.EventAt(now)
	if event.Open(now) {
		return nil, appitem.Refusal(NoteRunning)
	}
	tally, err := s.Tally(ctx, charID)
	if err != nil {
		return nil, err
	}
	pve, good := s.prizeFor(kind, tally)
	if pve == 0 {
		return nil, nil
	}
	defer s.Items.LockCharacter(charID)()
	claimed, err := s.Store.Claim(ctx, event.Key(), charID, kind)
	if err != nil {
		return nil, s.fail("award not claimed", charID, err)
	}
	if !claimed {
		return nil, nil
	}
	out, err := s.payAward(ctx, charID, pve, good)
	if err != nil {
		if undo := s.Store.Unclaim(context.WithoutCancel(ctx), event.Key(), charID, kind); undo != nil {
			_ = s.fail("award claim not given back", charID, undo)
		}
		return nil, err
	}
	return out, nil
}

func (s *Service) payAward(ctx context.Context, charID int64, pve int, good *Good) (*Payout, error) {
	out, ledger := &Payout{Pve: pve}, s.Items.OpenLedger(charID)
	if good != nil {
		if err := ledger.Room(ctx, grantOf(*good)); err != nil {
			return nil, appitem.Refusal("Túi đồ đã đầy, hãy dọn chỗ trống rồi nhận thưởng.")
		}
		if _, err := ledger.Give(ctx, grantOf(*good)); err != nil {
			s.undo(ctx, charID, ledger)
			return nil, s.fail("award item not given", charID, err)
		}
		out.Goods, out.Ledgers = append(out.Goods, *good), append(out.Ledgers, ledger)
	}
	if err := s.credit(ctx, charID, 0, out); err != nil {
		s.undo(ctx, charID, ledger)
		return nil, s.fail("award not paid", charID, err)
	}
	return out, nil
}

func (s *Service) undo(ctx context.Context, charID int64, ledger *appitem.Ledger) {
	if err := ledger.Undo(context.WithoutCancel(ctx)); err != nil {
		_ = s.fail("items not taken back", charID, err)
	}
}
