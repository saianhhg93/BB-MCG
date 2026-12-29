// Random encounter creature filtering and deterministic roll selection.
// Allows Mysterious Monster (591) into map 577 and 47 random encounters while keeping all other boss-flagged rows excluded.
package combat

import (
	"math/rand"

	"mcgame-server/internal/gamedata/models"
)

const (
	khongGianFloor2MapID      = 577
	warSpaceMapID             = 47
	mysteriousMonsterCreature = 591
	matDaoFloor1MapID         = 140106
	matDaoFloor2MapID         = 140105
	matDaoFloor3MapID         = 140104
	matDaoFloor12BossID       = 452
	matDaoFloor3BossID        = 727
)

func isAllowedBossRandomEncounter(mapID, creatureID int) bool {
	if (mapID == khongGianFloor2MapID || mapID == warSpaceMapID) && creatureID == mysteriousMonsterCreature {
		return true
	}
	if (mapID == matDaoFloor1MapID || mapID == matDaoFloor2MapID) && creatureID == matDaoFloor12BossID {
		return true
	}
	if mapID == matDaoFloor3MapID && creatureID == matDaoFloor3BossID {
		return true
	}
	return false
}

func filterRandomEncounterCreatures(mapID int, mapCreatures []*models.MapCreatureTemplate) []*models.MapCreatureTemplate {
	eligible := make([]*models.MapCreatureTemplate, 0, len(mapCreatures))
	for _, mc := range mapCreatures {
		if mc == nil {
			continue
		}
		if mc.BossFlag == 0 || isAllowedBossRandomEncounter(mapID, int(mc.Cid)) {
			eligible = append(eligible, mc)
		}
	}
	return eligible
}

func pickRandomMapCreature(entries []*models.MapCreatureTemplate, roll float64, fallbackIdx int) *models.MapCreatureTemplate {
	if len(entries) == 0 {
		return nil
	}
	for _, entry := range entries {
		if roll >= entry.StartRate && roll < entry.EndRate {
			return entry
		}
	}
	if fallbackIdx < 0 || fallbackIdx >= len(entries) {
		fallbackIdx = 0
	}
	return entries[fallbackIdx]
}

func selectRandomMapCreaturesWithRoll(entries []*models.MapCreatureTemplate, count int, rollFn func() float64, fallbackFn func(int) int) []*models.MapCreatureTemplate {
	if len(entries) == 0 || count <= 0 {
		return nil
	}
	if rollFn == nil {
		rollFn = func() float64 { return rand.Float64() * 100 }
	}
	if fallbackFn == nil {
		fallbackFn = rand.Intn
	}
	selected := make([]*models.MapCreatureTemplate, 0, count)
	for i := 0; i < count; i++ {
		selected = append(selected, pickRandomMapCreature(entries, rollFn(), fallbackFn(len(entries))))
	}
	return selected
}
