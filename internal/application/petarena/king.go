// Thú Vương Tranh Bá: up to eight pets on all ten seats of a side. It runs in the fourth week of the event arena cycle, the week that arena
// rests, and its awards are claimed during the week after. Rules come from the Lezi client (PET_ARENA_KING_U); the dates are the server's
// choice. A place on the ladder is a number in the entry and a won challenge against a higher place swaps the two.
package petarena

import (
	"context"
	"errors"
	"sort"
	"time"

	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/domain/petarena"
	"mcgame-server/pkg/gametime"
)

const (
	KingIdle    = 0
	KingRunning = 1
	KingAwards  = 2

	KingMaxPets     = 8
	KingTicketPrice = 300
	kingMinLevel    = 95
	kingSeasonBase  = 2000000
	kingWeek        = 3
	kingFirstHour   = 9
	kingLastHour    = 21
	kingMaxPrice    = 100
	kingAwardRegion = arenaRegions - 1
	kingWinPoints   = 21
	kingLossPoints  = 7
	configKing      = "arena_king"
	entryPlaceKey   = "place"
)

var (
	ErrKingClosed    = errors.New("Thú Vương Tranh Bá hiện chưa mở!")
	ErrKingHours     = errors.New("Chỉ khiêu chiến được từ 9 giờ đến 21 giờ mỗi ngày!")
	ErrKingLevel     = errors.New("Cần đạt cấp 95 để tham gia Thú Vương Tranh Bá!")
	ErrKingTicket    = errors.New("Hãy mua vé vào trước!")
	ErrKingBoundGold = errors.New("Không đủ 300 kim phiếu!")
	ErrKingTeam      = errors.New("Hãy xếp đội hình trước!")
	ErrKingTarget    = errors.New("Bảng xếp hạng vừa thay đổi, hãy chọn lại đối thủ!")
	ErrKingAward     = errors.New("Bạn không có thưởng xếp hạng kỳ này!")
	ErrKingPrice     = errors.New("Giá vừa thay đổi, hãy thử lại!")
)

type KingPhase struct {
	State    int
	Season   int
	Start    time.Time
	End      time.Time
	AwardEnd time.Time
}

func (s *Service) OpenKingEarly() {
	s.kingEarly = true
}

func (s *Service) KingPhase() KingPhase {
	now := s.now()
	week, monday := weekSeason(now), gametime.StartOfWeekMonday(now)
	phase := KingPhase{Season: kingSeasonBase + week, Start: monday}
	switch {
	case s.kingEarly || activityWeek(week) == kingWeek:
		phase.State = KingRunning
	case activityWeek(week-1) == kingWeek:
		phase.State, phase.Season, phase.Start = KingAwards, phase.Season-1, monday.AddDate(0, 0, -7)
	default:
		phase.Start = monday.AddDate(0, 0, 7*(kingWeek-activityWeek(week)))
	}
	phase.End, phase.AwardEnd = phase.Start.AddDate(0, 0, 7), phase.Start.AddDate(0, 0, 14)
	return phase
}

func kingHours(now time.Time) bool {
	hour := gametime.InICT(now).Hour()
	return hour >= kingFirstHour && hour < kingLastHour
}

func kingRules(level int) apppet.DuelRules {
	return apppet.DuelRules{OwnerLevel: level, Seats: KingMaxPets, FullField: true, MinTopGrowth: baseMinPetGrowth}
}

func KingTurnPrice(maxFights int) int {
	return min((maxFights-BaseDailyFights+1)*5, kingMaxPrice)
}

func (s *Service) kingSeason() (int, error) {
	phase := s.KingPhase()
	if phase.State != KingRunning {
		return 0, ErrKingClosed
	}
	return phase.Season, nil
}

func (s *Service) kingEntry(ctx context.Context, charID int64) (*petarena.Entry, error) {
	season, err := s.kingSeason()
	if err != nil {
		return nil, err
	}
	entry, err := s.loadEntry(ctx, charID, season)
	if errors.Is(err, ErrNotRegistered) {
		return nil, ErrKingTicket
	}
	return entry, err
}

