// FIX_39 unit tests for character skill upgrading across classes (including Tong Su Knight Lv158).
package skill

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func buildFix39SkillGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	records := make([]json.RawMessage, 0, 20)
	for lvl := 1; lvl <= 10; lvl++ {
		reqCL := (lvl - 1) / 2
		if reqCL > 5 {
			reqCL = 5
		}
		b1, _ := json.Marshal(map[string]interface{}{
			"id":        2214 + lvl,
			"name":      "Bai Son Dao Hai",
			"code_name": "SKILL116001",
			"level":     lvl,
			"req_level": lvl * 5,
			"req_class": "|6|",
			"req_c_l":   reqCL,
			"exp_skill": lvl * 1000,
			"price":     lvl * 500,
			"gold":      -1,
			"kind":      1,
		})
		b2, _ := json.Marshal(map[string]interface{}{
			"id":        1100 + lvl,
			"name":      "Chien Binh Kiem",
			"code_name": "SKILL111001",
			"level":     lvl,
			"req_level": lvl * 5,
			"req_class": "|1|",
			"req_c_l":   reqCL,
			"exp_skill": lvl * 1000,
			"price":     lvl * 500,
			"gold":      -1,
			"kind":      1,
		})
		records = append(records, b1, b2)
	}
	if err := mgr.GetCache().LoadTable(models.TableSkill, records); err != nil {
		t.Fatalf("LoadTable(TableSkill) failed: %v", err)
	}
	return mgr
}

type fix39CharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *fix39CharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	c, ok := r.chars[id]
	if !ok {
		return nil, pkgerrors.ErrNotFound
	}
	return c, nil
}

func (r *fix39CharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.chars[c.ID] = c
	return nil
}

func TestFix39_UpgradeSkill_TongSuKnightLv158AndWarrior_Lv1ToLv10(t *testing.T) {
	mgr := buildFix39SkillGameData(t)
	cases := []struct {
		name      string
		charID    int64
		classID   int
		baseSkill int
	}{
		{name: "TongSu_HiepSi_Lv158", charID: 101, classID: 6, baseSkill: 2214},
		{name: "TongSu_ChienBinh_Lv158", charID: 102, classID: 1, baseSkill: 1100},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			skillRepo := newLifeSkillTestRepo()
			char := &domainchar.Character{
				ID:         tc.charID,
				ClassID:    tc.classID,
				ClassRank:  5,
				Level:      158,
				Experience: 500000,
				MoneyBind:  200000,
				Money:      100000,
			}
			charRepo := &fix39CharRepo{chars: map[int64]*domainchar.Character{tc.charID: char}}
			svc := NewService(skillRepo, zap.NewNop())
			svc.SetCharacterRepository(charRepo)
			svc.SetGameDataManager(mgr)

			seed := domainskill.NewCharacterSkill(tc.charID, tc.baseSkill+1)
			seed.Level = 1
			if err := skillRepo.Create(context.Background(), seed); err != nil {
				t.Fatalf("seed skill failed: %v", err)
			}

			expectedExp := int64(500000)
			expectedMoneyBind := int64(200000)
			for lvl := 2; lvl <= 10; lvl++ {
				got, err := svc.UpgradeSkill(context.Background(), tc.charID, tc.baseSkill+lvl)
				if err != nil {
					t.Fatalf("UpgradeSkill lv%d failed: %v", lvl, err)
				}
				if got.Level != lvl || got.SkillID != tc.baseSkill+lvl {
					t.Fatalf("lv%d: got skillID=%d level=%d", lvl, got.SkillID, got.Level)
				}
				expectedExp -= int64(lvl * 1000)
				expectedMoneyBind -= int64(lvl * 500)
			}
			if char.Experience != expectedExp {
				t.Fatalf("Experience = %d, want %d", char.Experience, expectedExp)
			}
			if char.MoneyBind != expectedMoneyBind {
				t.Fatalf("MoneyBind = %d, want %d", char.MoneyBind, expectedMoneyBind)
			}
			reloaded, err := skillRepo.FindByCharacterID(context.Background(), tc.charID)
			if err != nil || len(reloaded) != 1 || reloaded[0].Level != 10 {
				t.Fatalf("reloaded skills = %+v (err=%v), want 1 skill at lv10", reloaded, err)
			}
		})
	}
}

func TestFix39_UpgradeSkill_RejectsInsufficientFunds(t *testing.T) {
	mgr := buildFix39SkillGameData(t)
	skillRepo := newLifeSkillTestRepo()
	char := &domainchar.Character{
		ID:         103,
		ClassID:    6,
		ClassRank:  5,
		Level:      158,
		Experience: 100,
		MoneyBind:  0,
		Money:      0,
	}
	seed := domainskill.NewCharacterSkill(103, 2215)
	seed.Level = 1
	if err := skillRepo.Create(context.Background(), seed); err != nil {
		t.Fatal(err)
	}
	charRepo := &fix39CharRepo{chars: map[int64]*domainchar.Character{103: char}}
	svc := NewService(skillRepo, zap.NewNop())
	svc.SetCharacterRepository(charRepo)
	svc.SetGameDataManager(mgr)

	if _, err := svc.UpgradeSkill(context.Background(), 103, 2216); !pkgerrors.Is(err, pkgerrors.ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v (%s)", err, fmt.Sprintf("%T", err))
	}
}
