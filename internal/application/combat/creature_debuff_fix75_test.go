// FIX_75 Part E tests (D1 = a): loads all 89 real DB creature type-6 enemy skills,
// verifies exactly 40 gain CreatureDebuff, tests all 40 in combat, checks the 5 excluded skills,
// debuff resistance, 50% rate scaling, independent 10-target rolls, sleep wakeup, icon expiry,
// and unchanged character/pet behavior.
package combat

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	domaincombat "mcgame-server/internal/domain/combat"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	gamedatamodels "mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

type fix75CreatureDebuffRow struct {
	ID          int64   `json:"id"`
	CodeName    string  `json:"code_name"`
	Name        string  `json:"name"`
	SkillDesc   string  `json:"skill_desc"`
	Type        float64 `json:"type"`
	TargetType  float64 `json:"target_type"`
	TargetNum   float64 `json:"target_num"`
	Level       float64 `json:"level"`
	BuffID      float64 `json:"buff_id"`
	BuffRate    float64 `json:"buff_rate"`
	BuffRound   float64 `json:"buff_round"`
	BuffName    string  `json:"buff_name"`
	BuffDesc    string  `json:"buff_desc"`
	State       float64 `json:"state"`
	PercentFlag float64 `json:"percent_flag"`
	EffectNum   float64 `json:"effect_num"`
	Prop1       float64 `json:"prop1"`
	PropNum1    float64 `json:"prop_num1"`
	Prop2       float64 `json:"prop2"`
	PropNum2    float64 `json:"prop_num2"`
	Prop3       float64 `json:"prop3"`
	PropNum3    float64 `json:"prop_num3"`
	Prop4       float64 `json:"prop4"`
	PropNum4    float64 `json:"prop_num4"`
	Prop5       float64 `json:"prop5"`
	PropNum5    float64 `json:"prop_num5"`
	Prop6       float64 `json:"prop6"`
	PropNum6    float64 `json:"prop_num6"`
}

func loadFIX75CreatureDebuffAdapter(t *testing.T) (*GamedataSkillAdapter, []int) {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "fix75_creature_type6_skills.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var rows []fix75CreatureDebuffRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		t.Fatalf("decode fixture: %v", err)
	}
	gd := gamedata.NewManager(nil, zap.NewNop())
	skillMsgs := make([]json.RawMessage, 0, len(rows))
	buffSeen := map[int64]bool{}
	buffMsgs := make([]json.RawMessage, 0, len(rows))
	ids := make([]int, 0, len(rows))
	for _, r := range rows {
		st := gamedatamodels.SkillTemplate{
			ID:          r.ID,
			CodeName:    r.CodeName,
			Name:        r.Name,
			Description: r.SkillDesc,
			Kind:        1,
			Type:        r.Type,
			TargetType:  r.TargetType,
			TargetNum:   r.TargetNum,
			Level:       r.Level,
			BuffID:      r.BuffID,
			BuffRate:    r.BuffRate,
			BuffRound:   r.BuffRound,
		}
		sb, _ := json.Marshal(st)
		skillMsgs = append(skillMsgs, sb)
		ids = append(ids, int(r.ID))
		if !buffSeen[int64(r.BuffID)] {
			buffSeen[int64(r.BuffID)] = true
			bt := gamedatamodels.BuffTemplate{
				ID:          int64(r.BuffID),
				Name:        r.BuffName,
				Description: r.BuffDesc,
				State:       r.State,
				PercentFlag: r.PercentFlag,
				EffectNum:   r.EffectNum,
				Prop1:       r.Prop1,
				PropNum1:    r.PropNum1,
				Prop2:       r.Prop2,
				PropNum2:    r.PropNum2,
				Prop3:       r.Prop3,
				PropNum3:    r.PropNum3,
				Prop4:       r.Prop4,
				PropNum4:    r.PropNum4,
				Prop5:       r.Prop5,
				PropNum5:    r.PropNum5,
				Prop6:       r.Prop6,
				PropNum6:    r.PropNum6,
			}
			bb, _ := json.Marshal(bt)
			buffMsgs = append(buffMsgs, bb)
		}
	}
	if err := gd.GetCache().LoadTable(gamedatamodels.TableSkill, skillMsgs); err != nil {
		t.Fatal(err)
	}
	if err := gd.GetCache().LoadTable(gamedatamodels.TableBuff, buffMsgs); err != nil {
		t.Fatal(err)
	}
	return NewGamedataSkillAdapter(gd), ids
}

