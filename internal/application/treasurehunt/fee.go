// Paying to get in, and getting it back. An entry is stored before the fee is taken and dropped again when it could not be; coming back
// before 19:15 is free. When a bracket is cancelled every fee goes back by mail, once.
package treasurehunt

import (
	"context"
	"errors"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/treasurehunt"

	"go.uber.org/zap"
)

type Entrance struct {
	Place
	Fee  int64
	Char *domainchar.Character
}

func (s *Service) Enter(ctx context.Context, charID int64, bracket int) (*Entrance, error) {
	defer s.Items.LockCharacter(charID)()
	hunt := s.Hunt()
	if !hunt.Entering(s.Now()) {
		return nil, appitem.Refusal(activitytime.Text(activitytime.TreasureHunt, "Chỉ có thể vào Đấu Trường Đoạt Bảo từ 19:00 đến 19:15 thứ bảy."))
	}
	fee := domain.Brackets[bracket].Fee
	place, err := s.Store.Enter(ctx, hunt.Key(), charID, bracket, fee, s.Roll(2))
	if err != nil {
		return nil, s.fail("entry not saved", charID, err)
	}
	if !place.Created {
		return &Entrance{Place: place}, nil
	}
	char, err := s.charge(ctx, charID, fee)
	if err != nil {
		if dropErr := s.Store.Drop(context.WithoutCancel(ctx), hunt.Key(), charID); dropErr != nil {
			s.Logger.Error("treasure hunt: unpaid entry not dropped", zap.Int64("char_id", charID), zap.Error(dropErr))
		}
		return nil, err
	}
	return &Entrance{Place: place, Fee: fee, Char: char}, nil
}

func (s *Service) charge(ctx context.Context, charID, fee int64) (*domainchar.Character, error) {
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.fail("entrant not loaded", charID, errors.Join(errors.New("character not loaded"), err))
	}
	char = char.Clone()
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoney, fee); err != nil {
		return nil, appitem.Refusal("Bạn không đủ Bạc để trả phí vào Đấu Trường Đoạt Bảo.")
	}
	if err := s.Chars.Update(ctx, char); err != nil {
		return nil, s.fail("fee not taken", charID, err)
	}
	return char, nil
}

func (s *Service) Refund(ctx context.Context, hunt domain.Hunt, e Entry) error {
	ctx = context.WithoutCancel(ctx)
	ok, err := s.Store.TakeRefund(ctx, hunt.Key(), e.CharacterID, true)
	if err != nil || !ok {
		return err
	}
	if _, err = s.Mail.SendSystemMail(ctx, e.CharacterID, "Đoạt Bảo Kỳ Binh", "Trận đấu ở nhóm cấp của bạn không diễn ra, phí tham gia được hoàn lại.", e.Fee, 0, nil); err != nil {
		_, undoErr := s.Store.TakeRefund(ctx, hunt.Key(), e.CharacterID, false)
		return errors.Join(err, undoErr)
	}
	return nil
}