func (s *Service) kingBoard(ctx context.Context, season int) ([]boardRow, error) {
	rows, err := s.board(ctx, season, 0)
	if err != nil {
		return nil, err
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := entryInt(rows[i].entry, entryPlaceKey), entryInt(rows[j].entry, entryPlaceKey)
		if a != b {
			return a < b
		}
		return rows[i].entry.CharacterID < rows[j].entry.CharacterID
	})
	return rows, nil
}

func (s *Service) KingBuyTicket(ctx context.Context, charID int64) (*domainchar.Character, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	season, err := s.kingSeason()
	if err != nil {
		return nil, err
	}
	char, err := s.character(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char.Level < kingMinLevel {
		return nil, ErrKingLevel
	}
	if _, err := s.loadEntry(ctx, charID, season); err == nil {
		return char, nil
	} else if !errors.Is(err, ErrNotRegistered) {
		return nil, err
	}
	entry := &petarena.Entry{CharacterID: charID, Season: season, TeamName: char.Name, LastRank: -1}
	rollEntryDay(entry, s.now())
	entry.ConfData[entryRegionKey], entry.ConfData[entryNameKey], entry.ConfData[entryLevelKey] = 0, char.Name, char.Level
	return s.spend(ctx, entry, domainchar.BasicCurrencyGoldBind, KingTicketPrice, ErrKingBoundGold, func() {})
}

func (s *Service) KingSetTeam(ctx context.Context, charID int64, conf map[string]interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, err := s.kingEntry(ctx, charID)
	if err != nil {
		return err
	}
	char, err := s.character(ctx, charID)
	if err != nil {
		return err
	}
	if err := s.teams.CheckDuelFormation(ctx, charID, conf, kingRules(char.Level)); err != nil {
		return err
	}
	if entryInt(entry, entryPlaceKey) == 0 {
		rows, err := s.kingBoard(ctx, entry.Season)
		if err != nil {
			return err
		}
		last := 0
		if len(rows) > 0 {
			last = entryInt(rows[len(rows)-1].entry, entryPlaceKey)
		}
		entry.ConfData[entryPlaceKey] = last + 1
	}
	entry.ConfData[entryFormation], entry.ConfData[entryNameKey], entry.ConfData[entryLevelKey] = conf, char.Name, char.Level
	if err := s.arenaRepo.SaveEntry(ctx, entry); err != nil {
		return err
	}
	if _, err := s.arenaRepo.GetOrCreateRanking(ctx, charID, entry.Season); err != nil {
		return err
	}
	return s.SavePetFightConfig(ctx, charID, configKing, map[string]interface{}{entryFormation: conf})
}

func (s *Service) KingFormation(ctx context.Context, charID int64) ([]*domainpet.Pet, map[string]interface{}, error) {
	char, err := s.character(ctx, charID)
	if err != nil {
		return nil, nil, err
	}
	pets, err := s.teams.FieldRoster(ctx, charID, char.Level)
	if err != nil {
		return nil, nil, err
	}
	saved, err := s.GetPetFightConfig(ctx, charID, configKing)
	conf, _ := saved[entryFormation].(map[string]interface{})
	return pets, conf, err
}

func (s *Service) KingBuyTurn(ctx context.Context, charID int64, seenMax int) (*domainchar.Character, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, err := s.kingEntry(ctx, charID)
	if err != nil {
		return nil, err
	}
	if entry.MaxFights != seenMax {
		return nil, ErrKingPrice
	}
	return s.buy(ctx, entry, KingTurnPrice(entry.MaxFights), func() { entry.MaxFights++ })
}

func (s *Service) KingClearWait(ctx context.Context, charID int64) (*domainchar.Character, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, err := s.kingEntry(ctx, charID)
	if err != nil {
		return nil, err
	}
	left := entry.CooldownEndsAtMS - s.now().UnixMilli()
	if left <= 0 {
		return s.character(ctx, charID)
	}
	return s.buy(ctx, entry, int((left+29999)/30000), func() { entry.CooldownEndsAtMS = 0 })
}
