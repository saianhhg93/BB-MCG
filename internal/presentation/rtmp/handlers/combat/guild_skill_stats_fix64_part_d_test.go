// FIX_64(D) handler and battle integration tests: learning/upgrading guild stat skills pushes updated
// onInitViewProp immediately and flows into PvE and PvP combat Participant stats through AggregateEquipmentStats.
package combat

import (
	"context"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	appguildpassive "mcgame-server/internal/application/guildpassive"
	appitem "mcgame-server/internal/application/item"
	appskill "mcgame-server/internal/application/skill"
	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func lastInitViewAttack(t *testing.T, tr *fix54CaptureTransport) int {
	t.Helper()
	for i := len(tr.calls) - 1; i >= 0; i-- {
		if tr.calls[i].method != "onInitViewProp" || len(tr.calls[i].args) == 0 {
			continue
		}
		m, ok := tr.calls[i].args[0].(map[string]interface{})
		if !ok {
			continue
		}
		switch v := m["finalAttack"].(type) {
		case int:
			return v
		case int64:
			return int(v)
		case float64:
			return int(v)
		default:
			t.Fatalf("onInitViewProp finalAttack unexpected type %T (%v)", m["finalAttack"], m["finalAttack"])
		}
	}
	t.Fatalf("onInitViewProp callback not found in %+v", tr.calls)
	return 0
}

type partDMemBattleRepo struct {
	battles map[string]*domaincombat.Battle
}

func (r *partDMemBattleRepo) GetByID(id string) (*domaincombat.Battle, error) {
	return r.battles[id], nil
}
func (r *partDMemBattleRepo) GetByParticipant(string) (*domaincombat.Battle, error) {
	return nil, nil
}
func (r *partDMemBattleRepo) Store(b *domaincombat.Battle) error {
	if r.battles == nil {
		r.battles = map[string]*domaincombat.Battle{}
	}
	r.battles[b.ID] = b
	return nil
}
func (r *partDMemBattleRepo) Remove(id string) error {
	delete(r.battles, id)
	return nil
}
func (r *partDMemBattleRepo) GetAllActive() []*domaincombat.Battle {
	return nil
}

type noPetProvider struct{}

func (noPetProvider) GetActivePet(context.Context, int64) (*domainpet.Pet, error) { return nil, nil }
func (noPetProvider) EnrichPet(context.Context, *domainpet.Pet)                   {}

func TestFIX64D_RPCAndCombatParticipantsApplyGuildStatBonuses(t *testing.T) {
	ctxBg := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SKILL": {
			`{"id":3935,"name":"Cự Man Lực","code_name":"SKILL700101","level":1,"use_env":4,"req_level":1,"buff_id":1316,"cost_guild_contrib":17280,"exp_skill":0,"price":0}`,
			`{"id":3940,"name":"Cự Man Lực","code_name":"SKILL700101","level":2,"use_env":4,"req_level":1,"buff_id":1320,"cost_guild_contrib":22431,"exp_skill":302741,"price":367815}`,
		},
		"TBL_BUFF": {
			`{"id":1316,"prop1":4,"prop_num1":100,"percent_flag":0}`,
			`{"id":1320,"prop1":4,"prop_num1":150,"percent_flag":0}`,
		},
	})
	makeChar := func(id int64) *domainchar.Character {
		c := &domainchar.Character{
			ID: id, Name: "Hero", ClassID: 1, Level: 120,
			Strength: 50, Agility: 50, Stamina: 50, Intelligence: 50, Spirit: 50,
			GuildContrib: 50000, Experience: 1000000, Money: 1000000,
		}
		c.RecalculateStats()
		c.CurrentHP = c.MaxHP
		return c
	}
	c1 := makeChar(1)
	c2 := makeChar(2)
	basePhyAtt := c1.Attack
	chars := memrepo.NewCharacters(c1, c2)
	skillsRepo := memrepo.NewSkills(1)
	skillSvc := appskill.NewService(skillsRepo, zap.NewNop())
	skillSvc.SetGameDataManager(gd)
	skillSvc.SetCharacterRepository(chars)
	skillSvc.SetGuildSkillProvider(stubGuildSkillProv{
		gCtx:  &appskill.GuildSkillContext{GuildID: 1, GuildLevel: 2, DevelopedIDs: map[int]int{3935: 1, 3940: 2}},
		chars: chars,
	})
	itemSvc := appitem.NewService(memrepo.NewItems(), zap.NewNop())
	guildPassiveSvc := appguildpassive.NewService(skillSvc, gd, zap.NewNop())
	itemSvc.AddCharacterBonusProvider(guildPassiveSvc)

	h := &Handler{
		skillService: skillSvc,
		charService:  appchar.NewService(chars, zap.NewNop()),
		itemService:  itemSvc,
		logger:       zap.NewNop(),
	}

	tr := &fix54CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	conn.SetCharacter("1")
	ctx := &rtmp.RPCContext{Context: ctxBg, CharacterID: "1", Connection: conn}

	res, err := h.AddGuildSkill(ctx, []interface{}{float64(3935)})
	if err != nil || res != true {
		t.Fatalf("AddGuildSkill 3935 got %v err=%v", res, err)
	}
	if got := lastInitViewAttack(t, tr); got != basePhyAtt+100 {
		t.Fatalf("phyAtt after lv1 = %d, want %d", got, basePhyAtt+100)
	}

	tr.calls = nil
	res, err = h.ImproveGuildSkill(ctx, []interface{}{float64(3940)})
	if err != nil || res != true {
		t.Fatalf("ImproveGuildSkill 3940 got %v err=%v", res, err)
	}
	if got := lastInitViewAttack(t, tr); got != basePhyAtt+150 {
		t.Fatalf("phyAtt after lv2 = %d, want %d (not +250)", got, basePhyAtt+150)
	}

	combatSvc := appcombat.NewService(&partDMemBattleRepo{}, nil, skillsRepo, chars, nil, nil, zap.NewNop())
	combatSvc.SetEquipmentStatsProvider(itemSvc)
	combatSvc.SetBattlePetProvider(noPetProvider{})
	combatSvc.SetGameDataManager(gd)
	pve, err := combatSvc.StartPVEBattleWithRoster(ctxBg, []int64{1, 2}, 1, 0, []appcombat.NPCTemplateData{{ID: 99, Name: "Slime", Level: 10, Life: 1000}}, true)
	if err != nil {
		t.Fatalf("StartPVEBattleWithRoster err=%v", err)
	}
	if p1 := pve.GetParticipant("1"); p1 == nil || p1.Attack != basePhyAtt+150 {
		t.Fatalf("PvE participant 1 Attack = %+v, want %d", p1, basePhyAtt+150)
	}
	if p2 := pve.GetParticipant("2"); p2 == nil || p2.Attack != basePhyAtt {
		t.Fatalf("PvE participant 2 Attack = %+v, want %d", p2, basePhyAtt)
	}

	pvp, err := combatSvc.StartPVPBattle(ctxBg, 1, 2, 10, 0)
	if err != nil {
		t.Fatalf("StartPVPBattle err=%v", err)
	}
	if p1 := pvp.GetParticipant("1"); p1 == nil || p1.Attack != basePhyAtt+150 {
		t.Fatalf("PvP participant 1 Attack = %+v, want %d", p1, basePhyAtt+150)
	}
}
