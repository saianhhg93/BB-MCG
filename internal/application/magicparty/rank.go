// The rankings of today and of this week, and the packs for the first ten of yesterday and of last week. Whoever reached the points first
// stands higher, nobody shares a place. A pack can be taken until the next day or week is over.
package magicparty

import (
	"context"
	"slices"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	domain "mcgame-server/internal/domain/magicparty"

	"go.uber.org/zap"
)

func (s *Service) Today(ctx context.Context) ([]Entry, error) {
	b := domain.Daily(s.Now())
	return s.Store.Board(ctx, b.From, b.To, domain.BoardSize)
}

func (s *Service) Week(ctx context.Context) ([]Entry, error) {
	b := domain.Weekly(s.Now())
	return s.Store.Board(ctx, b.From, b.To, domain.BoardSize)
}

func (s *Service) ClaimDay(ctx context.Context, charID int64) (*appitem.Ledger, error) {
	return s.claim(ctx, charID, domain.LastDaily(s.Now()), "Bạn cần đạt ít nhất 60 điểm và nằm trong 10 hạng đầu của hôm qua.")
}

func (s *Service) ClaimWeek(ctx context.Context, charID int64) (*appitem.Ledger, error) {
	return s.claim(ctx, charID, domain.LastWeekly(s.Now()), "Bạn cần đạt ít nhất 300 điểm và nằm trong 10 hạng đầu của tuần trước.")
}

func (s *Service) claim(ctx context.Context, charID int64, board domain.Board, unworthy string) (*appitem.Ledger, error) {
	const taken = "Bạn đã nhận phần thưởng này rồi."
	defer s.Items.LockCharacter(charID)()
	ctx = context.WithoutCancel(ctx)
	list, err := s.Store.Board(ctx, board.From, board.To, domain.BoardSize)
	if err != nil {
		return nil, s.fail("board not read", charID, err)
	}
	at, pack := slices.IndexFunc(list, func(e Entry) bool { return e.CharacterID == charID }), 0
	if at >= 0 {
		pack = board.Pack(at+1, list[at].Points)
	}
	if pack == 0 {
		return nil, appitem.Refusal(unworthy)
	}
	ledger := s.Items.OpenLedger(charID)
	grant := appitem.BagGrant{TemplateID: pack, ItemType: domainitem.ItemTypeConsumable, Count: 1, IsBound: true}
	if ledger.Room(ctx, grant) != nil {
		return nil, appitem.Refusal("Túi đồ đã đầy, hãy dọn chỗ trống rồi nhận thưởng.")
	}
	claimed, err := s.Store.Claim(ctx, board.Name, board.From, charID, true)
	if err != nil {
		return nil, s.fail("pack not claimed", charID, err)
	}
	if !claimed {
		return nil, appitem.Refusal(taken)
	}
	if _, err := ledger.Give(ctx, grant); err != nil {
		if undoErr := ledger.Undo(ctx); undoErr != nil {
			s.Logger.Error("magic party: bag not put back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		if _, back := s.Store.Claim(ctx, board.Name, board.From, charID, false); back != nil {
			s.Logger.Error("magic party: claim not taken back", zap.Int64("char_id", charID), zap.Error(back))
		}
		return nil, s.fail("pack not given", charID, err)
	}
	return ledger, nil
}