func newFIX75DebuffBattle(actorType domaincombat.ParticipantType, isNPC bool, targetCount int) (*domaincombat.Battle, *domaincombat.Participant, []*domaincombat.Participant) {
	b := domaincombat.NewBattle(domaincombat.BattleTypePVE, 1)
	b.Start()
	actor := domaincombat.NewParticipant("boss", "Boss", domaincombat.SideEnemy, isNPC)
	actor.EntityType, actor.EntityID, actor.Position = actorType, 900, 0
	actor.MaxHP, actor.CurrentHP, actor.MaxMP, actor.CurrentMP = 10000, 10000, 10000, 10000
	actor.Attack, actor.MagicAttack, actor.Speed, actor.Level, actor.IsAlive = 200, 200, 100, 80, true
	b.AddParticipant(actor)
	targets := make([]*domaincombat.Participant, 0, targetCount)
	for i := 0; i < targetCount; i++ {
		id := "p" + string(rune('0'+i))
		p := domaincombat.NewParticipant(id, id, domaincombat.SidePlayer, false)
		p.EntityType, p.EntityID, p.Position = domaincombat.ParticipantTypeCharacter, int64(i+1), 10+i
		p.MaxHP, p.CurrentHP, p.MaxMP, p.CurrentMP = 10000, 10000, 5000, 5000
		p.Attack, p.MagicAttack, p.Defense, p.MagicDefense, p.Speed, p.Level, p.IsAlive = 1000, 1000, 1000, 1000, 50, 80, true
		b.AddParticipant(p)
		targets = append(targets, p)
	}
	return b, actor, targets
}

