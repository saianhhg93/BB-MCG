// FIX_57: onAddChaQuest carries the row in d with d.data, and a quest without a template is never sent (#1010).
package quest

import (
	"context"
	"testing"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFix57_AddQuestPayloadHasTheRowBothClientsRead(t *testing.T) {
	svc := NewService(nil, zap.NewNop())
	svc.SetGameDataManager(memrepo.GameData(t, map[string][]string{"TBL_QUEST": {`{"id":2461,"name":"Lục Tiên Cảnh","type":6,"color":2}`}}))
	payload, ok := svc.AddQuestPayload(context.Background(), &domainquest.QuestProgress{QuestID: 2461}, 4)
	if !ok || payload["qn"] != 4 || payload["qid"] != "2461" {
		t.Fatalf("payload %v", payload)
	}
	row, ok := payload["d"].(map[string]interface{})
	if !ok {
		t.Fatal("d is missing")
	}
	data, ok := row["data"].(map[string]interface{})
	if !ok || data["type"] != 6 || data["color"] != 2 {
		t.Fatalf("d.data = %v", row["data"])
	}
	if _, ok := svc.AddQuestPayload(context.Background(), &domainquest.QuestProgress{QuestID: 9}, 1); ok {
		t.Fatal("a quest without a template was sent")
	}
}
