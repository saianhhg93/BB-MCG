// Class rank promotion quest resolver mapping real promotion quests (type=1) to ranks 1..5.
package quest

import (
	"strings"

	"mcgame-server/internal/gamedata/models"
)

func classRankFromPromotionQuest(q *models.QuestTemplate) (int, bool) {
	if q == nil {
		return 0, false
	}
	switch int(q.ID) {
	case 686, 687, 688, 689, 690, 691:
		return 1, true
	case 677:
		return 2, true
	case 2471:
		return 3, true
	case 4045:
		return 4, true
	case 5414:
		return 5, true
	}
	text := strings.ToLower(strings.TrimSpace(q.AScriptText))
	switch text {
	case "sơ cấp nghề":
		return 1, true
	case "trung cấp nghề":
		return 2, true
	case "cao cấp nghề":
		return 3, true
	case "chuyên gia":
		return 4, true
	case "tông sư":
		return 5, true
	}
	return 0, false
}
