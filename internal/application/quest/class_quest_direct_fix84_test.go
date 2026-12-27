// FIX_84 Part A RED->GREEN test for direct accept refusal on unoffered class quests.
package quest

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestClassQuest_DirectAcceptRefused(t *testing.T) {
	logger := zap.NewNop()
	char := &domainchar.Character{ID: 100, Level: 50, ClassID: 4, Gender: 0, MapID: 32}
	charRepo := &questTestCharacterRepo{char: char}
	questRepo := newQuestTestQuestRepo()

	gm := gamedata.NewManager(nil, logger)
	nRaw, _ := json.Marshal(models.NpcTemplate{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32})
	qRaw, _ := json.Marshal(models.QuestTemplate{ID: 6101, Name: "Tìm Vật Tư", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 30, MaxLevel: 160, Gender: 2, ReqClass: "all"})
	if err := gm.GetCache().LoadTable(models.TableNpc, []json.RawMessage{nRaw}); err != nil {
		t.Fatalf("load npc: %v", err)
	}
	if err := gm.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qRaw}); err != nil {
		t.Fatalf("load quest: %v", err)
	}

	svc := NewService(questRepo, logger)
	svc.SetGameDataManager(gm)
	svc.SetCharacterRepository(charRepo)

	if _, _, _, err := svc.AcceptQuestWithFeeInfo(context.Background(), char.ID, 6101, nil); err == nil {
		t.Fatalf("expected direct AcceptQuestWithFeeInfo for unoffered class quest 6101 to be refused")
	}
	active, _ := questRepo.FindActiveByCharacter(context.Background(), char.ID)
	if len(active) != 0 {
		t.Fatalf("expected 0 active quests after refused direct accept, got %d", len(active))
	}
}
