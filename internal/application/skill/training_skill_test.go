// FIX_107: first learning of training skills, and upgrades that may neither skip a level nor create an unknown skill.
package skill

import (
	"context"
	"encoding/json"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func trainingService(t *testing.T, char *domainchar.Character, owned ...*domainskill.CharacterSkill) (*Service, *lifeSkillTestRepo) {
	t.Helper()
	manager := gamedata.NewManager(nil, zap.NewNop())
	var rows []json.RawMessage
	add := func(id, level, env int, code string) {
		rows = append(rows, lifeSkillRawJSON(t, map[string]interface{}{
			"id": id, "name": code, "type": 11, "kind": 2, "use_env": env, "level": level, "req_level": 45, "req_class": "|1|",
			"price": 1000 * level, "exp_skill": 5000 * level, "code_name": code}))
	}
	add(3857, 1, 3, "train")
	add(3873, 2, 3, "train")
	add(3874, 3, 3, "train")
	add(900, 1, 0, "book")
	add(901, 2, 0, "book")
	if err := manager.GetCache().LoadTable(models.TableSkill, rows); err != nil {
		t.Fatal(err)
	}
	repo := newLifeSkillTestRepo(owned...)
	svc := NewService(repo, zap.NewNop())
	svc.SetCharacterRepository(&lifeSkillTestCharacterRepo{char: char})
	svc.SetGameDataManager(manager)
	return svc, repo
}

func trainee() *domainchar.Character {
	return &domainchar.Character{ID: 1, ClassID: 1, ClassRank: 1, Level: 60, Experience: 50000, MoneyBind: 10000}
}

func TestLearnTrainingSkillPaysOnce(t *testing.T) {
	char := trainee()
	svc, repo := trainingService(t, char)
	for i := 0; i < 2; i++ {
		if sk, err := svc.LearnTrainingSkill(context.Background(), 1, 3857); err != nil || sk.SkillID != 3857 {
			t.Fatalf("learn %d: %+v %v", i, sk, err)
		}
	}
	if char.MoneyBind != 9000 || char.Experience != 45000 || len(repo.skills) != 1 {
		t.Fatalf("money=%d exp=%d skills=%d", char.MoneyBind, char.Experience, len(repo.skills))
	}
}

func TestLearnTrainingSkillRefusals(t *testing.T) {
	poor := trainee()
	poor.Experience = 10
	low := trainee()
	low.Level = 10
	for name, c := range map[string]struct {
		char *domainchar.Character
		id   int
		want error
	}{
		"higher level": {trainee(), 3873, pkgerrors.ErrInvalidInput},
		"book skill":   {trainee(), 900, pkgerrors.ErrInvalidInput},
		"poor":         {poor, 3857, pkgerrors.ErrInsufficientFunds},
		"low level":    {low, 3857, pkgerrors.ErrInsufficientLevel},
	} {
		svc, repo := trainingService(t, c.char)
		if _, err := svc.LearnTrainingSkill(context.Background(), 1, c.id); !pkgerrors.Is(err, c.want) {
			t.Fatalf("%s: got %v, want %v", name, err, c.want)
		}
		if len(repo.skills) != 0 || c.char.MoneyBind != 10000 {
			t.Fatalf("%s: something changed", name)
		}
	}
}

func TestUpgradeSkillNeedsThePreviousLevel(t *testing.T) {
	char := trainee()
	svc, repo := trainingService(t, char, &domainskill.CharacterSkill{ID: 5, CharacterID: 1, SkillID: 3857, Level: 1})
	for _, id := range []int{3874, 900, 901} {
		if _, err := svc.UpgradeSkill(context.Background(), 1, id); !pkgerrors.Is(err, pkgerrors.ErrInvalidInput) {
			t.Fatalf("skill %d: got %v, want refusal", id, err)
		}
	}
	if char.MoneyBind != 10000 || len(repo.skills) != 1 {
		t.Fatal("a refused upgrade changed something")
	}
	for _, id := range []int{3873, 3874} {
		if sk, err := svc.UpgradeSkill(context.Background(), 1, id); err != nil || sk.SkillID != id {
			t.Fatalf("upgrade %d: %+v %v", id, sk, err)
		}
	}
}
