// Arena registration state. The formation, level group and owner snapshot live in the entry's conf_data, so a board
// never needs one character lookup per row and last week's groups stay as they were. Fight counters roll over daily.
package petarena

import (
	"context"
	"errors"
	"strings"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/petarena"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"

	apppet "mcgame-server/internal/application/pet"
)

const (
	keepTeamName     = "nl"
	configFarm       = "farm"
	configArena      = "arena"
	configActivity   = "arena_act"
	entryFormation   = "conf1"
	entryRegionKey   = "region"
	entryNameKey     = "name"
	entryLevelKey    = "level"
	entryDayKey      = "day"
	baseMinPetGrowth = 1.9
)

func arenaConfigKey(activity bool) string {
	if activity {
		return configActivity
	}
	return configArena
}

func entryInt(entry *petarena.Entry, key string) int {
	switch v := entry.ConfData[key].(type) {
	case float64:
		return int(v)
	case int:
		return v
	case int64:
		return int(v)
	}
	return 0
}

func entryText(entry *petarena.Entry, key string) string {
	text, _ := entry.ConfData[key].(string)
	return text
}

func entryConf(entry *petarena.Entry) map[string]interface{} {
	conf, _ := entry.ConfData[entryFormation].(map[string]interface{})
	return conf
}

func rollEntryDay(entry *petarena.Entry, now time.Time) {
	today := gametime.DayKey(now)
	if entry.ConfData == nil {
		entry.ConfData = map[string]interface{}{}
	}
	if entryText(entry, entryDayKey) != today {
		entry.UsedFights = 0
		entry.MaxFights = BaseDailyFights
		entry.ConfData[entryDayKey] = today
	}
}

func (s *Service) loadEntry(ctx context.Context, charID int64, season int) (*petarena.Entry, error) {
	entry, err := s.arenaRepo.GetEntry(ctx, charID, season)
	if errors.Is(err, pkgerrors.ErrNotFound) || (err == nil && entry == nil) {
		return nil, ErrNotRegistered
	}
	if err != nil {
		return nil, err
	}
	rollEntryDay(entry, s.now())
	return entry, nil
}

func (s *Service) character(ctx context.Context, charID int64) (*domainchar.Character, error) {
	if s.charRepo == nil || charID <= 0 {
		return nil, pkgerrors.ErrUnauthorized
	}
	char, err := s.charRepo.FindByID(ctx, charID)
	if err != nil {
		return nil, err
	}
	if char == nil {
		return nil, pkgerrors.ErrNotFound
	}
	return char, nil
}

func formationRules(level, season int) apppet.DuelRules {
	if leads := activityLeads(season); leads != nil {
		return apppet.DuelRules{OwnerLevel: level, Seats: activitySeats, LeadPetTIDs: leads}
	}
	return apppet.DuelRules{OwnerLevel: level, Seats: regionSeats[levelRegion(level)], MinTopGrowth: baseMinPetGrowth}
}

func (s *Service) Register(ctx context.Context, charID int64, teamName string, conf map[string]interface{}, activity bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := s.now()
	season, err := currentSeason(now, activity)
	if err != nil {
		return err
	}
	char, err := s.character(ctx, charID)
	if err != nil {
		return err
	}
	if char.Level < arenaMinLevel {
		return ErrLevelTooLow
	}
	if s.teams == nil {
		return pkgerrors.ErrSystemError
	}
	if err := s.teams.CheckDuelFormation(ctx, charID, conf, formationRules(char.Level, season)); err != nil {
		return err
	}

	entry, err := s.loadEntry(ctx, charID, season)
	if errors.Is(err, ErrNotRegistered) {
		teamName = strings.TrimSpace(teamName)
		if teamName == "" || teamName == keepTeamName {
			return ErrTeamName
		}
		entry = &petarena.Entry{CharacterID: charID, Season: season, TeamName: teamName, LastRank: s.lastRank(ctx, charID, now, activity)}
		rollEntryDay(entry, now)
	} else if err != nil {
		return err
	}
	entry.ConfData[entryFormation] = conf
	entry.ConfData[entryRegionKey] = levelRegion(char.Level)
	entry.ConfData[entryNameKey] = char.Name
	entry.ConfData[entryLevelKey] = char.Level
	if _, err := s.arenaRepo.GetOrCreateRanking(ctx, charID, season); err != nil {
		return err
	}
	if err := s.arenaRepo.SaveEntry(ctx, entry); err != nil {
		return err
	}
	return s.SavePetFightConfig(ctx, charID, arenaConfigKey(activity), map[string]interface{}{entryFormation: conf})
}

func (s *Service) GetPetFightConfig(ctx context.Context, charID int64, configKey string) (map[string]interface{}, error) {
	config, err := s.arenaRepo.GetFightConfig(ctx, charID, configKey)
	if errors.Is(err, pkgerrors.ErrNotFound) || (err == nil && (config == nil || len(config.ConfData) == 0)) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return config.ConfData, nil
}

func (s *Service) SavePetFightConfig(ctx context.Context, charID int64, configKey string, confData map[string]interface{}) error {
	return s.arenaRepo.SaveFightConfig(ctx, &petarena.FightConfig{CharacterID: charID, ConfigKey: configKey, ConfData: confData})
}

func (s *Service) FarmFormation(ctx context.Context, charID int64) (map[string]interface{}, error) {
	return s.GetPetFightConfig(ctx, charID, configFarm)
}

func (s *Service) SaveFarmFormation(ctx context.Context, charID int64, conf map[string]interface{}) error {
	return s.SavePetFightConfig(ctx, charID, configFarm, map[string]interface{}{entryFormation: conf})
}

func (s *Service) ArenaFormation(ctx context.Context, charID int64, activity bool) (map[string]interface{}, error) {
	return s.GetPetFightConfig(ctx, charID, arenaConfigKey(activity))
}
