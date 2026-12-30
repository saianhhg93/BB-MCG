// Prizes of the war. Winners still on the field open two chests each; everyone else who did not walk out claims a consolation for three
// days; the guild with most wins of a month gets titles. A prize is claimed first and the claim goes back when it could not be paid.
package guildwar

import (
	"context"
	"errors"
	"time"

	appitem "mcgame-server/internal/application/item"
	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/guildwar"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/predef"

	"go.uber.org/zap"
)

const chestIDBase = 920000000

type Spawn struct {
	ID, X, Y int
}

type Prize struct {
	ItemID int
	Count  int
	Rare   bool
}

type Payout struct {
	Char      *domainchar.Character
	OldLevel  int
	LeveledUp bool
	Exp       int64
	Silver    int64
	Contrib   int64
	Prizes    []Prize
	Ledger    *appitem.Ledger
}

func Chests() []Spawn {
	out := make([]Spawn, 0, len(chestSpots))
	for i, spot := range chestSpots {
		out = append(out, Spawn{ID: chestIDBase + i, X: spot[0], Y: spot[1]})
	}
	return out
}

func IsChest(id int) bool { return id >= chestIDBase && id < chestIDBase+len(chestSpots) }

func share(table [161]int64, level int, pct int64) int64 {
	return table[max(0, min(level, len(table)-1))] * pct / 100
}

func (s *Service) draw() loot {
	total := 0
	for _, l := range chestLoot {
		total += l.weight
	}
	at := s.Roll(total)
	for _, l := range chestLoot {
		if at < l.weight {
			return l
		}
		at -= l.weight
	}
	return chestLoot[0]
}

func (s *Service) credit(ctx context.Context, charID, expPct, silverPct, contrib int64) (*Payout, error) {
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, errors.Join(errors.New("character not loaded"), err)
	}
	char = char.Clone()
	out := &Payout{Char: char, OldLevel: char.Level, Exp: share(predef.BasicGetExp, char.Level, expPct), Silver: share(predef.BasicGetMoney, char.Level, silverPct)}
	char.AddBasicCurrency(domainchar.BasicCurrencyMoneyBind, out.Silver)
	out.LeveledUp = char.GainExperience(out.Exp)
	if err := s.Chars.Update(ctx, char); err != nil {
		return nil, err
	}
	if _, after, err := s.Guilds.AdjustMemberContribution(ctx, charID, contrib, 0, true); err != nil {
		s.Logger.Error("guild war contribution not granted", zap.Int64("char_id", charID), zap.Error(err))
	} else {
		out.Contrib = contrib
		if after != nil {
			out.Char = after
		}
	}
	return out, nil
}

