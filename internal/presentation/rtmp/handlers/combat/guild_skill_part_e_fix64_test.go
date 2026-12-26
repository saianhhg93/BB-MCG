// FIX_64(E) handler tests: Pet Nhanh Nhen emits onRefreshPetProp with updated finalSpeed,
// Suc Luc Tran Tre sets absolute max_vigor = 100 + bonus without changing vigor and pushes maxVigor in onUPP.
package combat

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appguildpassive "mcgame-server/internal/application/guildpassive"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type partEHandlerPetRepo struct {
	domainpet.Repository
	pets []*domainpet.Pet
}

func (r *partEHandlerPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	var out []*domainpet.Pet
	for _, p := range r.pets {
		if p.CharacterID == charID {
			out = append(out, p)
		}
	}
	return out, nil
}

func TestFIX64E_RPCMaxVigorAndPetSpeedRefresh(t *testing.T) {
	ctxBg := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_CREATURE": {
			`{"id":608,"name":"Chim Ưng Cổ","use_lv":50,"life":1000,"mp":200,"speed":100,"phy_att":100,"mag_att":50,"phy_def":50,"mag_def":50}`,
		},
		"TBL_SKILL": {
			`{"id":5338,"name":"Sức Lực Tràn Trề","code_name":"SKILL536001","level":1,"use_env":4,"req_level":45,"buff_id":1905,"cost_guild_contrib":1000,"exp_skill":0,"price":0}`,
			`{"id":5333,"name":"Sức Lực Tràn Trề","code_name":"SKILL536001","level":6,"use_env":4,"req_level":110,"buff_id":1900,"cost_guild_contrib":1000,"exp_skill":0,"price":0}`,
			`{"id":5187,"name":"Pet Nhanh Nhẹn","code_name":"SKILL530601","level":1,"use_env":4,"req_level":45,"buff_id":1769,"cost_guild_contrib":1000,"exp_skill":0,"price":0}`,
		},
		"TBL_BUFF": {
			`{"id":1905,"prop1":40,"prop_num1":40,"percent_flag":0}`,
			`{"id":1900,"prop1":40,"prop_num1":240,"percent_flag":0}`,
			`{"id":1769,"prop1":0,"prop_num1":0,"percent_flag":0}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", Level: 120, Vigor: 60, MaxVigor: 100, GuildContrib: 50000}
	chars := memrepo.NewCharacters(ch)
	skillsRepo := memrepo.NewSkills(1)
	skillSvc := appskill.NewService(skillsRepo, zap.NewNop())
	skillSvc.SetGameDataManager(gd)
	skillSvc.SetCharacterRepository(chars)
	skillSvc.SetGuildSkillProvider(stubGuildSkillProv{
		gCtx:  &appskill.GuildSkillContext{GuildID: 1, GuildLevel: 6, DevelopedIDs: map[int]int{5338: 1, 5333: 6, 5187: 1}},
		chars: chars,
	})
	guildPassiveSvc := appguildpassive.NewService(skillSvc, gd, zap.NewNop())

	p := &domainpet.Pet{
		ID:          101,
		CharacterID: 1,
		TemplateID:  608,
		Name:        "Chim",
		Level:       50,
		IsFollowing: true,
		Life:        1000,
		CurrentHP:   1000,
		AptAgility:  1000,
		GrowRate:    1.0,
	}
	petRepo := &partEHandlerPetRepo{pets: []*domainpet.Pet{p}}
	petSvc := apppet.NewService(petRepo, zap.NewNop())
	petSvc.SetGameDataManager(gd)
	petSvc.SetGuildBonusProvider(guildPassiveSvc)

	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	h := &Handler{
		skillService: skillSvc,
		charService:  appchar.NewService(chars, zap.NewNop()),
		itemService:  itemSvc,
		petService:   petSvc,
		logger:       zap.NewNop(),
	}

	tr := &fix54CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("1")
	ctx := &rtmp.RPCContext{Context: ctxBg, CharacterID: "1", Connection: conn}

	if res, err := h.AddGuildSkill(ctx, []interface{}{float64(5338)}); err != nil || res != true {
		t.Fatalf("AddGuildSkill 5338 got %v err=%v", res, err)
	}
	after, _ := chars.FindByID(ctxBg, 1)
	if after.MaxVigor != 140 || after.Vigor != 60 {
		t.Fatalf("after 5338: vigor=%d maxVigor=%d, want 60/140", after.Vigor, after.MaxVigor)
	}
	foundMaxVigor := false
	for _, c := range tr.calls {
		if c.method == "onUPP" {
			if m, ok := c.args[0].(map[string]interface{}); ok && m["maxVigor"] == 140 {
				foundMaxVigor = true
			}
		}
	}
	if !foundMaxVigor {
		t.Fatalf("expected onUPP maxVigor=140, calls=%+v", tr.calls)
	}

	tr.calls = nil
	if res, err := h.AddGuildSkill(ctx, []interface{}{float64(5187)}); err != nil || res != true {
		t.Fatalf("AddGuildSkill 5187 got %v err=%v", res, err)
	}
	if !tr.hasMethod("onRefreshPetProp") {
		t.Fatalf("expected onRefreshPetProp after learning Pet Nhanh Nhen, calls=%+v", tr.calls)
	}
}
