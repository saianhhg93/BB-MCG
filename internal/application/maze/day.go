// What a character has left today: chest colour, free refreshes and entries. Kept in the maze feature state.
//
// Before FIX_83 the walk itself was kept there too. Such an unfinished walk cannot go on, so its entry is given back once.
package maze

import (
	"context"
	"errors"
	"strconv"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/pkg/gametime"
)

type Day struct {
	Colour    int
	FreeRolls int
	Entries   int
}

func (d Day) Wire() map[string]interface{} {
	return map[string]interface{}{"preData": map[string]interface{}{
		"level": d.Colour, "cost": RefreshGold, "refreshNumFree": d.FreeRolls, "enterNumRemain": d.Entries,
	}}
}

func (s *Service) Today(ctx context.Context, charID int64) (Day, error) {
	day := Day{Colour: 1, FreeRolls: FreeRefreshes, Entries: DailyEntries}
	if s.features == nil {
		return Day{Colour: 1}, errors.New("feature store is missing")
	}
	states, err := s.features.ListCharacterFeatureStates(ctx, charID)
	if err != nil {
		return Day{Colour: 1}, err
	}
	for _, row := range states {
		if row == nil || row.FeatureKey != domainfeature.FeatureMaze {
			continue
		}
		if saved, _ := row.State["day"].(string); saved != gametime.DayKey(s.runs.Now()) {
			continue
		}
		day.Colour = max(1, min(number(row.State["level"], day.Colour), MaxColour))
		day.FreeRolls = max(0, number(row.State["refreshNumFree"], day.FreeRolls))
		day.Entries = max(0, number(row.State["enterNumRemain"], day.Entries))
		if unfinished, _ := row.State["inMaze"].(bool); unfinished {
			day.Entries++
		}
	}
	return day, nil
}

func (s *Service) SaveDay(ctx context.Context, charID int64, day Day) error {
	return s.features.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureMaze,
		State: map[string]interface{}{
			"day": gametime.DayKey(s.runs.Now()), "level": day.Colour, "refreshNumFree": day.FreeRolls, "enterNumRemain": day.Entries,
		},
	})
}

func (s *Service) Refreshed(day Day) (Day, int64) {
	if day.FreeRolls > 0 {
		day.FreeRolls--
		day.Colour = min(day.Colour+1, MaxColour)
		return day, 0
	}
	if s.roll(fullPct) < RefreshPct {
		day.Colour = min(day.Colour+1, MaxColour)
	}
	return day, RefreshGold
}

func number(raw interface{}, fallback int) int {
	switch v := raw.(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case string:
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}
