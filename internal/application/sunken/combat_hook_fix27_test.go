// FIX_27 regression tests verifying Sunken OnSunkenBattleEnd (maps 621..645) advances stages and triggers CompleteRun at map 645.
package sunken

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type multiCharStore struct {
	chars map[int64]*domainchar.Character
}

func (s *multiCharStore) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return s.chars[id], nil
}
func (s *multiCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.chars[c.ID] = c
	return nil
}
func (s *multiCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}

func TestOnSunkenBattleEndProgressesAndCompletesRun(t *testing.T) {
	chars := map[int64]*domainchar.Character{}
	for _, id := range []int64{55, 56, 57} {
		c := domainchar.NewCharacter(uuid.New(), "BossSlayer", 1, 0)
		c.ID, c.Level = id, 80
		chars[id] = c
	}
	repo := &sunkenTestRepo{}
	feat := &sunkenFeatRepo{states: map[string]*domainfeature.CharacterFeatureState{}}
	svc := NewService(repo, &multiCharStore{chars: chars}, feat, nil, zap.NewNop())
	ctx := context.Background()

	res, _ := svc.Enter(ctx, 55, []int64{55, 56, 57})
	if res["f"] != true {
		t.Fatalf("SunkenEnter failed: %#v", res)
	}

	svc.OnSunkenBattleEnd(ctx, 622, []int64{55}, false)
	svc.mu.RLock()
	lives := svc.activeRuns[55].Lives
	svc.mu.RUnlock()
	if lives != SunkenDefaultLife-1 {
		t.Fatalf("lives after loss = %d, want %d", lives, SunkenDefaultLife-1)
	}

	svc.OnSunkenBattleEnd(ctx, 635, []int64{56}, true)
	svc.mu.RLock()
	stage, floor := svc.activeRuns[55].Stage, svc.activeRuns[55].Floor
	svc.mu.RUnlock()
	if stage != 3 || floor != 15 {
		t.Fatalf("unexpected stage/floor after map 635 win: stage=%d floor=%d", stage, floor)
	}

	svc.OnSunkenBattleEnd(ctx, SunkenEndMapID, []int64{55, 56}, true)
	data := svc.GetData(ctx, 55, []int64{55, 56, 57})
	me := data["me"].(map[string]interface{})
	if me["cleared"] != true {
		t.Fatalf("expected cleared=true after map 645 win, got %#v", me)
	}
	if _, ok := svc.TakeTopAward(ctx, 55); !ok {
		t.Fatalf("expected TakeTopAward to succeed after map 645 win")
	}
}
