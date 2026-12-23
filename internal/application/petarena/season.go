// Pet arena calendar and level groups. A season is one ICT week; the event arena runs on its own season ids in a
// four week cycle: three weeks with a different lead pet each, then one week of rest. The panel texts fix the groups
// (A 35-74 ... F 155+), the team sizes and the lead pet kinds; the original event dates are long past, so the
// repeating cycle is the server's choice.
package petarena

import (
	"time"

	"mcgame-server/pkg/gametime"
)

const (
	activitySeasonOffset = 1000000
	activityCycleWeeks   = 4
	activityWeeks        = 3
	arenaMinLevel        = 35
	arenaRegions         = 6
	activitySeats        = 3
)

var (
	seasonEpoch  = time.Date(2024, 1, 1, 0, 0, 0, 0, gametime.ICT)
	regionFloors = [arenaRegions]int{35, 75, 95, 115, 135, 155}
	regionSeats  = [arenaRegions]int{2, 3, 4, 5, 5, 5}
	activityPets = [activityWeeks]struct {
		petType int
		leads   []int
	}{
		{1, []int{2277, 2278}},
		{2, []int{2290, 2291}},
		{6, []int{2292, 2293}},
	}
)

func weekSeason(now time.Time) int {
	return int(gametime.StartOfWeekMonday(now).Sub(seasonEpoch).Hours()/(24*7)) + activityCycleWeeks
}

func activityWeek(season int) int {
	return season % activityCycleWeeks
}

func currentSeason(now time.Time, activity bool) (int, error) {
	season := weekSeason(now)
	if !activity {
		return season, nil
	}
	if activityWeek(season) >= activityWeeks {
		return 0, ErrActivityClosed
	}
	return activitySeasonOffset + season, nil
}

func previousSeason(now time.Time, activity bool) int {
	season := weekSeason(now) - 1
	if !activity {
		return season
	}
	for activityWeek(season) >= activityWeeks {
		season--
	}
	return activitySeasonOffset + season
}

func activityLeads(season int) []int {
	if season < activitySeasonOffset {
		return nil
	}
	return activityPets[activityWeek(season-activitySeasonOffset)].leads
}

func levelRegion(level int) int {
	region := 0
	for i, floor := range regionFloors {
		if level >= floor {
			region = i
		}
	}
	return region
}

func (s *Service) ActivityInfo() map[string]interface{} {
	now := s.now()
	season, err := currentSeason(now, true)
	if err != nil {
		return map[string]interface{}{}
	}
	week := activityWeek(season - activitySeasonOffset)
	leads := make([]interface{}, 0, len(activityPets[week].leads))
	for _, tid := range activityPets[week].leads {
		leads = append(leads, float64(tid))
	}
	return map[string]interface{}{"actinfo": map[string]interface{}{
		"id":        week + 1,
		"petType":   activityPets[week].petType,
		"leadPetId": leads,
		"endTime":   float64(gametime.NextWeekMonday(now).UnixMilli()),
	}}
}
