// Regression tests for FIX_28 achievement req.Type mappings (daily login, level guard, battle, item use).
package achievement

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

func TestAchievement_FIX28ProgressionMappingsAndGuards(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	tpls := []models.AchievementTemplate{
		{ID: 1001, Enable: 1, Award: 5},
		{ID: 2034, Enable: 1, Award: 5},
		{ID: 1051, Enable: 1, Award: 10},
		{ID: 4001, Enable: 1, Award: 10},
		{ID: 6002, Enable: 1, Award: 10},
	}
	var rawTpls []json.RawMessage
	for _, tpl := range tpls {
		b, _ := json.Marshal(tpl)
		rawTpls = append(rawTpls, b)
	}
	_ = mgr.GetCache().LoadTable(models.TableAchievement, rawTpls)

	reqs := []models.AchievementRequireTemplate{
		{ID: 1, Aid: 1001, Type: 4, Num: 0},
		{ID: 2, Aid: 2034, Type: 4, Num: 30},
		{ID: 3, Aid: 1051, Type: 8, Num: 2},
		{ID: 4, Aid: 4001, Type: 20, Num: 1},
		{ID: 5, Aid: 6002, Type: 9, Num: 3},
	}
	var rawReqs []json.RawMessage
	for _, req := range reqs {
		b, _ := json.Marshal(req)
		rawReqs = append(rawReqs, b)
	}
	_ = mgr.GetCache().LoadTable(models.TableAchievementRequire, rawReqs)

	repo := &progressionTestRepo{}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetCharacterStore(&stubCharStore{ch: &domainchar.Character{ID: 11, Level: 50}})

	ctx := context.Background()
	_ = svc.OnLogin(ctx, 11)
	_ = svc.OnLogin(ctx, 11)
	_ = svc.OnLevelUp(ctx, 11, 1, 50)
	_ = svc.OnBattleEnded(ctx, 11, 1, true)
	_ = svc.OnItemUsed(ctx, 11, 3001, 3)

	completed := map[int64]bool{}
	for _, aid := range repo.completed {
		completed[aid] = true
	}
	if !completed[1001] || completed[2034] {
		t.Fatalf("expected 1001 completed and pet-slot 2034 NOT completed by level, got %v", completed)
	}
	if !completed[4001] || !completed[6002] {
		t.Fatalf("expected battle 4001 and itemUse 6002 completed, got %v", completed)
	}
	for _, row := range repo.rows {
		if row != nil && row.AchievementID == 1051 && row.Progress != 1 {
			t.Fatalf("expected ICT daily login dedupe to keep 1051 at progress=1 on same day, got %d", row.Progress)
		}
	}
}
