// Pet arena service: weekly seasons for the regular arena and a separate event arena, both split in level groups.
// season.go holds the calendar, entry.go registration, board.go rankings, fight.go challenges, economy.go purchases
// and season awards, rewards.go the point formulas and view.go the client rows.
// king*.go is Thú Vương Tranh Bá, the 8 against 8 tournament in the week the event arena rests.
// Mutations hold one lock: a challenge touches two players, and boards are small.
package petarena

import (
	"context"
	"errors"
	"sync"
	"time"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var (
	ErrNotRegistered  = errors.New("Hãy báo danh trước!")
	ErrActivityClosed = errors.New("Sự kiện Đại Chiến Pet đã kết thúc!")
	ErrLevelTooLow    = errors.New("Cần đạt cấp 35 để tham gia Đấu Pet!")
	ErrTeamName       = errors.New("Hãy nhập tên đội!")
	ErrNoFights       = errors.New("Đã hết số lần khiêu chiến hôm nay!")
	ErrCooldown       = errors.New("Đang trong thời gian chờ khiêu chiến!")
	ErrOpponent       = errors.New("Đối thủ không hợp lệ!")
	ErrFightCap       = errors.New("Đã đạt giới hạn số lần khiêu chiến hôm nay!")
	ErrGold           = errors.New("Không đủ vàng!")
	ErrNoAward        = errors.New("Hiện chưa có phần thưởng xếp hạng mùa trước để nhận.")
	ErrClaimed        = errors.New("Đã nhận phần thưởng xếp hạng mùa trước!")
)

var playerErrors = []error{
	ErrNotRegistered, ErrActivityClosed, ErrLevelTooLow, ErrTeamName, ErrNoFights, ErrCooldown, ErrOpponent,
	ErrFightCap, ErrGold, ErrNoAward, ErrClaimed,
	ErrKingClosed, ErrKingHours, ErrKingLevel, ErrKingTicket, ErrKingBoundGold, ErrKingTeam, ErrKingTarget, ErrKingAward, ErrKingPrice,
	apppet.ErrDuelTooMany,
	apppet.ErrDuelEmpty, apppet.ErrDuelSeat, apppet.ErrDuelPetMissing, apppet.ErrDuelPetUnbound,
	apppet.ErrDuelPetLevel, apppet.ErrDuelPetDuplicate, apppet.ErrDuelLeadPet, apppet.ErrDuelPurplePet,
}

type CharacterRepository interface {
	FindByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type TeamProvider interface {
	CheckDuelFormation(ctx context.Context, charID int64, conf map[string]interface{}, rules apppet.DuelRules) error
	DuelTeam(ctx context.Context, charID int64, conf map[string]interface{}) ([]petarena.DuelUnit, error)
	FieldTeam(ctx context.Context, charID int64, conf map[string]interface{}) ([]petarena.DuelUnit, error)
	FieldRoster(ctx context.Context, charID int64, ownerLevel int) ([]*domainpet.Pet, error)
}

type Service struct {
	mu        sync.Mutex
	arenaRepo petarena.Repository
	charRepo  CharacterRepository
	teams     TeamProvider
	duels     petarena.DuelSimulator
	kingEarly bool
	now       func() time.Time
	logger    *zap.Logger
}

func NewService(arenaRepo petarena.Repository, logger *zap.Logger) *Service {
	return &Service{arenaRepo: arenaRepo, now: gametime.Now, logger: logger}
}

func (s *Service) SetCharacterRepository(repo CharacterRepository) {
	s.charRepo = repo
}

func (s *Service) SetDuelDependencies(teams TeamProvider, duels petarena.DuelSimulator) {
	s.teams = teams
	s.duels = duels
}

func PlayerMessage(err error) (string, bool) {
	for _, known := range playerErrors {
		if errors.Is(err, known) {
			return known.Error(), true
		}
	}
	return "", false
}
