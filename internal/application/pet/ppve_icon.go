// Pet PVE Carve icon upgrade (ppLevelUpPetIcon) updating slot carve IDs, KP balance, and master level.
package pet

import (
	"context"
	"errors"
	"strconv"

	"mcgame-server/internal/gamedata/models"
)

var (
	ppveIconUnlockFloors = [6]int{0, 20, 40, 60, 80, 100}
	ErrPPVENotEnoughKP   = errors.New("ppve: not enough kp")
	ErrPPVEIconLocked    = errors.New("ppve: icon locked")
)

const ppveCarveMaxLev = 20

func (s *PPVEService) LevelUpPetIcon(ctx context.Context, charID int64, partIndex, iconIndex int) (*PPVEState, error) {
	if partIndex < 0 || partIndex > 7 || iconIndex < 0 || iconIndex > 5 {
		return nil, ErrPPVEIconLocked
	}
	state, err := s.LoadState(ctx, charID)
	if err != nil {
		return nil, err
	}
	applyPPVEDailyReset(state, ppveToday())

	if state.PPVEFloor < ppveIconUnlockFloors[iconIndex] {
		return nil, ErrPPVEIconLocked
	}

	if state.P == nil {
		state.P = make(map[string]interface{})
	}
	partKey := "s" + strconv.Itoa(partIndex)
	partMap, ok := state.P[partKey].(map[string]interface{})
	if !ok || partMap == nil {
		partMap = make(map[string]interface{})
		state.P[partKey] = partMap
	}

	iconKey := strconv.Itoa(iconIndex)
	curCarveID := ppveAnyInt(partMap[iconKey])
	var nextCarveID int
	if curCarveID <= 0 {
		nextCarveID = (partIndex+1)*1000 + (iconIndex+1)*100 + 1
	} else {
		curLev := curCarveID % 100
		if curLev >= ppveCarveMaxLev {
			return nil, ErrPPVEIconLocked
		}
		nextCarveID = curCarveID + 1
	}

	costKP := 25
	if cg, okCG := s.gameData.(interface{ GetCarve(int) *models.CarveTemplate }); okCG {
		if tpl := cg.GetCarve(nextCarveID); tpl != nil && tpl.Costkp > 0 {
			costKP = int(tpl.Costkp)
		}
	}
	if state.KP < costKP {
		return nil, ErrPPVENotEnoughKP
	}
	state.KP -= costKP
	partMap[iconKey] = nextCarveID

	totalLevels := 0
	for pIdx := 0; pIdx < 8; pIdx++ {
		if pm, okPM := state.P["s"+strconv.Itoa(pIdx)].(map[string]interface{}); okPM {
			for iIdx := 0; iIdx < 6; iIdx++ {
				if cid := ppveAnyInt(pm[strconv.Itoa(iIdx)]); cid > 0 {
					totalLevels += cid % 100
				}
			}
		}
	}
	mlv := totalLevels / 20
	if mlv > 48 {
		mlv = 48
	}
	state.MasterLevel = mlv

	if err := s.saveState(ctx, charID, state); err != nil {
		return nil, err
	}
	return state, nil
}

func ppveAnyInt(v interface{}) int {
	switch x := v.(type) {
	case int:
		return x
	case int64:
		return int(x)
	case float64:
		return int(x)
	}
	return 0
}
