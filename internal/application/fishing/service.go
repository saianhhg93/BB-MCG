// Thi Câu Cá service: registration, catches, exchange of fish for points, standings. Every write that touches the wallet or the
// bag runs under the item lock of the character and gives everything back when a later step fails.
package fishing

import (
	"context"
	"errors"
	"math/rand"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appitem "mcgame-server/internal/application/item"
	appskill "mcgame-server/internal/application/skill"
	apptitle "mcgame-server/internal/application/title"
	"mcgame-server/internal/domain/activitytime"
	domainbuff "mcgame-server/internal/domain/buff"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/fishing"
	"mcgame-server/internal/gamedata"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	NoteClosed    = "Cuộc thi câu cá diễn ra từ 14:00 đến 15:00 Chủ nhật hàng tuần tại kênh 1."
	noteNotJoined = "Bạn chưa đăng ký tham gia cuộc thi, hãy gặp Sứ Giả Thi Câu Cá tại Đông Huyền Thành."
	noteFailed    = "Không thể xử lý yêu cầu, vui lòng thử lại."
	noteBagFull   = "Túi đồ đã đầy, hãy dọn bớt rồi thử lại."
	noteChestGone = "Bảo Rương Thần Kỳ đã được người khác mở mất rồi."

	goldenMinScore = 150
	chestPrice     = 10
)

type Rank struct {
	CharacterID int64
	Name        string
	Score       int
	Place       int
}

type Standing struct {
	Joined bool
	Score  int
	Place  int
}

type Store interface {
	Join(ctx context.Context, season string, charID int64, name string) error
	AddScore(ctx context.Context, season string, charID int64, points int) (score int, ok bool, err error)
	Board(ctx context.Context, season string, limit int) ([]Rank, error)
	Standing(ctx context.Context, season string, charID int64) (Standing, error)
	Settle(ctx context.Context, season string) ([]Rank, error)
	Claim(ctx context.Context, charID int64, since string) (season string, place int, err error)
	Unclaim(ctx context.Context, season string, charID int64) error
	GrantTimedTitle(ctx context.Context, charID int64, titleID int, expires time.Time) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Buffs interface {
	ListActive(ctx context.Context, charID int64) ([]*domainbuff.Buff, error)
	AddOrRefresh(ctx context.Context, charID int64, req appbuff.AddRequest) (*domainbuff.Buff, error)
}

type Skills interface {
	GetLifeSkillLevel(ctx context.Context, charID int64, skillType int) (int, error)
}

type Titles interface {
	GrantTitle(ctx context.Context, charID int64, titleID int) (apptitle.GrantResult, error)
}

type Achievements interface {
	AdvanceOne(ctx context.Context, charID, achievementID int64, by int) error
}

type Deps struct {
	Store        Store
	Chars        Characters
	Items        *appitem.Service
	Buffs        Buffs
	Skills       Skills
	Titles       Titles
	Achievements Achievements
	Data         *gamedata.Manager
	Present      func(charID int64) bool
	Now          func() time.Time
	Roll         func(int) int
	Logger       *zap.Logger
}

type Service struct {
	Deps
	extras extras
}

type Outcome struct {
	Char       *domainchar.Character
	Ledger     *appitem.Ledger
	TemplateID int
	Points     int
	Score      int
}

func NewService(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = gametime.Now
	}
	if deps.Roll == nil {
		deps.Roll = rand.Intn
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Service{Deps: deps}
}

func (s *Service) SetPresence(present func(charID int64) bool) { s.Present = present }

func (s *Service) Open() bool {
	now := s.Now()
	return domain.SeasonAt(now).Open(now)
}

func (s *Service) Spawns() []Spawn { return s.extras.list(s.Now(), s.Roll) }

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("fishing contest: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return errors.Join(appitem.Refusal(noteFailed), err)
}

func (s *Service) entrant(ctx context.Context, charID int64) (domain.Season, Standing, error) {
	now := s.Now()
	season := domain.SeasonAt(now)
	if !season.Open(now) || s.Present == nil || !s.Present(charID) {
		return season, Standing{}, appitem.Refusal(activitytime.Text(activitytime.Fishing, NoteClosed))
	}
	standing, err := s.Store.Standing(ctx, season.Key(), charID)
	if err != nil {
		return season, standing, s.fail("read standing", charID, err)
	}
	if !standing.Joined {
		return season, standing, appitem.Refusal(noteNotJoined)
	}
	return season, standing, nil
}

func (s *Service) Join(ctx context.Context, charID int64) (*Outcome, error) {
	now := s.Now()
	season := domain.SeasonAt(now)
	if !season.Open(now) {
		return nil, appitem.Refusal(activitytime.Text(activitytime.Fishing, NoteClosed))
	}
	defer s.Items.LockCharacter(charID)()
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.fail("read character", charID, err)
	}
	if char.Level < domain.MinLevel {
		return nil, appitem.Refusal("Cần đạt cấp 50 trở lên mới có thể tham gia cuộc thi câu cá.")
	}
	level, err := s.Skills.GetLifeSkillLevel(ctx, charID, appskill.FishSkillType)
	if err != nil {
		return nil, s.fail("read fishing skill", charID, err)
	}
	if level <= 0 {
		return nil, appitem.Refusal("Bạn chưa học kỹ năng Câu Cá nên chưa thể dự thi.")
	}
	ledger := s.Items.OpenLedger(charID)
	if err := s.dropExpired(ctx, charID, ledger); err != nil {
		return &Outcome{Ledger: s.undone(ctx, charID, ledger)}, s.fail("drop expired items", charID, err)
	}
	if err := s.Store.Join(ctx, season.Key(), charID, char.Name); err != nil {
		return &Outcome{Ledger: s.undone(ctx, charID, ledger)}, s.fail("register", charID, err)
	}
	return &Outcome{Char: char, Ledger: ledger}, nil
}