func (s *Service) OpenChest(ctx context.Context, charID int64) (*Payout, error) {
	defer s.Items.LockCharacter(charID)()
	war := s.War()
	if !war.FieldOpen(s.Now()) {
		return nil, appitem.Refusal("Bảo rương này không còn nữa.")
	}
	ok, err := s.Store.TakeChest(ctx, war.Key(), charID, domain.ChestsEach)
	if err != nil {
		return nil, s.fail("chest not claimed", charID, err)
	}
	if !ok {
		return nil, appitem.Refusal("Chỉ người còn ở lại của bang thắng trận mới được mở bảo rương, mỗi người 2 lần.")
	}
	out, err := s.payChest(ctx, charID)
	if err != nil {
		if undoErr := s.Store.ReturnChest(context.WithoutCancel(ctx), war.Key(), charID); undoErr != nil {
			s.Logger.Error("guild war chest not given back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return nil, err
	}
	return out, nil
}

func (s *Service) payChest(ctx context.Context, charID int64) (*Payout, error) {
	won, ledger := s.draw(), s.Items.OpenLedger(charID)
	prizes := []Prize{{ItemID: stoneID, Count: stoneCount}, {ItemID: won.itemID, Count: won.count, Rare: won.rare}}
	grants := make([]appitem.BagGrant, 0, len(prizes))
	for _, p := range prizes {
		grants = append(grants, appitem.BagGrant{TemplateID: p.ItemID, ItemType: domainitem.ItemTypeConsumable, Count: p.Count, IsBound: true})
	}
	if err := ledger.Room(ctx, grants...); err != nil {
		return nil, appitem.Refusal("Túi đồ đã đầy, hãy dọn chỗ trống rồi mở bảo rương.")
	}
	undo := func(what string, err error) error {
		if undoErr := ledger.Undo(context.WithoutCancel(ctx)); undoErr != nil {
			s.Logger.Error("guild war items not taken back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return s.fail(what, charID, err)
	}
	for _, grant := range grants {
		if _, err := ledger.Give(ctx, grant); err != nil {
			return nil, undo("chest item not given", err)
		}
	}
	out, err := s.credit(ctx, charID, int64(chestExpMin+s.Roll(chestExpMax-chestExpMin+1)), chestSilver, chestContrib)
	if err != nil {
		return nil, undo("chest not paid", err)
	}
	out.Prizes, out.Ledger = prizes, ledger
	return out, nil
}

func (s *Service) ClaimConsolation(ctx context.Context, charID int64) (*Payout, error) {
	defer s.Items.LockCharacter(charID)()
	now := s.Now()
	war := domain.Latest(now)
	if !war.Claiming(now) {
		return nil, appitem.Refusal("Đã hết hạn nhận thưởng Bang Hội Chiến, phần thưởng chỉ giữ trong 3 ngày.")
	}
	ok, err := s.Store.Claim(ctx, war.Key(), charID)
	if err != nil {
		return nil, s.fail("consolation not claimed", charID, err)
	}
	if !ok {
		return nil, appitem.Refusal("Bạn không có phần thưởng Bang Hội Chiến nào để nhận.")
	}
	out, err := s.credit(ctx, charID, loserExp, loserSilver, loserContrib)
	if err != nil {
		if undoErr := s.Store.Unclaim(context.WithoutCancel(ctx), war.Key(), charID); undoErr != nil {
			s.Logger.Error("guild war consolation claim not given back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return nil, s.fail("consolation not paid", charID, err)
	}
	return out, nil
}

func (s *Service) ClaimTitle(ctx context.Context, charID int64) (*apptitle.GrantResult, error) {
	now := s.Now()
	war := domain.Latest(now)
	if !war.ClaimingTitle(now) {
		return nil, appitem.Refusal("Danh hiệu chỉ nhận được trong 3 ngày sau trận Bang Hội Chiến cuối cùng của tháng.")
	}
	month := war.Month()
	guildID, _, err := s.Store.Champion(ctx, month)
	if err != nil {
		return nil, s.fail("champion not read", charID, err)
	}
	rank := "stranger"
	if guildID > 0 {
		if rank, err = s.Store.ClaimTitle(ctx, month, charID, guildID, war.FightStart()); err != nil {
			return nil, s.fail("title not claimed", charID, err)
		}
	}
	titleID := domain.MemberTitle
	switch rank {
	case "leader":
		titleID = domain.LeaderTitle
	case "member":
	case "claimed":
		return nil, appitem.Refusal("Bạn đã nhận danh hiệu của tháng này rồi.")
	default:
		return nil, appitem.Refusal("Chỉ thành viên của bang thắng nhiều nhất tháng mới nhận được danh hiệu.")
	}
	res, err := s.grantTitle(ctx, charID, titleID, now.Add(titleSpan))
	if err != nil {
		if undoErr := s.Store.UnclaimTitle(context.WithoutCancel(ctx), month, charID); undoErr != nil {
			s.Logger.Error("guild war title claim not given back", zap.Int64("char_id", charID), zap.Error(undoErr))
		}
		return nil, s.fail("title not granted", charID, err)
	}
	return res, nil
}

func (s *Service) grantTitle(ctx context.Context, charID int64, titleID int, until time.Time) (*apptitle.GrantResult, error) {
	if err := s.Store.GrantTimedTitle(ctx, charID, titleID, until); err != nil {
		return nil, err
	}
	res, err := s.Titles.GrantTitle(ctx, charID, titleID)
	return &res, err
}
