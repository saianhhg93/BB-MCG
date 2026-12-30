// The Saturday hunt: who entered on which side, the score of each level bracket and who won it. All of that is stored, so a restart in the
// middle of a hunt keeps it; guardians and treasure on the field live in memory (field.go).
package treasurehunt

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	domainmail "mcgame-server/internal/domain/mail"
	domainpet "mcgame-server/internal/domain/pet"
	domain "mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	BracketOpen      = "open"
	BracketWon       = "won"
	BracketCancelled = "cancelled"

	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
)

type Entry struct {
	CharacterID int64
	Bracket     int
	Side        int
	Fee         int64
	In          bool
	Digs        int
	Refunded    bool
}

type Standing struct {
	Bracket int
	Score   [2]int
	State   string
	Winner  int
}

type Place struct {
	Side    int
	Bracket int
	Created bool
}

type Store interface {
	Enter(ctx context.Context, hunt string, charID int64, bracket int, fee int64, tie int) (Place, error)
	Drop(ctx context.Context, hunt string, charID int64) error
	Leave(ctx context.Context, hunt string, charID int64) error
	Entries(ctx context.Context, hunt string) ([]Entry, error)
	Standings(ctx context.Context, hunt string) ([]Standing, error)
	Score(ctx context.Context, hunt string, bracket, side, points int) (Standing, bool, error)
	Settle(ctx context.Context, hunt string, bracket, winner int) (bool, error)
	Cancel(ctx context.Context, hunt string, bracket int) (bool, error)
	TakeRefund(ctx context.Context, hunt string, charID int64, taken bool) (bool, error)
	Dig(ctx context.Context, hunt string, charID int64, limit int) (bool, error)
	Undig(ctx context.Context, hunt string, charID int64) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Pets interface {
	HasPetCapacity(ctx context.Context, charID int64, incoming int) (bool, error)
	ContractPetsWithQuality(ctx context.Context, charID int64, templateIDs []int, quality int) ([]*domainpet.Pet, error)
}

type Mailer interface {
	SendSystemMail(ctx context.Context, recipientID int64, title, content string, money int64, gold int, attachments []domainmail.Attachment) (*domainmail.Mail, error)
}

type GameData interface {
	dungeonrun.CreatureSource
	GetItem(id int) *models.ItemTemplateTemplate
	GetEquipment(id int) *models.EquiptTemplateTemplate
	PlansByType(t int) []*models.PlanTemplate
}

type Deps struct {
	Store  Store
	Chars  Characters
	Items  *appitem.Service
	Pets   Pets
	Mail   Mailer
	Data   GameData
	Now    func() time.Time
	Roll   func(n int) int
	Logger *zap.Logger
}

type Service struct {
	Deps
	mu     sync.Mutex
	key    string
	beasts map[int]*beast
	taken  map[int]bool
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
	return &Service{Deps: deps, beasts: map[int]*beast{}, taken: map[int]bool{}}
}

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("treasure hunt: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return appitem.Refusal(noteFailed)
}

func (s *Service) Hunt() domain.Hunt { return domain.Latest(s.Now()) }

func (s *Service) Entries(ctx context.Context, hunt domain.Hunt) (map[int64]Entry, error) {
	rows, err := s.Store.Entries(ctx, hunt.Key())
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Entry, len(rows))
	for _, row := range rows {
		out[row.CharacterID] = row
	}
	return out, nil
}

func (s *Service) Standings(ctx context.Context, hunt domain.Hunt) (map[int]Standing, error) {
	rows, err := s.Store.Standings(ctx, hunt.Key())
	if err != nil {
		return nil, err
	}
	out := make(map[int]Standing, len(rows))
	for _, row := range rows {
		out[row.Bracket] = row
	}
	return out, nil
}

func (s *Service) Leave(ctx context.Context, charID int64) {
	if err := s.Store.Leave(context.WithoutCancel(ctx), s.Hunt().Key(), charID); err != nil {
		s.Logger.Error("treasure hunt: leaving not saved", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (s *Service) Score(ctx context.Context, hunt domain.Hunt, bracket, side, points int) (Standing, bool, error) {
	return s.Store.Score(context.WithoutCancel(ctx), hunt.Key(), bracket, side, points)
}

type Ruling int

const (
	Waiting Ruling = iota
	Cancelled
	Decided
)

type Verdict struct {
	Ruling Ruling
	Winner int
	Dice   [2]int
}

func (s *Service) Judge(hunt domain.Hunt, st Standing, entries map[int64]Entry) Verdict {
	now := s.Now()
	if st.State != BracketOpen || !hunt.Locked(now) {
		return Verdict{}
	}
	var came, stayed [2]int
	for _, e := range entries {
		if e.Bracket != st.Bracket {
			continue
		}
		came[e.Side]++
		if e.In {
			stayed[e.Side]++
		}
	}
	switch {
	case hunt.Over(now) || came[domain.Red] == 0 || came[domain.Blue] == 0:
		return Verdict{Ruling: Cancelled}
	case !hunt.Digging(now):
		return Verdict{}
	case (stayed[domain.Red] == 0) != (stayed[domain.Blue] == 0):
		return Verdict{Ruling: Decided, Winner: ahead(stayed)}
	case st.Score[domain.Red] != st.Score[domain.Blue]:
		return Verdict{Ruling: Decided, Winner: ahead(st.Score)}
	}
	dice := [2]int{1 + s.Roll(100), 1 + s.Roll(100)}
	if dice[domain.Red] == dice[domain.Blue] {
		dice[s.Roll(2)] = 1 + dice[domain.Red]%100
	}
	return Verdict{Ruling: Decided, Winner: ahead(dice), Dice: dice}
}

func ahead(count [2]int) int {
	if count[domain.Blue] > count[domain.Red] {
		return domain.Blue
	}
	return domain.Red
}

func (s *Service) Settle(ctx context.Context, hunt domain.Hunt, bracket int, v Verdict) (bool, error) {
	if v.Ruling == Cancelled {
		return s.Store.Cancel(ctx, hunt.Key(), bracket)
	}
	return s.Store.Settle(ctx, hunt.Key(), bracket, v.Winner)
}
