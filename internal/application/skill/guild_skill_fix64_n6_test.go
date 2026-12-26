// FIX_64 N6 tests: guild skill re-checks EXP/silver after contribution spend and refunds additively.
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

type n6MutatingGuildProv struct {
	*partCGuildSkillProvider
	onSpend func()
}

func (p *n6MutatingGuildProv) SpendMemberContribution(ctx context.Context, charID int64, amount int64) (int64, int64, *domainchar.Character, error) {
	n, d, c, err := p.partCGuildSkillProvider.SpendMemberContribution(ctx, charID, amount)
	if err == nil && p.onSpend != nil {
		p.onSpend()
	}
	return n, d, c, err
}

func TestFIX64N6_RechecksExpAfterContribSpend(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"req_level":1,"cost_guild_contrib":1000,"exp_skill":500,"price":200}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Level: 50, Experience: 1000, MoneyBind: 500, GuildContrib: 2000}
	chars := memrepo.NewCharacters(ch)
	skills := memrepo.NewSkills(1)
	baseProv := newN5ContribProv(chars, map[int]int{3935: 1})
	prov := &n6MutatingGuildProv{
		partCGuildSkillProvider: baseProv,
		onSpend: func() {
			live, _ := chars.FindByID(ctx, 1)
			live.Experience = 100
			_ = chars.Update(ctx, live)
		},
	}

	svc := NewService(skills, zap.NewNop())
	svc.SetCharacterRepository(chars)
	svc.SetGameDataManager(gd)
	svc.SetGuildSkillProvider(prov)

	if _, err := svc.AddGuildSkill(ctx, 1, 3935); !errors.Is(err, ErrGuildSkillInsufficientExp) {
		t.Fatalf("got err=%v, want ErrGuildSkillInsufficientExp", err)
	}
	after, _ := chars.FindByID(ctx, 1)
	if after.GuildContrib != 2000 || after.Experience != 100 || after.MoneyBind != 500 {
		t.Fatalf("after state = contrib:%d exp:%d money:%d, want 2000/100/500", after.GuildContrib, after.Experience, after.MoneyBind)
	}
}

func TestFIX64N6_AdditiveRefundPreservesConcurrentGain(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"req_level":1,"cost_guild_contrib":1000,"exp_skill":500,"price":200}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Level: 50, Experience: 1000, MoneyBind: 100, Money: 400, GuildContrib: 2000}
	baseChars := memrepo.NewCharacters(ch)
	chars := &n5CharRepo{Characters: baseChars}
	chars.onUpdate = func(c *domainchar.Character) {
		if c.Experience == 500 {
			live, _ := baseChars.FindByID(ctx, 1)
			live.Experience += 777
			live.Money += 333
			_ = baseChars.Update(ctx, live)
		}
	}
	skills := &failingCreateSkillRepo{Skills: memrepo.NewSkills(1), err: errors.New("db write fail")}
	prov := newN5ContribProv(baseChars, map[int]int{3935: 1})

	svc := NewService(skills, zap.NewNop())
	svc.SetCharacterRepository(chars)
	svc.SetGameDataManager(gd)
	svc.SetGuildSkillProvider(prov)

	if _, err := svc.AddGuildSkill(ctx, 1, 3935); err == nil {
		t.Fatal("expected error when skillRepo.Create fails")
	}
	after, _ := baseChars.FindByID(ctx, 1)
	if after.GuildContrib != 2000 || after.Experience != 1777 || after.MoneyBind != 100 || after.Money != 733 {
		t.Fatalf("after = contrib:%d exp:%d bind:%d money:%d, want 2000/1777/100/733",
			after.GuildContrib, after.Experience, after.MoneyBind, after.Money)
	}
}

type failingCreateSkillRepo struct {
	*memrepo.Skills
	err error
}

func (r *failingCreateSkillRepo) Create(context.Context, *domainskill.CharacterSkill) error {
	return r.err
}
