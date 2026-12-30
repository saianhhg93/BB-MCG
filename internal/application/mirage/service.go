// Who climbs Ảo Cảnh Tầm Bảo and who reached the top first. Entries, falls, arrival times and claimed prizes are stored; monsters, chests
// and who has already won a fight on the current floor live in memory (field.go), so a restart only costs one more fight.
package mirage

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/activitytime"
	domainchar "mcgame-server/internal/domain/character"
	domainmail "mcgame-server/internal/domain/mail"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."

type Entry struct {
	CharacterID int64
	In          bool
	Fell        bool
}

type Finisher struct {
	Rank        int
	CharacterID int64
	Name        string
	At          time.Time
	Claimed     bool
}

type Store interface {
	Enter(ctx context.Context, event string, charID int64) error
	Leave(ctx context.Context, event string, charID int64) error
	Fall(ctx context.Context, event string, charIDs []int64) error
	Entries(ctx context.Context, event string) ([]Entry, error)
	Finish(ctx context.Context, event string, charIDs []int64, at time.Time) ([]int64, error)
	Ranking(ctx context.Context, event string) ([]Finisher, error)
	Claim(ctx context.Context, event string, charID int64) (bool, error)
	Unclaim(ctx context.Context, event string, charID int64) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Achievements interface {
	AdvanceOne(ctx context.Context, charID, achievementID int64, by int) error
}

type Mailer interface {
	SendSystemMail(ctx context.Context, recipientID int64, title, content string, money int64, gold int, attachments []domainmail.Attachment) (*domainmail.Mail, error)
}

type Buffs interface {
	HasActiveBuff(ctx context.Context, characterID int64, buffID int) bool
}

type GameData interface {
	dungeonrun.CreatureSource
	GetItem(id int) *models.ItemTemplateTemplate
	GetMap(id int) *models.MapTemplate
	PlansByType(t int) []*models.PlanTemplate
}

type Deps struct {
	Store        Store
	Chars        Characters
	Items        *appitem.Service
	Achievements Achievements
	Mail         Mailer
	Buffs        Buffs
	Data         GameData
	Now          func() time.Time
	Roll         func(n int) int
	Logger       *zap.Logger
}

type Service struct {
	Deps
	mu       sync.Mutex
	key      string
	monsters map[int]*monster
	taken    map[int]bool
	passes   map[int64]int
}

func New(deps Deps) *Service {
	if deps.Now == nil {
		deps.Now = gametime.Now
	}
	if deps.Roll == nil {
		deps.Roll = rand.Intn
	}
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Service{Deps: deps, monsters: map[int]*monster{}, taken: map[int]bool{}, passes: map[int64]int{}}
}

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("mirage: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return appitem.Refusal(noteFailed)
}

func (s *Service) Event() domain.Event { return domain.Latest(s.Now()) }

func (s *Service) Enter(ctx context.Context, charID int64) error {
	event := s.Event()
	if !event.Entering(s.Now()) {
		return appitem.Refusal(activitytime.Text(activitytime.Mirage, "Chỉ có thể vào phòng chờ từ 15:00 đến 15:30."))
	}
	if err := s.Store.Enter(ctx, event.Key(), charID); err != nil {
		return s.fail("entry not saved", charID, err)
	}
	return nil
}

func (s *Service) Leave(ctx context.Context, charID int64) {
	if err := s.Store.Leave(context.WithoutCancel(ctx), s.Event().Key(), charID); err != nil {
		s.Logger.Error("mirage: leaving not saved", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (s *Service) Entries(ctx context.Context) (map[int64]Entry, error) {
	rows, err := s.Store.Entries(ctx, s.Event().Key())
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Entry, len(rows))
	for _, row := range rows {
		out[row.CharacterID] = row
	}
	return out, nil
}

func (s *Service) Ranking(ctx context.Context) ([]Finisher, error) {
	return s.Store.Ranking(ctx, s.Event().Key())
}

func (s *Service) pass(charID int64, mapID int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if mapID == 0 {
		delete(s.passes, charID)
		return
	}
	s.passes[charID] = mapID
}

func (s *Service) MayClimb(charID int64, mapID int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.passes[charID] == mapID
}

func (s *Service) Climb(ctx context.Context, charIDs []int64, floor int) int {
	next := floor + 1
	if floor > 1 && s.Roll(100) < fallPct {
		next = floor - 1
		if err := s.Store.Fall(context.WithoutCancel(ctx), s.Event().Key(), charIDs); err != nil {
			s.Logger.Error("mirage: fall not saved", zap.Int64s("char_ids", charIDs), zap.Error(err))
		}
	}
	s.Moved(charIDs)
	return next
}

func (s *Service) Moved(charIDs []int64) {
	for _, id := range charIDs {
		s.pass(id, 0)
	}
}

func (s *Service) Descend(charIDs []int64, floor int) int {
	s.Moved(charIDs)
	return max(1, floor-1)
}

func (s *Service) Finish(ctx context.Context, charIDs []int64) ([]Finisher, error) {
	ctx = context.WithoutCancel(ctx)
	event := s.Event()
	fresh, err := s.Store.Finish(ctx, event.Key(), charIDs, s.Now())
	if err != nil || len(fresh) == 0 {
		return nil, err
	}
	entries, err := s.Entries(ctx)
	if err != nil {
		return nil, err
	}
	ranking, err := s.Ranking(ctx)
	if err != nil {
		return nil, err
	}
	var out []Finisher
	for _, f := range ranking {
		for _, id := range fresh {
			if id != f.CharacterID {
				continue
			}
			out = append(out, f)
			s.achieve(ctx, id, domain.TopAchievement)
			if f.Rank == 1 {
				s.achieve(ctx, id, domain.WinnerAchievement)
			}
			if !entries[id].Fell {
				s.achieve(ctx, id, domain.TrustAchievement)
			}
		}
	}
	return out, nil
}

func (s *Service) achieve(ctx context.Context, charID, achievementID int64) {
	if err := s.Achievements.AdvanceOne(ctx, charID, achievementID, 1); err != nil {
		s.Logger.Error("mirage: achievement not granted", zap.Int64("char_id", charID), zap.Int64("achievement_id", achievementID), zap.Error(err))
	}
}

func (s *Service) Jump(ctx context.Context, charIDs []int64) int {
	s.Moved(charIDs)
	floor := 1 + s.Roll(domain.JumpFloors)
	for _, id := range charIDs {
		switch floor {
		case 1:
			s.achieve(ctx, id, domain.AbyssAchievement)
		case domain.JumpFloors:
			s.achieve(ctx, id, domain.HeavenAchievement)
		}
	}
	return floor
}
