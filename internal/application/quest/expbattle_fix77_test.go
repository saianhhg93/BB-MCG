// FIX_77 Commit 4 tests (#2 Trị An Chiến tích, #16 no infinite medal exploit, #17 rt=10 fees & 1102 closed).
package quest

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func TestFIX77C3_TriAnTenRoundsExpBattleAndChests(t *testing.T) {
	ctx := context.Background()
	loops := []models.QuestLoopTemplate{{ID: 4, Name: "Trị An", Num: 10, Refresh: 600, MinLevel: 30, MaxLevel: 160}}
	quests := []models.QuestTemplate{{ID: 4001, Name: "TA", Type: 7, SubType: "7-4", MinLevel: 1, MaxLevel: 160, Gender: 2}}
	svc, c, _, _, qRepo, _ := newFIX77LoopEnv(t, 100, loops, quests)

	if _, _, err := svc.TakeLoop(ctx, c.ID, 4); err != nil {
		t.Fatal(err)
	}
	prevExp := int64(0)
	for round := 1; round <= 10; round++ {
		beforeEB := c.ExpBattle
		_, rewards, err := svc.CompleteQuest(ctx, c.ID, 4001)
		if err != nil {
			t.Fatalf("round %d failed: %v", round, err)
		}
		gotExp := rewards["exp"].(int64)
		if round > 1 && gotExp <= prevExp {
			t.Fatalf("round %d exp %d did not increase over %d", round, gotExp, prevExp)
		}
		prevExp = gotExp
		deltaEB := c.ExpBattle - beforeEB
		wantEB := int64(0)
		if round <= 3 {
			wantEB = 50
		}
		if deltaEB != wantEB {
			t.Fatalf("round %d expBattle delta = %d, want %d", round, deltaEB, wantEB)
		}
		if round == 5 || round == 10 {
			notified, _ := rewards["notifiedItems"].([]map[string]interface{})
			found4837 := false
			for _, n := range notified {
				if n["i"] == 4837 {
					found4837 = true
				}
			}
			if !found4837 {
				t.Fatalf("round %d missing chest 4837 in notifiedItems: %#v", round, notified)
			}
		}
	}
	if c.ExpBattle != 150 {
		t.Fatalf("total Trị An expBattle = %d, want 150", c.ExpBattle)
	}

	c.ExpBattle = 200
	_, _, err := svc.TakeLoop(ctx, c.ID, 4)
	if err == nil {
		t.Fatal("same-day retake must fail")
	}
	_ = qRepo
}

func TestFIX77C4_Rt10FeesNoExploitAnd1102Closed(t *testing.T) {
	ctx := context.Background()
	gd := gamedata.NewManager(nil, zap.NewNop())
	rows := []models.QuestTemplate{
		{ID: 1102, Name: "Test", Type: 6, Rt: 10, Rn: 0, Gender: 2},
		{ID: 1662, Name: "Bất Diệt", Type: 6, Rt: 10, Rn: 30000, Gender: 2},
		{ID: 1669, Name: "Dũng Giả", Type: 6, Rt: 10, Rn: 1000, Gender: 2},
		{ID: 5191, Name: "100 CT", Type: 6, Rt: 10, Rn: 100, Gender: 2},
		{ID: 5192, Name: "500 CT", Type: 6, Rt: 10, Rn: 500, Gender: 2},
		{ID: 5193, Name: "1000 CT", Type: 6, Rt: 10, Rn: 1000, Gender: 2},
		{ID: 2465, Name: "Thăng Cấp", Type: 1, Rt: 10, Rn: 5000, Gender: 2},
	}
	raws := make([]json.RawMessage, 0, len(rows))
	for _, r := range rows {
		b, _ := json.Marshal(r)
		raws = append(raws, b)
	}
	if err := gd.GetCache().LoadTable(models.TableQuest, raws); err != nil {
		t.Fatal(err)
	}

	c := domainchar.NewCharacter(uuid.New(), "CTHero", 1, 0)
	c.ID, c.Level, c.ExpBattle = 1, 100, 1000
	qRepo := &cbCountQuestRepo{feeTestQuestRepo: &feeTestQuestRepo{}}
	svc := NewService(qRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(&atCharRepo{c: c})

	if _, err := svc.AcceptQuest(ctx, c.ID, 1102, nil); RuleErrorMessage(err) != MsgFeatureNotOpen {
		t.Fatalf("quest 1102 must stay closed, got %v", err)
	}

	if _, err := svc.AcceptQuest(ctx, c.ID, 5193, nil); err != nil || c.ExpBattle != 0 {
		t.Fatalf("5193 charge failed: err=%v eb=%d", err, c.ExpBattle)
	}
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 5193); err != nil {
		t.Fatal(err)
	}
	if err := c.AddCurrency(domainchar.CurrencyExpBattle, 100); err != nil {
		t.Fatal(err)
	}
	if c.ExpBattle > 1000 {
		t.Fatalf("medal exploit detected: started 1000, ended %d", c.ExpBattle)
	}

	c.ExpBattle = 4999
	if _, err := svc.AcceptQuest(ctx, c.ID, 2465, nil); RuleErrorMessage(err) != "Không đủ Chiến tích, cần 5000." {
		t.Fatalf("expected insufficient Chiến tích error, got %v", err)
	}

	qRepo.saveErr = errors.New("save failed")
	c.ExpBattle = 5000
	if _, err := svc.AcceptQuest(ctx, c.ID, 2465, nil); err == nil || c.ExpBattle != 5000 {
		t.Fatalf("save error must refund ExpBattle: err=%v eb=%d", err, c.ExpBattle)
	}

	qRepo.saveErr = nil
	qRepo.active = append(qRepo.active, &domainquest.QuestProgress{ID: 77, CharacterID: c.ID, QuestID: 1662, Status: domainquest.QuestStatusActive})
	if _, _, err := svc.CompleteQuest(ctx, c.ID, 1662); err != nil {
		t.Fatalf("previously accepted quest must still complete cleanly: %v", err)
	}
}
