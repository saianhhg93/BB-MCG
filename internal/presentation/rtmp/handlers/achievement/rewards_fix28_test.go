// Regression tests for FIX_28 achievement EXP reward (reward_type=5) granting experience and sending onUPP.
package achievement

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type achTestCharRepo struct {
	char *domainchar.Character
}

func (r *achTestCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *achTestCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *achTestCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *achTestCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *achTestCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *achTestCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}
func (r *achTestCharRepo) Delete(context.Context, int64) error                { return nil }
func (r *achTestCharRepo) ExistsByName(context.Context, string) (bool, error) { return false, nil }
func (r *achTestCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *achTestCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *achTestCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

func TestAchievement_GrantStructuredReward_ExpCase5(t *testing.T) {
	char := &domainchar.Character{ID: 7, Name: "Hero", Level: 10, Experience: 100}
	repo := &achTestCharRepo{char: char}
	charSvc := appchar.NewService(repo, zap.NewNop())
	h := NewHandler(nil, nil, nil, zap.NewNop())
	h.SetCharacterService(charSvc)

	rt := 5
	rq := 50000
	tpl := &models.AchievementTemplate{ID: 6066, RewardType: &rt, RewardQty: &rq}
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "7"}

	h.grantStructuredReward(ctx, 7, tpl)
	if repo.char.Experience <= 100 && repo.char.Level <= 10 {
		t.Fatalf("expected GainExperience to advance experience/level, got lvl=%d exp=%d", repo.char.Level, repo.char.Experience)
	}
}