func (s *Service) dropExpired(ctx context.Context, charID int64, ledger *appitem.Ledger) error {
	items, err := s.contestItems(ctx, charID)
	if err != nil {
		return err
	}
	for _, it := range items {
		if it.expired && !it.equipped {
			if err := ledger.Take(ctx, it.ID, it.StackCount); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Service) undone(ctx context.Context, charID int64, ledger *appitem.Ledger) *appitem.Ledger {
	if err := ledger.Undo(context.WithoutCancel(ctx)); err != nil {
		s.Logger.Error("fishing contest: items not returned", zap.Int64("char_id", charID), zap.Error(err))
	}
	return ledger
}

func (s *Service) Exchange(ctx context.Context, charID int64) (*Outcome, error) {
	defer s.Items.LockCharacter(charID)()
	season, _, err := s.entrant(ctx, charID)
	if err != nil {
		return nil, err
	}
	items, err := s.contestItems(ctx, charID)
	if err != nil {
		return nil, s.fail("read bag", charID, err)
	}
	ledger, points := s.Items.OpenLedger(charID), 0
	for _, it := range items {
		worth := domain.FishPoints(it.TemplateID) * it.StackCount
		if worth == 0 || it.expired || it.equipped {
			continue
		}
		if err := ledger.Take(ctx, it.ID, it.StackCount); err != nil {
			return &Outcome{Ledger: s.undone(ctx, charID, ledger)}, s.fail("take fish", charID, err)
		}
		points += worth
	}
	if points == 0 {
		return nil, appitem.Refusal("Bạn không có cá thi đấu còn hạn để đổi điểm.")
	}
	char, err := s.pay(ctx, charID, points)
	if err != nil {
		return &Outcome{Ledger: s.undone(ctx, charID, ledger)}, err
	}
	score, ok, err := s.Store.AddScore(ctx, season.Key(), charID, points)
	if err == nil && ok {
		return &Outcome{Char: char, Ledger: ledger, Points: points, Score: score}, nil
	}
	if _, payErr := s.pay(context.WithoutCancel(ctx), charID, -points); payErr != nil {
		return nil, s.fail("take points back", charID, errors.Join(err, payErr))
	}
	out := &Outcome{Ledger: s.undone(ctx, charID, ledger)}
	if err == nil {
		return out, appitem.Refusal(activitytime.Text(activitytime.Fishing, NoteClosed))
	}
	return out, s.fail("add score", charID, err)
}

func (s *Service) pay(ctx context.Context, charID int64, points int) (*domainchar.Character, error) {
	char, err := s.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return nil, s.fail("read character", charID, err)
	}
	if char.FishingPoint+points < 0 {
		return nil, appitem.Refusal("Bạn không đủ điểm câu cá.")
	}
	char.FishingPoint += points
	if err := s.Chars.Update(ctx, char); err != nil {
		return nil, s.fail("save points", charID, err)
	}
	return char, nil
}

func (s *Service) Standing(ctx context.Context, charID int64) (Standing, error) {
	return s.Store.Standing(ctx, domain.SeasonAt(s.Now()).Key(), charID)
}

func (s *Service) Board(ctx context.Context, limit int) (string, []Rank, error) {
	season := domain.SeasonAt(s.Now()).Key()
	ranks, err := s.Store.Board(ctx, season, limit)
	return season, ranks, err
}
