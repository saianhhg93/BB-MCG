// FIX_64 Part C tests: all addGuildSkill/improveGuildSkill rejections deduct nothing,
// G3 blocks LearnSkill/UpgradeSkill for all 130 use_env=4 IDs, upgrade replaces row in place,
// int64 EXP (5,107,360,307) works, write error refunds everything including dual-store contrib,
// and concurrent calls deduct strictly once.
package skill

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/testsupport/memrepo"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

type partCSkillRepo struct {
	domainskill.Repository
	mu        sync.Mutex
	skills    []*domainskill.CharacterSkill
	nextID    int64
	createErr error
	updateErr error
}

func (r *partCSkillRepo) FindByID(_ context.Context, id int64) (*domainskill.CharacterSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.skills {
		if s.ID == id {
			cp := *s
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *partCSkillRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainskill.CharacterSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*domainskill.CharacterSkill
	for _, s := range r.skills {
		if s.CharacterID == charID {
			cp := *s
			out = append(out, &cp)
		}
	}
	return out, nil
}

func (r *partCSkillRepo) FindByCharacterAndSkill(_ context.Context, charID int64, skillID int) (*domainskill.CharacterSkill, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, s := range r.skills {
		if s.CharacterID == charID && s.SkillID == skillID {
			cp := *s
			return &cp, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}

func (r *partCSkillRepo) FindBySlot(_ context.Context, charID int64, slot int) (*domainskill.CharacterSkill, error) {
	return nil, pkgerrors.ErrNotFound
}

func (r *partCSkillRepo) Create(_ context.Context, s *domainskill.CharacterSkill) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.createErr != nil {
		return r.createErr
	}
	r.nextID++
	s.ID = r.nextID
	cp := *s
	r.skills = append(r.skills, &cp)
	return nil
}

func (r *partCSkillRepo) Update(_ context.Context, s *domainskill.CharacterSkill) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.updateErr != nil {
		return r.updateErr
	}
	for i, existing := range r.skills {
		if existing.ID == s.ID {
			cp := *s
			r.skills[i] = &cp
			return nil
		}
	}
	return pkgerrors.ErrNotFound
}

func (r *partCSkillRepo) Delete(context.Context, int64) error { return nil }
func (r *partCSkillRepo) UpdateCooldown(context.Context, int64, *string) error {
	return nil
}
func (r *partCSkillRepo) HasSkill(_ context.Context, charID int64, skillID int) (bool, error) {
	_, err := r.FindByCharacterAndSkill(context.Background(), charID, skillID)
	return err == nil, nil
}

type partCGuildSkillProvider struct {
	mu           sync.Mutex
	ctx          *GuildSkillContext
	chars        *memrepo.Characters
	memberNormal int64
	memberDonate int64
	memberTotal  int64
}

func (p *partCGuildSkillProvider) GetCharacterGuildSkillContext(_ context.Context, _ int64) (*GuildSkillContext, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.ctx == nil {
		return nil, nil
	}
	cp := *p.ctx
	cp.DevelopedIDs = map[int]int{}
	for k, v := range p.ctx.DevelopedIDs {
		cp.DevelopedIDs[k] = v
	}
	return &cp, nil
}

func (p *partCGuildSkillProvider) SpendMemberContribution(_ context.Context, charID int64, amount int64) (int64, int64, *domainchar.Character, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, _ := p.chars.FindByID(context.Background(), charID)
	if int64(c.GuildContrib)+int64(c.DonateContrib) < amount {
		return 0, 0, nil, ErrGuildSkillInsufficientContrib
	}
	nSpent := amount
	dSpent := int64(0)
	if int64(c.GuildContrib) < amount {
		nSpent = int64(c.GuildContrib)
		dSpent = amount - nSpent
	}
	c.GuildContrib -= int(nSpent)
	c.DonateContrib -= int(dSpent)
	p.memberNormal -= nSpent
	p.memberDonate -= dSpent
	_ = p.chars.Update(context.Background(), c)
	return nSpent, dSpent, c, nil
}

func (p *partCGuildSkillProvider) RefundMemberContribution(_ context.Context, charID int64, normalAmount, donateAmount int64) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	c, _ := p.chars.FindByID(context.Background(), charID)
	c.GuildContrib += int(normalAmount)
	c.DonateContrib += int(donateAmount)
	p.memberNormal += normalAmount
	p.memberDonate += donateAmount
	_ = p.chars.Update(context.Background(), c)
	return nil
}

func TestFIX64C_BlockG3All130GuildSkillIDs(t *testing.T) {
	allIDs := []int{
		3935, 3940, 3941, 3942, 3943, 3944, 3945, 3946, 3947, 3948,
		3936, 3950, 3951, 3952, 3953, 3954, 3955, 3956, 3957, 3958,
		3937, 3959, 3960, 3961, 3962, 3963, 3964, 3965, 3966, 3967,
		3939, 3968, 3969, 3970, 3971, 3972, 3973, 3974, 3975, 3976,
		5187, 5188, 5189, 5190, 5191, 5192, 5193, 5194, 5195, 5196,
		5246, 5247, 5248, 5249, 5250, 5251, 5252, 5253, 5254, 5255,
		5256, 5257, 5258, 5259, 5260, 5261, 5262, 5263, 5264, 5265,
		5266, 5267, 5268, 5269, 5270, 5271, 5272, 5273, 5274, 5275,
		5276, 5277, 5278, 5279, 5280, 5281, 5282, 5283, 5284, 5285,
		5298, 5297, 5296, 5295, 5294, 5293, 5292, 5291, 5290, 5289,
		5318, 5317, 5316, 5315, 5314, 5313, 5312, 5311, 5310, 5309,
		5328, 5327, 5326, 5325, 5324, 5323, 5322, 5321, 5320, 5319,
		5338, 5337, 5336, 5335, 5334, 5333, 5332, 5331, 5330, 5329,
	}
	if len(allIDs) != 130 {
		t.Fatalf("expected 130 guild skill IDs, got %d", len(allIDs))
	}
	rows := make([]string, 0, len(allIDs)+1)
	for _, id := range allIDs {
		rows = append(rows, fmt.Sprintf(`{"id":%d,"name":"G%d","code_name":"FAM%d","level":1,"use_env":4,"req_level":1}`, id, id, id))
	}
	rows = append(rows, `{"id":1001,"name":"Normal","code_name":"NORMAL1","level":1,"use_env":1,"req_level":1}`)
	gd := memrepo.GameData(t, map[string][]string{"TBL_SKILL": rows})
	chars := memrepo.NewCharacters(&domainchar.Character{ID: 1, Level: 150, ClassID: 1})
	repo := &partCSkillRepo{}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(chars)

	for _, id := range allIDs {
		if _, err := svc.LearnSkill(context.Background(), 1, id); !errors.Is(err, pkgerrors.ErrInvalidInput) {
			t.Fatalf("LearnSkill(%d) err=%v, want ErrInvalidInput", id, err)
		}
		if _, err := svc.UpgradeSkill(context.Background(), 1, id); !errors.Is(err, pkgerrors.ErrInvalidInput) {
			t.Fatalf("UpgradeSkill(%d) err=%v, want ErrInvalidInput", id, err)
		}
	}
	if _, err := svc.LearnSkill(context.Background(), 1, 1001); err != nil {
		t.Fatalf("normal class skill must still work, err=%v", err)
	}
}

func TestFIX64C_LearnUpgradeInt64RollbackAndConcurrency(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"req_level":1,"cost_guild_contrib":17280,"exp_skill":0,"price":0}`,
			`{"id":3940,"name":"Cự Man Lực","code_name":"SKILL700101","level":2,"use_env":4,"req_level":1,"cost_guild_contrib":22431,"exp_skill":302741,"price":367815}`,
			`{"id":5191,"name":"Pet Nhanh Nhẹn","code_name":"SKILL530601","level":5,"use_env":4,"req_level":105,"cost_guild_contrib":1000,"exp_skill":0,"price":0}`,
			`{"id":5192,"name":"Pet Nhanh Nhẹn","code_name":"SKILL530601","level":6,"use_env":4,"req_level":110,"cost_guild_contrib":6265000,"exp_skill":5107360307,"price":326075000}`,
			`{"id":5246,"name":"Nấu Ăn","code_name":"SKILL534701","level":1,"use_env":4,"req_level":50,"cost_guild_contrib":80000,"exp_skill":0,"price":0}`,
		},
	})
	char := &domainchar.Character{
		ID: 1, Level: 120, GuildContrib: 20000, DonateContrib: 6300000,
		Experience: 6000000000, MoneyBind: 200000, Money: 400000000,
	}
	chars := memrepo.NewCharacters(char)
	repo := &partCSkillRepo{}
	prov := &partCGuildSkillProvider{
		ctx:          &GuildSkillContext{GuildID: 1, GuildLevel: 6, DevelopedIDs: map[int]int{3935: 1, 3940: 2, 5192: 6}},
		chars:        chars,
		memberNormal: 20000,
		memberDonate: 6300000,
		memberTotal:  6320000,
	}
	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(chars)
	svc.SetGuildSkillProvider(prov)

	if _, err := svc.AddGuildSkill(ctx, 1, 5246); !errors.Is(err, ErrGuildSkillLocked) {
		t.Fatalf("locked skill err=%v", err)
	}
	if _, err := svc.AddGuildSkill(ctx, 1, 3940); !errors.Is(err, ErrGuildSkillInvalidOrder) {
		t.Fatalf("addGuildSkill lv2 err=%v", err)
	}

	var wg sync.WaitGroup
	errs := make([]error, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			_, errs[idx] = svc.AddGuildSkill(ctx, 1, 3935)
		}(i)
	}
	wg.Wait()
	okCount := 0
	for _, e := range errs {
		if e == nil {
			okCount++
		}
	}
	if okCount != 1 {
		t.Fatalf("concurrent addGuildSkill okCount=%d errs=%v, want 1", okCount, errs)
	}

	if _, err := svc.ImproveGuildSkill(ctx, 1, 3940); err != nil {
		t.Fatalf("improveGuildSkill 3940 err=%v", err)
	}
	learned, _ := repo.FindByCharacterID(ctx, 1)
	if len(learned) != 1 || learned[0].SkillID != 3940 || learned[0].Level != 2 {
		t.Fatalf("upgrade must replace existing row, got %+v", learned)
	}

	repo.updateErr = errors.New("write failed")
	beforeChar, _ := chars.FindByID(ctx, 1)
	beforeNorm, beforeDon := prov.memberNormal, prov.memberDonate
	_ = repo.Create(ctx, &domainskill.CharacterSkill{CharacterID: 1, SkillID: 5191, Level: 5})
	if _, err := svc.ImproveGuildSkill(ctx, 1, 5192); err == nil {
		t.Fatalf("expected error on update failure")
	}
	afterChar, _ := chars.FindByID(ctx, 1)
	if afterChar.Experience != beforeChar.Experience || afterChar.MoneyBind != beforeChar.MoneyBind || afterChar.Money != beforeChar.Money {
		t.Fatalf("char resources not refunded: before=%+v after=%+v", beforeChar, afterChar)
	}
	if afterChar.GuildContrib != beforeChar.GuildContrib || afterChar.DonateContrib != beforeChar.DonateContrib || prov.memberNormal != beforeNorm || prov.memberDonate != beforeDon {
		t.Fatalf("contrib not refunded across both stores")
	}

	repo.updateErr = nil
	if _, err := svc.ImproveGuildSkill(ctx, 1, 5192); err != nil {
		t.Fatalf("int64 EXP improve 5192 err=%v", err)
	}
	finalChar, _ := chars.FindByID(ctx, 1)
	wantExp := beforeChar.Experience - 5107360307
	if finalChar.Experience != wantExp {
		t.Fatalf("int64 EXP = %d, want %d", finalChar.Experience, wantExp)
	}
	if prov.memberTotal != 6320000 {
		t.Fatalf("memberTotal must never decrease on spend/refund, got %d", prov.memberTotal)
	}
}

func TestFIX64C_EveryRejectionCaseDeductsNothing(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"req_level":50,"cost_guild_contrib":17280,"exp_skill":1000,"price":5000}`,
			`{"id":3940,"name":"Cự Man Lực","code_name":"SKILL700101","level":2,"use_env":4,"req_level":55,"cost_guild_contrib":22431,"exp_skill":302741,"price":367815}`,
			`{"id":3941,"name":"Cự Man Lực","code_name":"SKILL700101","level":3,"use_env":4,"req_level":60,"cost_guild_contrib":30000,"exp_skill":500000,"price":500000}`,
			`{"id":3945,"name":"Cự Man Lực","code_name":"SKILL700101NO","level":7,"use_env":4,"req_level":1,"cost_guild_contrib":1,"exp_skill":1,"price":1}`,
		},
	})
	setup := func(char *domainchar.Character, gCtx *GuildSkillContext, initial ...*domainskill.CharacterSkill) (*Service, *memrepo.Characters, *partCGuildSkillProvider) {
		chars := memrepo.NewCharacters(char)
		repo := &partCSkillRepo{skills: initial, nextID: int64(len(initial))}
		prov := &partCGuildSkillProvider{
			ctx:          gCtx,
			chars:        chars,
			memberNormal: int64(char.GuildContrib),
			memberDonate: int64(char.DonateContrib),
			memberTotal:  int64(char.GuildContrib + char.DonateContrib),
		}
		svc := NewService(repo, zap.NewNop())
		svc.SetGameDataManager(gd)
		svc.SetCharacterRepository(chars)
		svc.SetGuildSkillProvider(prov)
		return svc, chars, prov
	}
	assertUntouched := func(t *testing.T, chars *memrepo.Characters, prov *partCGuildSkillProvider, orig domainchar.Character) {
		t.Helper()
		c, _ := chars.FindByID(ctx, orig.ID)
		if c.Experience != orig.Experience || c.MoneyBind != orig.MoneyBind || c.Money != orig.Money ||
			c.GuildContrib != orig.GuildContrib || c.DonateContrib != orig.DonateContrib ||
			prov.memberNormal != int64(orig.GuildContrib) || prov.memberDonate != int64(orig.DonateContrib) {
			t.Fatalf("resources modified on rejected call: got=%+v orig=%+v", c, orig)
		}
	}

	baseChar := domainchar.Character{ID: 1, Level: 100, GuildContrib: 50000, DonateContrib: 50000, Experience: 1000000, MoneyBind: 500000, Money: 500000}
	cases := []struct {
		name    string
		char    domainchar.Character
		gCtx    *GuildSkillContext
		initial []*domainskill.CharacterSkill
		upgrade bool
		skillID int
		wantErr error
	}{
		{"not_in_guild", baseChar, nil, nil, false, 3935, ErrGuildSkillNotInGuild},
		{"not_developed", baseChar, &GuildSkillContext{GuildID: 1, GuildLevel: 2, DevelopedIDs: map[int]int{}}, nil, false, 3935, ErrGuildSkillNotDeveloped},
		{"guild_level_too_low", baseChar, &GuildSkillContext{GuildID: 1, GuildLevel: 1, DevelopedIDs: map[int]int{3935: 1, 3940: 2}}, []*domainskill.CharacterSkill{{ID: 1, CharacterID: 1, SkillID: 3935, Level: 1}}, true, 3940, ErrGuildSkillGuildLevelTooLow},
		{"char_level_too_low", domainchar.Character{ID: 1, Level: 40, GuildContrib: 50000, Experience: 1000000, Money: 500000}, &GuildSkillContext{GuildID: 1, GuildLevel: 2, DevelopedIDs: map[int]int{3935: 1}}, nil, false, 3935, pkgerrors.ErrInsufficientLevel},
		{"insufficient_contrib", domainchar.Character{ID: 1, Level: 100, GuildContrib: 100, Experience: 1000000, Money: 500000}, &GuildSkillContext{GuildID: 1, GuildLevel: 2, DevelopedIDs: map[int]int{3935: 1}}, nil, false, 3935, ErrGuildSkillInsufficientContrib},
		{"insufficient_exp", domainchar.Character{ID: 1, Level: 100, GuildContrib: 50000, Experience: 10, Money: 500000}, &GuildSkillContext{GuildID: 1, GuildLevel: 2, DevelopedIDs: map[int]int{3935: 1}}, nil, false, 3935, ErrGuildSkillInsufficientExp},
		{"insufficient_silver", domainchar.Character{ID: 1, Level: 100, GuildContrib: 50000, Experience: 1000000, MoneyBind: 10, Money: 10}, &GuildSkillContext{GuildID: 1, GuildLevel: 2, DevelopedIDs: map[int]int{3935: 1}}, nil, false, 3935, pkgerrors.ErrInsufficientFunds},
		{"no_suffix_lv7", baseChar, &GuildSkillContext{GuildID: 1, GuildLevel: 6, DevelopedIDs: map[int]int{3945: 7}}, nil, false, 3945, ErrGuildSkillInvalid},
		{"skip_0_to_2", baseChar, &GuildSkillContext{GuildID: 1, GuildLevel: 3, DevelopedIDs: map[int]int{3935: 1, 3940: 2, 3941: 3}}, nil, true, 3940, ErrGuildSkillInvalidOrder},
		{"skip_1_to_3", baseChar, &GuildSkillContext{GuildID: 1, GuildLevel: 3, DevelopedIDs: map[int]int{3935: 1, 3940: 2, 3941: 3}}, []*domainskill.CharacterSkill{{ID: 1, CharacterID: 1, SkillID: 3935, Level: 1}}, true, 3941, ErrGuildSkillInvalidOrder},
		{"repeat_1_to_1", baseChar, &GuildSkillContext{GuildID: 1, GuildLevel: 3, DevelopedIDs: map[int]int{3935: 1}}, []*domainskill.CharacterSkill{{ID: 1, CharacterID: 1, SkillID: 3935, Level: 1}}, true, 3935, ErrGuildSkillInvalidOrder},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			chCopy := tc.char
			svc, chars, prov := setup(&chCopy, tc.gCtx, tc.initial...)
			var err error
			if tc.upgrade {
				_, err = svc.ImproveGuildSkill(ctx, 1, tc.skillID)
			} else {
				_, err = svc.AddGuildSkill(ctx, 1, tc.skillID)
			}
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err=%v, want %v", err, tc.wantErr)
			}
			assertUntouched(t, chars, prov, tc.char)
		})
	}
}
