// FIX_64 N5 tests: life skill upgrade refunds contribution, EXP, silver, and gold on persistence failures.
package skill

import (
	"context"
	"errors"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type n5CharRepo struct {
	*memrepo.Characters
	updateErr error
	onUpdate  func(*domainchar.Character)
}

func (r *n5CharRepo) Update(ctx context.Context, c *domainchar.Character) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	err := r.Characters.Update(ctx, c)
	if r.onUpdate != nil {
		r.onUpdate(c)
	}
	return err
}

type n5SkillRepo struct {
	*memrepo.Skills
	updateErr error
}

func (r *n5SkillRepo) Update(ctx context.Context, sk *domainskill.CharacterSkill) error {
	if r.updateErr != nil {
		return r.updateErr
	}
	return r.Skills.Update(ctx, sk)
}

func newN5ContribProv(chars *memrepo.Characters, developed map[int]int) *partCGuildSkillProvider {
	return &partCGuildSkillProvider{
		ctx:   &GuildSkillContext{GuildID: 1, GuildLevel: 1, DevelopedIDs: developed},
		chars: chars,
	}
}

func TestFIX64N5_LifeSkillUpgradeSkillRepoFailureRefundsAll(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":6001,"name":"Nấu Ăn","code_name":"LIFE_COOK","level":1,"type":17,"use_env":1,"req_level":1}`,
			`{"id":6002,"name":"Nấu Ăn","code_name":"LIFE_COOK","level":2,"type":17,"use_env":1,"req_level":1,"dex_skill":10,"exp_skill":1000,"price":500,"gold":5,"cost_guild_contrib":300}`,
		},
	})
	ch := &domainchar.Character{
		ID:            1,
		Level:         50,
		CookDex:       20,
		Experience:    2000,
		MoneyBind:     200,
		Money:         1000,
		Gold:          10,
		GuildContrib:  100,
		DonateContrib: 400,
	}
	baseChars := memrepo.NewCharacters(ch)
	chars := &n5CharRepo{Characters: baseChars}
	chars.onUpdate = func(c *domainchar.Character) {
		if c.Experience == 1000 {
			live, _ := baseChars.FindByID(ctx, 1)
			live.Experience += 250
			_ = baseChars.Update(ctx, live)
		}
	}
	skills := &n5SkillRepo{
		Skills:    memrepo.NewSkills(1),
		updateErr: errors.New("skill write failed"),
	}
	existing := domainskill.NewCharacterSkill(1, 6001)
	existing.Level = 1
	if err := skills.Create(ctx, existing); err != nil {
		t.Fatalf("seed skill: %v", err)
	}

	contribProv := newN5ContribProv(baseChars, nil)
	contribProv.memberNormal = 100
	contribProv.memberDonate = 400
	svc := NewService(skills, zap.NewNop())
	svc.SetCharacterRepository(chars)
	svc.SetGameDataManager(gd)
	svc.SetGuildContributionSync(contribProv)

	_, _, _, err := svc.upgradeLifeSkill(ctx, 1, 6002)
	if err == nil {
		t.Fatal("expected error when skillRepo.Update fails")
	}
	after, _ := baseChars.FindByID(ctx, 1)
	if after.GuildContrib != 100 || after.DonateContrib != 400 {
		t.Fatalf("contrib = %d/%d, want refunded 100/400", after.GuildContrib, after.DonateContrib)
	}
	if after.Experience != 2250 {
		t.Fatalf("experience = %d, want 2250 (additive refund preserving +250)", after.Experience)
	}
	if after.MoneyBind != 200 || after.Money != 1000 || after.Gold != 10 {
		t.Fatalf("wallets = bind:%d money:%d gold:%d, want 200/1000/10", after.MoneyBind, after.Money, after.Gold)
	}
	if existing.SkillID != 6001 || existing.Level != 1 {
		t.Fatalf("in-memory skillEntry mutated on failure: %+v", existing)
	}
}

func TestFIX64N5_LifeSkillUpgradeCharRepoFailureRefundsContrib(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":6001,"name":"Nấu Ăn","code_name":"LIFE_COOK","level":1,"type":17,"use_env":1,"req_level":1}`,
			`{"id":6002,"name":"Nấu Ăn","code_name":"LIFE_COOK","level":2,"type":17,"use_env":1,"req_level":1,"exp_skill":1000,"price":500,"cost_guild_contrib":300}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Level: 50, Experience: 2000, MoneyBind: 600, GuildContrib: 500}
	baseChars := memrepo.NewCharacters(ch)
	chars := &n5CharRepo{Characters: baseChars, updateErr: errors.New("char write failed")}
	skills := memrepo.NewSkills(1)
	existing := domainskill.NewCharacterSkill(1, 6001)
	existing.Level = 1
	_ = skills.Create(ctx, existing)

	contribProv := newN5ContribProv(baseChars, nil)
	contribProv.memberNormal = 500
	svc := NewService(skills, zap.NewNop())
	svc.SetCharacterRepository(chars)
	svc.SetGameDataManager(gd)
	svc.SetGuildContributionSync(contribProv)

	_, _, _, err := svc.upgradeLifeSkill(ctx, 1, 6002)
	if err == nil {
		t.Fatal("expected error when charRepo.Update fails")
	}
	if contribProv.memberNormal != 500 || contribProv.memberDonate != 0 {
		t.Fatalf("member contrib = %d/%d, want refunded 500/0", contribProv.memberNormal, contribProv.memberDonate)
	}
}
