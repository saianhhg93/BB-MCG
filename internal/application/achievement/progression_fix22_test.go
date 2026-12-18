// Unit tests for FIX_22 achievement EventBus progression and completion notification.
package achievement

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	domainachievement "mcgame-server/internal/domain/achievement"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type progressionTestRepo struct {
	achievementTestRepo
	completed []int64
}

func (r *progressionTestRepo) UpsertProgress(_ context.Context, p *domainachievement.Progress) (*domainachievement.Progress, error) {
	for i, cur := range r.rows {
		if cur != nil && cur.AchievementID == p.AchievementID {
			r.rows[i] = p
			return p, nil
		}
	}
	r.rows = append(r.rows, p)
	return p, nil
}

func (r *progressionTestRepo) MarkCompleted(_ context.Context, _ int64, achievementID int64, completedAt time.Time) (*domainachievement.Progress, error) {
	r.completed = append(r.completed, achievementID)
	for _, cur := range r.rows {
		if cur != nil && cur.AchievementID == achievementID {
			cur.IsCompleted = true
			cur.CompletedAt = &completedAt
			return cur, nil
		}
	}
	return nil, nil
}

type stubCharStore struct {
	ch *domainchar.Character
}

func (s *stubCharStore) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return s.ch, nil
}

type stubCallbackPusher struct {
	pushed []string
}

func (p *stubCallbackPusher) SendToCharacter(_ int64, method string, _ ...interface{}) {
	p.pushed = append(p.pushed, method)
}

func TestAchievement_ProgressionOnLoginLevelUpAndBattle(t *testing.T) {
	mgr := gamedata.NewManager(nil, zap.NewNop())
	b1, _ := json.Marshal(models.AchievementTemplate{ID: 1005, Enable: 1, Award: 10})
	b2, _ := json.Marshal(models.AchievementTemplate{ID: 6011, Enable: 1, Award: 15})
	_ = mgr.GetCache().LoadTable(models.TableAchievement, []json.RawMessage{b1, b2})

	r1, _ := json.Marshal(models.AchievementRequireTemplate{ID: 1, Aid: 1005, Type: 4, Num: 20})
	r2, _ := json.Marshal(models.AchievementRequireTemplate{ID: 2, Aid: 6011, Type: 12, Num: 2})
	_ = mgr.GetCache().LoadTable(models.TableAchievementRequire, []json.RawMessage{r1, r2})

	repo := &progressionTestRepo{}
	pusher := &stubCallbackPusher{}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)
	svc.SetCharacterStore(&stubCharStore{ch: &domainchar.Character{ID: 9, Level: 25}})
	svc.SetCallbackPusher(pusher)

	ctx := context.Background()
	if err := svc.OnLogin(ctx, 9); err != nil {
		t.Fatalf("OnLogin failed: %v", err)
	}
	if len(repo.completed) != 1 || repo.completed[0] != 1005 {
		t.Fatalf("expected level achievement 1005 completed on login, got %v", repo.completed)
	}

	_ = svc.OnBattleEnded(ctx, 9, 1, true)
	_ = svc.OnBattleEnded(ctx, 9, 1, true)
	if len(repo.completed) != 2 || repo.completed[1] != 6011 {
		t.Fatalf("expected battle achievement 6011 completed on 2nd win, got %v", repo.completed)
	}
	if len(pusher.pushed) != 2 || pusher.pushed[0] != "updateAchieveLog" {
		t.Fatalf("expected 2 updateAchieveLog pushes, got %v", pusher.pushed)
	}
}
