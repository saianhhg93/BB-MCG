// Viễn Chinh Vô Ưu, played as real battles. Forts, bosses, battle points and claimed awards are rows of the week, so a restart changes
// nothing. Only the daily attempts and the cooldown live in the character's own feature state.
package expedition

import (
	"context"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/expedition"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	StageKey = "expedition"

	NoteClosed  = "Viễn Chinh Vô Ưu diễn ra từ 12:00 thứ sáu đến 23:59 thứ bảy hàng tuần."
	noteFailed  = "Không thể xử lý yêu cầu, vui lòng thử lại."
	noteOurs    = "Thành này đã do phe ta chiếm lĩnh."
	noteFar     = "Chưa thể tấn công khu vực này. Hãy chiếm 60 thành ở khu xuất phát hoặc khu kế bên trước."
	noteBossOwn = "Phải chiếm lĩnh khu vực (60 thành) mới có thể tấn công BOSS."
	noteDead    = "BOSS của khu vực này đã bị tiêu diệt trong tuần này."
)

type Hold struct {
	Area     int
	Fort     int
	CharID   int64
	Name     string
	Level    int
	IconCode int64
	Leader   bool
	First    bool
	TakenAt  time.Time
	LeftAt   *time.Time
}

type Score struct {
	Area   int
	Wins   int
	Losses int
}

type Store interface {
	Holds(ctx context.Context, event string) ([]Hold, error)
	Capture(ctx context.Context, event string, area, fort int, members []Hold, at time.Time) (bool, error)
	GiveUp(ctx context.Context, event string, area, fort int, charID int64, at time.Time) (bool, error)
	AddScore(ctx context.Context, event string, area int, charIDs []int64, won bool) error
	Scores(ctx context.Context, event string, charID int64) ([]Score, error)
	Claim(ctx context.Context, event string, charID int64, kind string) (bool, error)
	Unclaim(ctx context.Context, event string, charID int64, kind string) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Stones interface {
	GrantStone(ctx context.Context, charID int64, page, level, propType int) (string, map[string]interface{}, error)
}

type Mailer interface {
	SendSystemMail(ctx context.Context, recipientID int64, title, content string, money int64, gold int, attachments []domainmail.Attachment) (*domainmail.Mail, error)
}

type GameData interface {
	dungeonrun.CreatureSource
	PlansByType(t int) []*models.PlanTemplate
	GetPetTalent(id int) *models.PetTalentTemplate
}

type Deps struct {
	Store    Store
	Chars    Characters
	Items    *appitem.Service
	Attempts *stagerun.StateStore
	Stones   Stones
	Mail     Mailer
	Data     GameData
	Portrait func(classID, gender int) int64
	Now      func() time.Time
	Roll     func(n int) int
	Logger   *zap.Logger
}

type Service struct {
	Deps
}

func New(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = gametime.Now
	}
	if deps.Roll == nil {
		deps.Roll = defaultRoll
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	if deps.Portrait == nil {
		deps.Portrait = func(int, int) int64 { return 0 }
	}
	return &Service{Deps: deps}
}

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("expedition: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return err
}

type War struct {
	domain.Event
	Holds    []Hold
	standing map[[2]int][]Hold
	forts    map[int]int
}

func (s *Service) War(ctx context.Context) (*War, error) {
	event := domain.EventAt(s.Now())
	holds, err := s.Store.Holds(ctx, event.Key())
	if err != nil {
		return nil, s.fail("war not read", 0, err)
	}
	w := &War{Event: event, Holds: holds, standing: map[[2]int][]Hold{}, forts: map[int]int{}}
	for _, h := range holds {
		if h.LeftAt != nil {
			continue
		}
		at := [2]int{h.Area, h.Fort}
		if len(w.standing[at]) == 0 && h.Fort != domain.BossFort {
			w.forts[h.Area]++
		}
		w.standing[at] = append(w.standing[at], h)
	}
	return w, nil
}

func (w *War) Holders(area, fort int) []Hold { return w.standing[[2]int{area, fort}] }

func (w *War) Count(area int) int { return w.forts[area] }

func (w *War) Owned(area int) bool { return w.forts[area] >= domain.OwnForts }

func (w *War) refusal(now time.Time, area, fort int) error {
	switch {
	case !w.Open(now):
		return appitem.Refusal(NoteClosed)
	case !domain.ValidArea(area) || fort != domain.BossFort && !domain.ValidFort(fort):
		return appitem.Refusal(noteFailed)
	case !domain.Reachable(area, w.HomeArea(), w.Owned):
		return appitem.Refusal(noteFar)
	case fort == domain.BossFort && !w.Owned(area):
		return appitem.Refusal(noteBossOwn)
	case fort == domain.BossFort && len(w.Holders(area, fort)) > 0:
		return appitem.Refusal(noteDead)
	case len(w.Holders(area, fort)) > 0:
		return appitem.Refusal(noteOurs)
	}
	return nil
}

func (s *Service) GiveUp(ctx context.Context, charID int64, area, fort int) (bool, error) {
	now := s.Now()
	event := domain.EventAt(now)
	if !event.Open(now) || !domain.ValidArea(area) || !domain.ValidFort(fort) {
		return false, nil
	}
	left, err := s.Store.GiveUp(ctx, event.Key(), area, fort, charID, now)
	if err != nil {
		return false, s.fail("fort not given up", charID, err)
	}
	return left, nil
}
