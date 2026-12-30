// What Trận Chiến Achilles takes and gives: the fee of every entry, one Gai Achilles for each attack, points and medals after a fight, and the
// wins on the hero board. Wins and attacks are stored for each Saturday, so a restart in the middle of a contest keeps them.
package achilles

import (
	"context"
	"errors"
	"time"

	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/achilles"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."

type Fighter struct {
	CharacterID int64
	Name        string
	Level       int
	SpikeWins   int
	Total       int
}

type Store interface {
	Win(ctx context.Context, contest string, charID int64, bySpike bool) (Fighter, error)
	Board(ctx context.Context, contest string) ([]Fighter, error)
	Attack(ctx context.Context, contest string, attackerID, targetID int64, limit int) (bool, error)
	TakeBack(ctx context.Context, contest string, attackerID, targetID int64) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Achievements interface {
	AdvanceOne(ctx context.Context, charID, achievementID int64, by int) error
}

type Deps struct {
	Store        Store
	Chars        Characters
	Items        *appitem.Service
	Achievements Achievements
	Now          func() time.Time
	Logger       *zap.Logger
}

type Service struct {
	Deps
}

func New(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = gametime.Now
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Service{Deps: deps}
}

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("achilles: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return appitem.Refusal(noteFailed)
}

func (s *Service) Contest() domain.Contest { return domain.Latest(s.Now()) }

func (s *Service) Board(ctx context.Context) ([]Fighter, error) {
	return s.Store.Board(ctx, s.Contest().Key())
}

func (s *Service) edit(ctx context.Context, charID int64, change func(*domainchar.Character) error) (*domainchar.Character, error) {
	defer s.Items.LockCharacter(charID)()
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.fail("character not loaded", charID, errors.Join(errors.New("character not loaded"), err))
	}
	char = char.Clone()
	if err := change(char); err != nil {
		return nil, err
	}
	if err := s.Chars.Update(ctx, char); err != nil {
		return nil, s.fail("character not saved", charID, err)
	}
	return char, nil
}

func (s *Service) Charge(ctx context.Context, charID int64) (*domainchar.Character, error) {
	return s.edit(ctx, charID, func(char *domainchar.Character) error {
		if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyMoney, domain.Fee); err != nil {
			return appitem.Refusal("Bạn không đủ 10.000 Bạc để vào Chiến Trường Achilles.")
		}
		return nil
	})
}

func (s *Service) Refund(ctx context.Context, charID int64) (*domainchar.Character, error) {
	return s.edit(context.WithoutCancel(ctx), charID, func(char *domainchar.Character) error {
		char.Money += domain.Fee
		return nil
	})
}

func (s *Service) spike(ctx context.Context, charID int64) (*domainitem.Item, error) {
	bag, err := s.Items.GetInventory(ctx, charID)
	if err != nil {
		return nil, s.fail("bag not read", charID, err)
	}
	var found *domainitem.Item
	for _, it := range bag {
		if it.TemplateID == domain.SpikeItem && it.ItemType != domainitem.ItemTypeEquipment && (found == nil || it.IsBound && !found.IsBound) {
			found = it
		}
	}
	if found == nil {
		return nil, appitem.Refusal("Cần có Gai Achilles mới có thể truy sát người khác.")
	}
	return found, nil
}

type Attack struct {
	Ledger   *appitem.Ledger
	contest  string
	attacker int64
	target   int64
}

func (s *Service) Prepare(ctx context.Context, attackerID, targetID int64) (*Attack, error) {
	defer s.Items.LockCharacter(attackerID)()
	it, err := s.spike(ctx, attackerID)
	if err != nil {
		return nil, err
	}
	a := &Attack{Ledger: s.Items.OpenLedger(attackerID), contest: s.Contest().Key(), attacker: attackerID, target: targetID}
	ok, err := s.Store.Attack(ctx, a.contest, attackerID, targetID, domain.SpikesEach)
	if err != nil {
		return nil, s.fail("attack not claimed", attackerID, err)
	}
	if !ok {
		return nil, appitem.Refusal("Mỗi trận chiến chỉ được truy sát cùng một người tối đa 5 lần.")
	}
	if err := a.Ledger.Take(ctx, it.ID, 1); err != nil {
		s.takeBack(ctx, a)
		return nil, s.fail("spike not taken", attackerID, err)
	}
	return a, nil
}

func (s *Service) takeBack(ctx context.Context, a *Attack) {
	if err := s.Store.TakeBack(context.WithoutCancel(ctx), a.contest, a.attacker, a.target); err != nil {
		s.Logger.Error("achilles: attack not taken back", zap.Int64("char_id", a.attacker), zap.Error(err))
	}
}

func (s *Service) Cancel(ctx context.Context, a *Attack) {
	defer s.Items.LockCharacter(a.attacker)()
	s.takeBack(ctx, a)
	if err := a.Ledger.Undo(context.WithoutCancel(ctx)); err != nil {
		s.Logger.Error("achilles: spike not given back", zap.Int64("char_id", a.attacker), zap.Error(err))
	}
}

func (s *Service) Launched(ctx context.Context, a *Attack) {
	s.achieve(ctx, a.attacker, domain.SpikeAchievement)
}

func (s *Service) achieve(ctx context.Context, charID int64, ids ...int64) {
	for _, id := range ids {
		if err := s.Achievements.AdvanceOne(ctx, charID, id, 1); err != nil {
			s.Logger.Error("achilles: achievement not advanced", zap.Int64("char_id", charID), zap.Int64("achievement_id", id), zap.Error(err))
		}
	}
}
