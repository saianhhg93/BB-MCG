// The weekly war of the guilds: sign-up, draw, who is on the field with how many action points, and who won. Everything that decides a
// match is stored, so a restart in the middle of a war keeps the points and the pairs.
package guildwar

import (
	"context"
	"math/rand"
	"sync"
	"time"

	appitem "mcgame-server/internal/application/item"
	apptitle "mcgame-server/internal/application/title"
	"mcgame-server/internal/domain/activitytime"
	domainchar "mcgame-server/internal/domain/character"
	domainguild "mcgame-server/internal/domain/guild"
	domain "mcgame-server/internal/domain/guildwar"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const (
	StateIn   = "in"
	StateLeft = "left"
	StateOut  = "out"

	MatchOpen      = "open"
	MatchWon       = "won"
	MatchCancelled = "cancelled"

	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."
	drawMargin = time.Minute
)

type Registration struct {
	GuildID int64
	Name    string
	Level   int
	Status  string
}

type Match struct {
	Slot      int
	ChannelID int
	Guilds    [2]int64
	Names     [2]string
	State     string
	Winner    int64
}

func (m Match) Side(guildID int64) int {
	for i, id := range m.Guilds {
		if id == guildID {
			return i
		}
	}
	return -1
}

type Fighter struct {
	CharacterID int64
	GuildID     int64
	Slot        int
	Points      int
	State       string
	Chests      int
	Claimed     bool
}

type Store interface {
	Register(ctx context.Context, war string, charID int64, minLevel int, minFunds, fee int64) (string, error)
	Draw(ctx context.Context, war string, maxGuilds int, channels []int) (int, error)
	Registrations(ctx context.Context, war string) ([]Registration, error)
	Matches(ctx context.Context, war string) ([]Match, error)
	Fighters(ctx context.Context, war string) ([]Fighter, error)
	Enter(ctx context.Context, war string, charID int64) (bool, error)
	Spend(ctx context.Context, war string, charIDs []int64, points int) ([]Fighter, error)
	Quit(ctx context.Context, war string, charID int64, state string) (bool, error)
	Settle(ctx context.Context, war string, slot int, winner, seconds, expPerLevel int64) (bool, error)
	TakeChest(ctx context.Context, war string, charID int64, limit int) (bool, error)
	ReturnChest(ctx context.Context, war string, charID int64) error
	Claim(ctx context.Context, war string, charID int64) (bool, error)
	Unclaim(ctx context.Context, war string, charID int64) error
	Champion(ctx context.Context, month string) (int64, int, error)
	ClaimTitle(ctx context.Context, month string, charID, guildID int64, joinedBefore time.Time) (string, error)
	UnclaimTitle(ctx context.Context, month string, charID int64) error
	GrantTimedTitle(ctx context.Context, charID int64, titleID int, expiresAt time.Time) error
}

type Characters interface {
	GetByID(ctx context.Context, id int64) (*domainchar.Character, error)
	Update(ctx context.Context, char *domainchar.Character) error
}

type Contributions interface {
	AdjustMemberContribution(ctx context.Context, charID int64, normal, donate int64, countInTotal bool) (*domainguild.Guild, *domainchar.Character, error)
}

type Titles interface {
	GrantTitle(ctx context.Context, charID int64, titleID int) (apptitle.GrantResult, error)
}

type Deps struct {
	Store    Store
	Chars    Characters
	Items    *appitem.Service
	Guilds   Contributions
	Titles   Titles
	Channels func() []int
	Now      func() time.Time
	Roll     func(n int) int
	Logger   *zap.Logger
}

type Service struct {
	Deps
	mu    sync.Mutex
	drawn map[string]bool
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
	return &Service{Deps: deps, drawn: map[string]bool{}}
}

func (s *Service) fail(what string, charID int64, err error) error {
	s.Logger.Error("guild war: "+what, zap.Int64("char_id", charID), zap.Error(err))
	return appitem.Refusal(noteFailed)
}

func (s *Service) War() domain.War { return domain.WarOf(s.Now()) }

func (s *Service) Register(ctx context.Context, charID int64) error {
	war := s.War()
	if !war.Registering(s.Now()) {
		return appitem.Refusal("Chỉ có thể báo danh Bang Hội Chiến từ 0:00 thứ tư đến 23:59 thứ năm.")
	}
	res, err := s.Store.Register(ctx, war.Key(), charID, domain.MinLevel, domain.MinFunds, domain.Fee)
	if err != nil {
		return s.fail("sign-up not saved", charID, err)
	}
	switch res {
	case "ok":
		return nil
	case "not_leader":
		return appitem.Refusal("Chỉ bang chủ mới có thể báo danh Bang Hội Chiến.")
	case "already":
		return appitem.Refusal("Bang hội đã báo danh Bang Hội Chiến tuần này rồi.")
	case "level":
		return appitem.Refusal("Bang hội phải đạt cấp 2 trở lên mới có thể báo danh.")
	case "funds":
		return appitem.Refusal("Ngân sách bang hội phải nhiều hơn 20.000.000 mới có thể báo danh.")
	}
	return appitem.Refusal("Đã hết hạn báo danh Bang Hội Chiến tuần này.")
}

func (s *Service) Draw(ctx context.Context, war domain.War) (int, error) {
	now, key := s.Now(), war.Key()
	s.mu.Lock()
	done := s.drawn[key]
	s.mu.Unlock()
	if done || !war.Drawn(now) {
		return 0, nil
	}
	limit := domain.MaxGuilds
	if war.Started(now) {
		limit = 0
	}
	pairs, err := s.Store.Draw(ctx, key, limit, s.Channels())
	if err != nil {
		return 0, err
	}
	if war.Drawn(now.Add(-drawMargin)) {
		s.mu.Lock()
		s.drawn[key] = true
		s.mu.Unlock()
	}
	return pairs, nil
}

func (s *Service) Matches(ctx context.Context, war domain.War) ([]Match, error) {
	return s.Store.Matches(ctx, war.Key())
}

func (s *Service) Registrations(ctx context.Context, war domain.War) ([]Registration, error) {
	return s.Store.Registrations(ctx, war.Key())
}

func (s *Service) Fighters(ctx context.Context, war domain.War) (map[int64]Fighter, error) {
	rows, err := s.Store.Fighters(ctx, war.Key())
	if err != nil {
		return nil, err
	}
	out := make(map[int64]Fighter, len(rows))
	for _, row := range rows {
		out[row.CharacterID] = row
	}
	return out, nil
}

func (s *Service) Enter(ctx context.Context, charID int64) error {
	war := s.War()
	if !war.Gathering(s.Now()) {
		return appitem.Refusal(activitytime.Text(activitytime.GuildWar, "Chỉ có thể vào Chiến Trường Bang Hội từ 19:45 đến 20:00 thứ sáu."))
	}
	ok, err := s.Store.Enter(ctx, war.Key(), charID)
	if err != nil {
		return s.fail("fighter not entered", charID, err)
	}
	if !ok {
		return appitem.Refusal("Bạn không thể vào Chiến Trường Bang Hội tuần này.")
	}
	return nil
}

func (s *Service) Quit(ctx context.Context, charID int64, state string) {
	if _, err := s.Store.Quit(context.WithoutCancel(ctx), s.War().Key(), charID, state); err != nil {
		s.Logger.Error("guild war fighter not signed off", zap.Int64("char_id", charID), zap.String("state", state), zap.Error(err))
	}
}

func (s *Service) spend(ctx context.Context, charIDs []int64, points int) ([]Fighter, error) {
	war := s.War()
	if len(charIDs) == 0 || !war.Fighting(s.Now()) {
		return nil, nil
	}
	return s.Store.Spend(ctx, war.Key(), charIDs, points)
}

func (s *Service) PayFight(ctx context.Context, leaders ...int64) ([]Fighter, error) {
	return s.spend(ctx, leaders, domain.FightCost)
}

func (s *Service) PayDeaths(ctx context.Context, fallen []int64) ([]Fighter, error) {
	return s.spend(ctx, fallen, domain.DeathCost)
}

func (s *Service) Verdict(war domain.War, m Match, fighters map[int64]Fighter) (winner int64, decided bool) {
	now := s.Now()
	if m.State != MatchOpen || !war.Started(now) {
		return 0, false
	}
	var heads, points [2]int
	for _, f := range fighters {
		if side := m.Side(f.GuildID); f.Slot == m.Slot && f.State == StateIn && side >= 0 {
			heads[side]++
			points[side] += f.Points
		}
	}
	switch {
	case heads[0] == 0 && heads[1] == 0:
		return 0, true
	case heads[0] == 0:
		return m.Guilds[1], true
	case heads[1] == 0:
		return m.Guilds[0], true
	case !war.Deciding(now):
		return 0, false
	case heads[0] != heads[1]:
		return m.Guilds[ahead(heads)], true
	case points[0] != points[1]:
		return m.Guilds[ahead(points)], true
	}
	return m.Guilds[s.Roll(2)], true
}

func ahead(count [2]int) int {
	if count[1] > count[0] {
		return 1
	}
	return 0
}

func (s *Service) Settle(ctx context.Context, war domain.War, m Match, winner int64) (bool, error) {
	end := s.Now()
	if end.After(war.Close()) {
		end = war.Close()
	}
	return s.Store.Settle(ctx, war.Key(), m.Slot, winner, int64(end.Sub(war.FightStart()).Seconds()), guildExpPerLv)
}
