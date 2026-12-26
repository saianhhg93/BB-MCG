// Payload of onAddChaQuest. Both clients read the quest row from arg.d and write arg.pos and arg.clsData into it, and
// Flash opens the row through d.data (color, type, id). A payload without d, or a quest without a template, throws
// #1010 there, so every sender builds it here and skips a quest the game data does not know.
package quest

import (
	"context"
	"strconv"

	"mcgame-server/internal/domain/quest"
)

func (s *Service) AddQuestPayload(ctx context.Context, qp *quest.QuestProgress, activeCount int) (map[string]interface{}, bool) {
	if s == nil || qp == nil {
		return nil, false
	}
	row := s.EnrichQuestDTO(ctx, qp)
	data, ok := row["data"].(map[string]interface{})
	if !ok {
		return nil, false
	}
	data["color"] = row["c"]

	payload := make(map[string]interface{}, len(row)+4)
	for k, v := range row {
		payload[k] = v
	}
	payload["qid"] = strconv.Itoa(qp.QuestID)
	payload["st"] = row["state"]
	payload["d"] = row
	payload["qn"] = activeCount
	return payload, true
}
