// The board of the last match and the packs: one for the result of the camp, one for the ten best scores from 30 points up. Both can be taken
// once, until the next match starts. Players with the same score share their place.
package asura

import (
	"context"
	"slices"

	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/asura"
	domainitem "mcgame-server/internal/domain/item"

	"go.uber.org/zap"
)

type Prize int

const (
	ForRank Prize = iota
	ForWin
	ForLoss
)

type Board struct {
	View
	Scores [3]int
	Ranks  map[int][]Fighter
	Mine   int
}

func (s *Service) Board(ctx context.Context, charID int64, index int) (Board, error) {
	key, now := domain.Fought(s.Now()).Key(), s.Now()
	records, err := s.Store.Matches(ctx, key)
	if err != nil {
		return Board{}, err
	}
	fighters, err := s.Store.Fighters(ctx, key)
	if err != nil {
		return Board{}, err
	}
	for _, f := range fighters {
		if f.CharacterID == charID {
			index = f.Arena
		}
	}
	b := Board{View: viewOf(domain.NewMatch(now)), Ranks: map[int][]Fighter{}}
	for _, rec := range records {
		if rec.Arena == index {
			b.View = viewOf(rebuild(rec, now))
		}
		if rec.Winner != 0 {
			b.Ranks[rec.Arena] = []Fighter{}
		}
	}
	s.mu.Lock()
	if a := s.arenas[index]; a != nil && s.key == key {
		b.View = viewOf(a.match)
	}
	s.mu.Unlock()
	b.Scores = b.Kills
	for _, f := range fighters {
		if f.Arena == index {
			b.Scores[f.Side] += f.Score
		}
		if f.CharacterID == charID {
			b.Mine = f.Score
		}
		if list, over := b.Ranks[f.Arena]; over {
			b.Ranks[f.Arena] = append(list, f)
		}
	}
	return b, nil
}

func (s *Service) prizeOf(ctx context.Context, charID int64, prize Prize) (string, int, error) {
	key := domain.Fought(s.Now()).Key()
	fighters, err := s.Store.Fighters(ctx, key)
	if err != nil {
		return "", 0, s.fail("fighters not read", charID, err)
	}
	records, err := s.Store.Matches(ctx, key)
	if err != nil {
		return "", 0, s.fail("matches not read", charID, err)
	}
	at := slices.IndexFunc(fighters, func(f Fighter) bool { return f.CharacterID == charID })
	if at < 0 {
		return "", 0, appitem.Refusal("Bạn không tham gia trận Tu La gần nhất.")
	}
	f, winner := fighters[at], 0
	for _, rec := range records {
		if rec.Arena == f.Arena {
			winner = rec.Winner
		}
	}
	taken := f.ResultTaken
	if prize == ForRank {
		taken = f.RankTaken
	}
	switch {
	case winner == 0:
		return "", 0, appitem.Refusal("Trận chiến chưa kết thúc.")
	case prize == ForWin && f.Side != winner:
		return "", 0, appitem.Refusal("Chỉ phe chiến thắng mới nhận được Túi Quà Chiến Ca Khải Hoàn.")
	case prize == ForLoss && f.Side == winner:
		return "", 0, appitem.Refusal("Túi Quà Mạt Binh Lịch Mã dành cho phe thua, bạn hãy nhận quà của phe thắng.")
	case prize == ForRank && domain.RankPack(f.Rank, f.Score) == 0:
		return "", 0, appitem.Refusal("Cần đạt ít nhất 30 điểm và nằm trong 10 hạng đầu mới nhận được quà này.")
	case taken:
		return "", 0, appitem.Refusal("Bạn đã nhận phần thưởng này rồi.")
	case prize == ForWin:
		return key, domain.WinPack, nil
	case prize == ForLoss:
		return key, domain.LossPack, nil
	}
	return key, domain.RankPack(f.Rank, f.Score), nil
}

func (s *Service) Claim(ctx context.Context, charID int64, prize Prize) (*appitem.Ledger, error) {
	defer s.Items.LockCharacter(charID)()
	ctx = context.WithoutCancel(ctx)
	key, pack, err := s.prizeOf(ctx, charID, prize)
	if err != nil {
		return nil, err
	}
	ledger := s.Items.OpenLedger(charID)
	grant := appitem.BagGrant{TemplateID: pack, ItemType: domainitem.ItemTypeConsumable, Count: 1, IsBound: true}
	if ledger.Room(ctx, grant) != nil {
		return nil, appitem.Refusal("Túi đồ đã đầy, hãy dọn chỗ trống rồi nhận thưởng.")
	}
	claimed, err := s.Store.Claim(ctx, key, charID, prize == ForRank, true)
	if err != nil {
		return nil, s.fail("pack not claimed", charID, err)
	}
	if !claimed {
		return nil, appitem.Refusal("Bạn đã nhận phần thưởng này rồi.")
	}
	if _, err := ledger.Give(ctx, grant); err != nil {
		if undoErr := ledger.Undo(ctx); undoErr != nil {
			s.Logger.Error("asura: bag not put back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		if _, backErr := s.Store.Claim(ctx, key, charID, prize == ForRank, false); backErr != nil {
			s.Logger.Error("asura: claim not taken back", zap.Int64("char_id", charID), zap.Error(backErr))
		}
		return nil, s.fail("pack not given", charID, err)
	}
	return ledger, nil
}
