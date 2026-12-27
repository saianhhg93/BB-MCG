// Fallback portal destination mapping for transport gates missing 'from' references in static sceneitem data.
package scene

import (
	"strings"

	"mcgame-server/internal/gamedata/models"
)

var gateTargetMapFallback = map[int]int{
	730:  9,
	731:  3,
	757:  1,
	762:  27,
	768:  10,
	811:  1,
	1422: 503,
	1423: 500,
	1424: 502,
	1453: 2001,
	1455: 2000,
	1456: 9,
	1723: 2002,
	1728: 2001,
	1729: 33,
	1779: 500,
	1947: 140105,
	2018: 55,
	2020: 55,
	3471: 21,
	3472: 44,
	3473: 9,
	3478: 9,
	3479: 9,
	3536: 601,
	3558: 600,
	3559: 602,
	3566: 601,
	3567: 600,
	3568: 600,
	3569: 602,
	3570: 602,
	3571: 602,
	3572: 602,
	3573: 602,
	3574: 602,
	3575: 602,
	3576: 602,
	3577: 602,
	3578: 602,
	3579: 602,
	3580: 602,
	3581: 602,
	3582: 602,
	3583: 602,
	3584: 602,
	3585: 603,
	3586: 602,
	3587: 604,
	3594: 603,
}

var pairedGateFallback = map[int]int{
	1427: 1428,
	1428: 1427,
	1429: 1430,
	1430: 1429,
	1431: 1432,
	1432: 1431,
	1433: 1434,
	1434: 1433,
	1435: 1436,
	1436: 1435,
	1437: 1438,
	1438: 1437,
	1439: 1440,
	1440: 1439,
	1441: 1442,
	1442: 1441,
}

func (s *Service) resolveFallbackTeleportDestination(sourceGate *models.SceneitemInstanceTemplate) *TeleportDestination {
	if sourceGate == nil || s.gameDataManager == nil {
		return nil
	}

	if destGateID, ok := pairedGateFallback[int(sourceGate.ID)]; ok {
		if destGate := s.gameDataManager.GetSceneItemInstance(destGateID); destGate != nil && int(destGate.PosMapID) > 0 {
			return &TeleportDestination{
				MapID: int(destGate.PosMapID),
				X:     int(destGate.PosX) + 100,
				Y:     int(destGate.PosY) + 100,
			}
		}
	}

	targetMapID := gateTargetMapFallback[int(sourceGate.ID)]
	if targetMapID <= 0 && sourceGate.Name != "" {
		gateName := strings.TrimSpace(sourceGate.Name)
		for _, m := range s.gameDataManager.GetAllMaps() {
			if m != nil && strings.EqualFold(strings.TrimSpace(m.Name), gateName) {
				targetMapID = int(m.ID)
				break
			}
		}
	}
	if targetMapID <= 0 {
		return nil
	}

	destX, destY := 500, 500
	if targetMap := s.gameDataManager.GetMap(targetMapID); targetMap != nil {
		if targetMap.SafeX > 0 && targetMap.SafeY > 0 {
			destX = int(targetMap.SafeX)
			destY = int(targetMap.SafeY)
		} else if targetMap.Width > 0 && targetMap.Height > 0 {
			destX = int(targetMap.Width) / 2
			destY = int(targetMap.Height) / 2
		}
	}

	return &TeleportDestination{
		MapID: targetMapID,
		X:     destX,
		Y:     destY,
	}
}