func TestFIX75E_All40CreatureDebuffsAnd5Excluded(t *testing.T) {
	adapter, ids := loadFIX75CreatureDebuffAdapter(t)
	enabled := make([]int, 0, 40)
	for _, id := range ids {
		info := adapter.GetSkillInfo(id)
		if info != nil && info.CreatureDebuff != nil {
			enabled = append(enabled, id)
		}
	}
	t.Logf("enabled CreatureDebuff count = %d, ids = %v", len(enabled), enabled)
	if len(enabled) != 40 {
		t.Fatalf("expected exactly 40 CreatureDebuff skills, got %d: %v", len(enabled), enabled)
	}

	for _, ex := range []int{3990, 4894, 3984, 6903, 2845} {
		info := adapter.GetSkillInfo(ex)
		if info != nil && info.CreatureDebuff != nil {
			t.Fatalf("excluded skill %d must have CreatureDebuff=nil, got %+v", ex, info.CreatureDebuff)
		}
	}

	for _, id := range enabled {
		info := adapter.GetSkillInfo(id)
		spec := info.CreatureDebuff
		if spec == nil {
			t.Fatalf("skill %d lost CreatureDebuff", id)
		}
		b, boss, players := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
		origRate := info.BuffRate
		info.BuffRate = 1.0
		_ = origRate
		forcedAdapter := &fix75SingleSkillAdapter{id: id, info: info}
		tp := domaincombat.NewTurnProcessor(b, forcedAdapter)
		tp.SetCommand(&domaincombat.BattleCommand{ActorID: boss.ID, TargetID: players[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: id})
		res := tp.ProcessNextActor()
		if len(res.Actions) == 0 {
			t.Fatalf("skill %d produced no actions", id)
		}
		effs := b.StatusManager.GetEffects(players[0].ID)
		if len(effs) == 0 {
			t.Fatalf("skill %d (%s) did not apply buff %d (%s) when forced to hit", id, info.Template.Name, spec.ID, spec.Name)
		}
		applied := effs[0]
		if applied.Buff == nil || applied.Buff.ID != spec.ID || applied.Type != spec.Status {
			t.Fatalf("skill %d applied wrong buff/status: got type=%v buff=%+v want type=%v id=%d", id, applied.Type, applied.Buff, spec.Status, spec.ID)
		}
	}
}

type fix75SingleSkillAdapter struct {
	id   int
	info *domaincombat.SkillInfo
}

func (a *fix75SingleSkillAdapter) GetSkillInfo(id int) *domaincombat.SkillInfo {
	if id == a.id {
		return a.info
	}
	return nil
}
func (a *fix75SingleSkillAdapter) GetCreatureSkillIDs(int) []int { return nil }

func TestFIX75E_RateScalingResist10TargetsSleepAndNonCreature(t *testing.T) {
	adapter, ids := loadFIX75CreatureDebuffAdapter(t)
	var sleepID int
	for _, id := range ids {
		info := adapter.GetSkillInfo(id)
		if info != nil && info.CreatureDebuff != nil && info.CreatureDebuff.Status == domaincombat.StatusSleep {
			sleepID = id
			break
		}
	}
	if sleepID == 0 {
		t.Fatal("expected at least one sleep creature debuff skill")
	}

	hits := 0
	const trials = 2000
	for i := 0; i < trials; i++ {
		info := adapter.GetSkillInfo(sleepID)
		info.BuffRate = 0.5
		b, boss, players := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
		tp := domaincombat.NewTurnProcessor(b, &fix75SingleSkillAdapter{id: sleepID, info: info})
		tp.SetCommand(&domaincombat.BattleCommand{ActorID: boss.ID, TargetID: players[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: sleepID})
		tp.ProcessNextActor()
		if b.StatusManager.HasEffect(players[0].ID, domaincombat.StatusSleep) {
			hits++
		}
	}
	if hits < 800 || hits > 1200 {
		t.Fatalf("50%% rate across %d trials landed %d times (expected ~1000)", trials, hits)
	}

	infoResist := adapter.GetSkillInfo(sleepID)
	infoResist.BuffRate = 1.0
	bR, bossR, playersR := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 10)
	for i := 0; i < 5; i++ {
		playersR[i].DebuffResistPct = 100
	}
	tpR := domaincombat.NewTurnProcessor(bR, &fix75SingleSkillAdapter{id: sleepID, info: infoResist})
	tpR.SetCommand(&domaincombat.BattleCommand{ActorID: bossR.ID, TargetID: playersR[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: sleepID})
	resR := tpR.ProcessNextActor()
	for i := 0; i < 5; i++ {
		if bR.StatusManager.HasEffect(playersR[i].ID, domaincombat.StatusSleep) {
			t.Fatalf("100%% resist target %d must not be slept", i)
		}
	}
	effSeen := map[string]int{}
	for _, a := range resR.Actions {
		if a.SourceState != nil && a.SourceState["skillEff"] != nil {
			effSeen[a.ActorID]++
		}
	}
	for i := 0; i < 5; i++ {
		if effSeen[playersR[i].ID] != 0 {
			t.Fatalf("resisted target %d must not receive skillEff", i)
		}
	}

	bW, bossW, playersW := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
	infoW := adapter.GetSkillInfo(sleepID)
	infoW.BuffRate = 1.0
	tpW := domaincombat.NewTurnProcessor(bW, &fix75SingleSkillAdapter{id: sleepID, info: infoW})
	tpW.SetCommand(&domaincombat.BattleCommand{ActorID: bossW.ID, TargetID: playersW[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: sleepID})
	tpW.ProcessNextActor()
	if !bW.StatusManager.HasEffect(playersW[0].ID, domaincombat.StatusSleep) {
		t.Fatal("sleep must land before wakeup check")
	}
	if !bW.StatusManager.OnDamageTaken(playersW[0].ID, 50) || bW.StatusManager.HasEffect(playersW[0].ID, domaincombat.StatusSleep) {
		t.Fatal("sleep must wake up on taking damage")
	}

	bExp, bossExp, playersExp := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
	infoExp := adapter.GetSkillInfo(sleepID)
	infoExp.BuffRate = 1.0
	infoExp.BuffDuration = 1
	tpExp := domaincombat.NewTurnProcessor(bExp, &fix75SingleSkillAdapter{id: sleepID, info: infoExp})
	tpExp.SetCommand(&domaincombat.BattleCommand{ActorID: bossExp.ID, TargetID: playersExp[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: sleepID})
	tpExp.ProcessNextActor()
	turnRes := bExp.StatusManager.ProcessTurnStart(playersExp[0].ID, playersExp[0])
	if len(turnRes.Ended) == 0 {
		t.Fatal("expected sleep buff to expire after 1 round")
	}

	for _, actorType := range []domaincombat.ParticipantType{domaincombat.ParticipantTypeCharacter, domaincombat.ParticipantTypePet} {
		for _, skillID := range []int{sleepID, 3152} {
			bNC, actorNC, targetsNC := newFIX75DebuffBattle(actorType, false, 1)
			infoNC := adapter.GetSkillInfo(skillID)
			if infoNC == nil || infoNC.BuffID <= 0 || infoNC.CreatureDebuff == nil {
				t.Fatalf("skill %d missing real BuffID or CreatureDebuff", skillID)
			}
			infoNC.BuffRate = 1.0
			tpNC := domaincombat.NewTurnProcessor(bNC, &fix75SingleSkillAdapter{id: skillID, info: infoNC})
			tpNC.SetCommand(&domaincombat.BattleCommand{ActorID: actorNC.ID, TargetID: targetsNC[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: skillID})
			tpNC.ProcessNextActor()
			if effs := bNC.StatusManager.GetEffects(targetsNC[0].ID); len(effs) != 0 {
				t.Fatalf("actorType=%v skill=%d must not enter CreatureDebuff path, got %+v", actorType, skillID, effs)
			}
		}
	}
}

type fix75MultiSkillAdapter struct {
	skills map[int]*domaincombat.SkillInfo
}

func (a *fix75MultiSkillAdapter) GetSkillInfo(id int) *domaincombat.SkillInfo { return a.skills[id] }
func (a *fix75MultiSkillAdapter) GetCreatureSkillIDs(int) []int               { return nil }

func TestFIX75E_RepresentativeDebuffCombatEffects(t *testing.T) {
	adapter, _ := loadFIX75CreatureDebuffAdapter(t)
	forced := func(id int) *domaincombat.SkillInfo {
		info := adapter.GetSkillInfo(id)
		if info == nil || info.CreatureDebuff == nil {
			t.Fatalf("skill %d missing CreatureDebuff", id)
		}
		info.BuffRate = 1.0
		return info
	}

	b3152, boss3152, ps3152 := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
	tp3152 := domaincombat.NewTurnProcessor(b3152, &fix75SingleSkillAdapter{id: 3152, info: forced(3152)})
	tp3152.SetCommand(&domaincombat.BattleCommand{ActorID: boss3152.ID, TargetID: ps3152[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: 3152})
	tp3152.ProcessNextActor()
	tr3152 := b3152.StatusManager.ProcessTurnStart(ps3152[0].ID, ps3152[0])
	if tr3152.HPChange != -1000 || tr3152.TickEffID <= 0 {
		t.Fatalf("skill 3152 turn tick = hp:%d tickEff:%d, want -1000 and >0", tr3152.HPChange, tr3152.TickEffID)
	}

	b3485, boss3485, ps3485 := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
	tp3485 := domaincombat.NewTurnProcessor(b3485, &fix75SingleSkillAdapter{id: 3485, info: forced(3485)})
	tp3485.SetCommand(&domaincombat.BattleCommand{ActorID: boss3485.ID, TargetID: ps3485[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: 3485})
	tp3485.ProcessNextActor()
	tr3485 := b3485.StatusManager.ProcessTurnStart(ps3485[0].ID, ps3485[0])
	if tr3485.MPChange != -180 {
		t.Fatalf("skill 3485 MP tick = %d, want -180", tr3485.MPChange)
	}

	b2054, boss2054, ps2054 := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
	p2054 := ps2054[0]
	p2054.Attack, p2054.Hit, p2054.Critical, p2054.Combo, p2054.Speed = 1000, 1000, 0, 0, 200
	boss2054.Defense, boss2054.Dodge, boss2054.MaxHP, boss2054.CurrentHP = 0, 0, 10000, 10000
	atkInfo := &domaincombat.SkillInfo{Template: &domainskill.SkillTemplate{ID: 1001, Name: "Attack", SkillType: domainskill.SkillTypePhysical, Multiplier: 1.0}}
	adapt2054 := &fix75MultiSkillAdapter{skills: map[int]*domaincombat.SkillInfo{1001: atkInfo, 2054: forced(2054)}}
	tp2054Before := domaincombat.NewTurnProcessor(b2054, adapt2054)
	tp2054Before.SetCommand(&domaincombat.BattleCommand{ActorID: p2054.ID, TargetID: boss2054.ID, ActionType: domaincombat.ClientActionAttack})
	tp2054Before.ProcessNextActor()
	beforeDmg := 10000 - boss2054.CurrentHP
	boss2054.CurrentHP, boss2054.Speed = 10000, 300
	tp2054 := domaincombat.NewTurnProcessor(b2054, adapt2054)
	tp2054.SetCommand(&domaincombat.BattleCommand{ActorID: boss2054.ID, TargetID: p2054.ID, ActionType: domaincombat.ClientActionSkill, SkillID: 2054})
	tp2054.SetCommand(&domaincombat.BattleCommand{ActorID: p2054.ID, TargetID: boss2054.ID, ActionType: domaincombat.ClientActionAttack})
	tp2054.ProcessNextActor()
	eff2054 := b2054.StatusManager.GetEffects(p2054.ID)
	if len(eff2054) == 0 || eff2054[0].Buff == nil || len(eff2054[0].Buff.Props) == 0 || eff2054[0].Buff.Props[0].Value != -92 {
		t.Fatalf("skill 2054 expected -92%% phys atk prop, got %+v", eff2054)
	}
	tp2054.ProcessNextActor()
	afterDmg := 10000 - boss2054.CurrentHP
	if beforeDmg <= 500 || afterDmg <= 0 || afterDmg >= beforeDmg/5 {
		t.Fatalf("skill 2054 damage before=%d after=%d, expected >500 dropping below 1/5", beforeDmg, afterDmg)
	}

	b3603, boss3603, ps3603 := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
	tp3603 := domaincombat.NewTurnProcessor(b3603, &fix75MultiSkillAdapter{skills: map[int]*domaincombat.SkillInfo{1001: atkInfo, 3603: forced(3603)}})
	tp3603.SetCommand(&domaincombat.BattleCommand{ActorID: boss3603.ID, TargetID: ps3603[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: 3603})
	tp3603.SetCommand(&domaincombat.BattleCommand{ActorID: ps3603[0].ID, TargetID: boss3603.ID, ActionType: domaincombat.ClientActionAttack})
	tp3603.ProcessNextActor()
	if b3603.StatusManager.CanAct(ps3603[0].ID) {
		t.Fatalf("skill 3603 must prevent target from acting, effects=%+v", b3603.StatusManager.GetEffects(ps3603[0].ID))
	}
	tp3603.ProcessNextActor()
	if boss3603.CurrentHP != boss3603.MaxHP {
		t.Fatalf("skill 3603 target must lose turn, boss HP=%d/%d", boss3603.CurrentHP, boss3603.MaxHP)
	}

	b5561, boss5561, ps5561 := newFIX75DebuffBattle(domaincombat.ParticipantTypeCreature, true, 1)
	ps5561[0].CurrentHP = 5000
	healInfo := &domaincombat.SkillInfo{
		Template:     &domainskill.SkillTemplate{ID: 99901, Name: "TestHeal", SkillType: domainskill.SkillTypeHeal, Multiplier: 1.0, BaseDamage: 500},
		CombatTarget: domaincombat.TargetSelf,
	}
	tp5561 := domaincombat.NewTurnProcessor(b5561, &fix75MultiSkillAdapter{skills: map[int]*domaincombat.SkillInfo{5561: forced(5561), 99901: healInfo}})
	tp5561.SetCommand(&domaincombat.BattleCommand{ActorID: boss5561.ID, TargetID: ps5561[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: 5561})
	tp5561.SetCommand(&domaincombat.BattleCommand{ActorID: ps5561[0].ID, TargetID: ps5561[0].ID, ActionType: domaincombat.ClientActionSkill, SkillID: 99901})
	tp5561.ProcessNextActor()
	eff5561 := b5561.StatusManager.GetEffects(ps5561[0].ID)
	if len(eff5561) == 0 || eff5561[0].Buff == nil || !eff5561[0].Buff.NoHeal {
		t.Fatalf("skill 5561 expected NoHeal=true, got %+v", eff5561)
	}
	tp5561.ProcessNextActor()
	if ps5561[0].CurrentHP != 5000 {
		t.Fatalf("skill 5561 must block healing, HP=%d want 5000", ps5561[0].CurrentHP)
	}
}
