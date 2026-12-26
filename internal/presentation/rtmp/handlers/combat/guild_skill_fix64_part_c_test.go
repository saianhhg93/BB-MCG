// FIX_64 Part C handler tests: addGuildSkill and improveGuildSkill return true/false,
// push onSkillUpdate/onMWeaponSkillUpdate/onUPP (with guildContrib/donateContrib)/onInitViewProp,
// and emit Vietnamese message via "a" on rejection.
package combat

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type stubGuildSkillProv struct {
	gCtx  *appskill.GuildSkillContext
	chars *memrepo.Characters
}

func (p stubGuildSkillProv) GetCharacterGuildSkillContext(context.Context, int64) (*appskill.GuildSkillContext, error) {
	return p.gCtx, nil
}

func (p stubGuildSkillProv) SpendMemberContribution(ctx context.Context, charID int64, amount int64) (int64, int64, *domainchar.Character, error) {
	c, _ := p.chars.FindByID(ctx, charID)
	nSpent := amount
	dSpent := int64(0)
	if int64(c.GuildContrib) < amount {
		nSpent = int64(c.GuildContrib)
		dSpent = amount - nSpent
	}
	c.GuildContrib -= int(nSpent)
	c.DonateContrib -= int(dSpent)
	_ = p.chars.Update(ctx, c)
	return nSpent, dSpent, c, nil
}

func (p stubGuildSkillProv) RefundMemberContribution(ctx context.Context, charID int64, n, d int64) error {
	c, _ := p.chars.FindByID(ctx, charID)
	c.GuildContrib += int(n)
	c.DonateContrib += int(d)
	return p.chars.Update(ctx, c)
}

func TestFIX64C_AddAndImproveGuildSkillRPCs(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"req_level":1,"cost_guild_contrib":17280,"exp_skill":0,"price":0}`,
			`{"id":3940,"name":"Cự Man Lực","code_name":"SKILL700101","level":2,"use_env":4,"req_level":1,"cost_guild_contrib":22431,"exp_skill":302741,"price":367815}`,
			`{"id":5246,"name":"Nấu Ăn","code_name":"SKILL534701","level":1,"use_env":4,"req_level":50,"cost_guild_contrib":80000,"exp_skill":0,"price":0}`,
		},
	})
	char := &domainchar.Character{ID: 7, Name: "TieuBao", Level: 120, GuildContrib: 50000, Experience: 1000000, Money: 1000000}
	chars := memrepo.NewCharacters(char)
	skillsRepo := memrepo.NewSkills(7)
	skillSvc := appskill.NewService(skillsRepo, zap.NewNop())
	skillSvc.SetGameDataManager(gd)
	skillSvc.SetCharacterRepository(chars)
	skillSvc.SetGuildSkillProvider(stubGuildSkillProv{
		gCtx:  &appskill.GuildSkillContext{GuildID: 1, GuildLevel: 2, DevelopedIDs: map[int]int{3935: 1, 3940: 2}},
		chars: chars,
	})
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	h := &Handler{
		skillService: skillSvc,
		charService:  appchar.NewService(chars, zap.NewNop()),
		itemService:  itemSvc,
		logger:       zap.NewNop(),
	}

	tr := &fix54CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("7")
	ctx := &rtmp.RPCContext{Context: context.Background(), CharacterID: "7", Connection: conn}

	resLocked, err := h.AddGuildSkill(ctx, []interface{}{float64(5246)})
	if err != nil || resLocked != false || !tr.hasMethod("a") {
		t.Fatalf("locked addGuildSkill got %v err=%v calls=%+v", resLocked, err, tr.calls)
	}

	tr.calls = nil
	resAdd, err := h.AddGuildSkill(ctx, []interface{}{float64(3935)})
	if err != nil || resAdd != true {
		t.Fatalf("addGuildSkill 3935 got %v err=%v", resAdd, err)
	}
	for _, m := range []string{"onSkillUpdate", "onMWeaponSkillUpdate", "onUPP", "onInitViewProp"} {
		if !tr.hasMethod(m) {
			t.Fatalf("missing callback %s after addGuildSkill: %+v", m, tr.calls)
		}
	}

	tr.calls = nil
	resImp, err := h.ImproveGuildSkill(ctx, []interface{}{float64(3940)})
	if err != nil || resImp != true {
		t.Fatalf("improveGuildSkill 3940 got %v err=%v", resImp, err)
	}
	gotContrib := false
	for _, c := range tr.calls {
		if c.method == "onUPP" {
			if m, ok := c.args[0].(map[string]interface{}); ok && m["guildContrib"] == 50000-17280-22431 {
				gotContrib = true
			}
		}
	}
	if !gotContrib {
		t.Fatalf("onUPP missing updated guildContrib, calls=%+v", tr.calls)
	}
	_ = domainskill.CharacterSkill{}
}
