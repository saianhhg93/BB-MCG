// FIX_84 Part D tests: Patrol (2 battles), Traitor (1 battle), wrong master refusal, and all 20 battle formations.
package npc

import (
	"context"
	"encoding/json"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type nopBattleLogRepo struct {
	combatdomain.BattleLogRepository
}

func (nopBattleLogRepo) Save(context.Context, *combatdomain.Battle) error { return nil }
func (nopBattleLogRepo) CreateInitial(context.Context, *combatdomain.Battle) (int64, error) {
	return 1, nil
}

func newClassBattleGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	gm := gamedata.NewManager(nil, zap.NewNop())
	masters := []models.NpcTemplate{
		{ID: 310, Name: "Đạo Sư Bàn Địa", Type: 11, ClassID: 1, PosMapID: 12},
		{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32},
	}
	var nRaws, qRaws, rRaws, cRaws []json.RawMessage
	for _, n := range masters {
		b, _ := json.Marshal(n)
		nRaws = append(nRaws, b)
	}
	for i := 0; i < 14; i++ {
		qid := 6701 + i
		cid := 1068 + i
		minLv := 20 + i*10
		if i == 13 {
			minLv = 145
		}
		qb, _ := json.Marshal(models.QuestTemplate{ID: int64(qid), Name: "Tuần Tra Gia Tộc", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: float64(minLv), MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2})
		rb, _ := json.Marshal(models.QuestRequireTemplate{ID: int64(90000 + i), Qid: float64(qid), Kind: 2, Type: 12, ItemID: float64(cid), Num: 2})
		cb, _ := json.Marshal(models.CreatureTemplate{
			ID: int64(cid), Name: "Quái Tuần Tra", Life: 3500,
			AttStamina: 160, AttStrength: 250, AttIntelligence: 200, AttAgility: 160, AttEnergy: 200,
			AptStamina: 1800, AptStrength: 2500, AptIntelligence: 2000, AptAgility: 1800, AptEnergy: 2000,
			PropHit: 100, PropDodge: 0, PropSpeed: 5, PropCritical: 5,
			GrowBase: 1.0, QLevel: 3,
		})
		qRaws = append(qRaws, qb)
		rRaws = append(rRaws, rb)
		cRaws = append(cRaws, cb)
	}
	for i := 0; i < 6; i++ {
		qid := 6801 + i
		cid := 635 + i
		qb, _ := json.Marshal(models.QuestTemplate{ID: int64(qid), Name: "Truy Bắt Phản Đồ", Type: 3, StartNPC: -1, FinishNPC: -1, MinLevel: 80, MaxLevel: 160, Gender: 2, ReqClass: "all", MoneyType: 2})
		rb, _ := json.Marshal(models.QuestRequireTemplate{ID: int64(91000 + i), Qid: float64(qid), Kind: 2, Type: 12, ItemID: float64(cid), Num: 1})
		cb, _ := json.Marshal(models.CreatureTemplate{
			ID: int64(cid), Name: "Phản Đồ Gia Tộc", Life: 3500,
			AttStamina: 250, AttStrength: 150, AttIntelligence: 100, AttAgility: 100, AttEnergy: 100,
			AptStamina: 2300, AptStrength: 2300, AptIntelligence: 2300, AptAgility: 2300, AptEnergy: 2300,
			PropHit: 20, PropDodge: 10, PropSpeed: 10, PropCritical: 10,
			GrowBase: 1.0, QLevel: 3,
		})
		qRaws = append(qRaws, qb)
		rRaws = append(rRaws, rb)
		cRaws = append(cRaws, cb)
	}
	_ = gm.GetCache().LoadTable(models.TableNpc, nRaws)
	_ = gm.GetCache().LoadTable(models.TableQuest, qRaws)
	_ = gm.GetCache().LoadTable(models.TableQuestRequire, rRaws)
	_ = gm.GetCache().LoadTable(models.TableCreature, cRaws)
	return gm
}

func newClassBattleHarness(t *testing.T, classID, mapID int, active ...*domainquest.QuestProgress) (*Handler, *herbTestQuestRepo, *rtmp.RPCContext, *fix66CaptureTransport) {
	t.Helper()
	gm := newClassBattleGameData(t)
	char := domainchar.NewCharacter(uuid.New(), "BattleHero", classID, 0)
	char.ID = 91
	char.Level = 100
	char.ClassID = classID
	char.MapID = mapID
	char.MaxHP, char.CurrentHP, char.MaxMP, char.CurrentMP = 5000, 5000, 2000, 2000
	charRepo := &fix66NPCCharRepo{c: char}
	qRepo := newHerbTestQuestRepo(active...)
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gm)
	qs.SetCharacterRepository(charRepo)
	battleRepo := postgres.NewInMemoryBattleRepository()
	cs := appcombat.NewService(battleRepo, nopBattleLogRepo{}, nil, charRepo, nil, &fix66NPCPetRepo{}, zap.NewNop())
	cs.SetGameDataManager(gm)

	h := &Handler{questService: qs, combatService: cs, gameData: gm, logger: zap.NewNop()}
	tr := &fix66CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("91")
	conn.SetSceneInfo(mapID, 91)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "91", Connection: conn}
	return h, qRepo, ctx, tr
}

func TestClassPatrol_TwoBattles(t *testing.T) {
	qp := &domainquest.QuestProgress{
		ID: 1, CharacterID: 91, QuestID: 6701, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 1068, Required: 2, Current: 0}},
	}
	h, qRepo, ctx, tr := newClassBattleHarness(t, 4, 32, qp)
	if !h.tryHandleClassMasterClick(ctx, 91, 489) {
		t.Fatalf("expected master click handled")
	}
	call, ok := tr.find("onList")
	if !ok {
		t.Fatalf("expected onList battle menu, got %+v", tr.calls)
	}
	opts := call.args[3].([]map[string]interface{})
	if len(opts) < 1 || opts[0]["func"] != "class_quest_battle_489_6701" {
		t.Fatalf("unexpected battle menu opts: %+v", opts)
	}

	handled, err := h.handleClassQuestBattleScript(ctx, 91, "class_quest_battle_489_6701")
	if !handled || err != nil {
		t.Fatalf("battle 1 start failed: handled=%v err=%v", handled, err)
	}
	if _, ok := tr.find("onBattleStart"); !ok {
		t.Fatalf("expected onBattleStart for patrol battle 1")
	}
	if bid := ctx.Connection.GetBattleID(); bid != "" {
		if b, _ := h.combatService.GetBattle(bid); b != nil {
			_ = h.combatService.EndBattle(ctx.Context, b, combatdomain.SidePlayer)
		}
		ctx.Connection.SetBattleID("")
	}
	_, _ = h.questService.UpdateObjectiveProgress(ctx.Context, 91, domainquest.ObjectiveKillMonster, 1068, 1)
	if qRepo.active[6701].Objectives[0].Current != 1 || qRepo.active[6701].IsComplete() {
		t.Fatalf("after 1 kill expected 1/2 incomplete, got %+v", qRepo.active[6701].Objectives[0])
	}

	tr.calls = nil
	handled, err = h.handleClassQuestBattleScript(ctx, 91, "class_quest_battle_489_6701")
	if !handled || err != nil {
		t.Fatalf("battle 2 start failed: handled=%v err=%v", handled, err)
	}
	if _, ok := tr.find("onBattleStart"); !ok {
		t.Fatalf("expected onBattleStart for patrol battle 2")
	}
	_, _ = h.questService.UpdateObjectiveProgress(ctx.Context, 91, domainquest.ObjectiveKillMonster, 1068, 1)
	if !qRepo.active[6701].IsComplete() {
		t.Fatalf("after 2 kills expected patrol 6701 complete")
	}
}

func TestClassTraitor_OneBattle(t *testing.T) {
	qp := &domainquest.QuestProgress{
		ID: 2, CharacterID: 91, QuestID: 6801, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 635, Required: 1, Current: 0}},
	}
	h, qRepo, ctx, tr := newClassBattleHarness(t, 4, 32, qp)
	handled, err := h.handleClassQuestBattleScript(ctx, 91, "class_quest_battle_489_6801")
	if !handled || err != nil {
		t.Fatalf("traitor battle failed: handled=%v err=%v", handled, err)
	}
	if _, ok := tr.find("onBattleStart"); !ok {
		t.Fatalf("expected onBattleStart for traitor battle")
	}
	_, _ = h.questService.UpdateObjectiveProgress(ctx.Context, 91, domainquest.ObjectiveKillMonster, 635, 1)
	if !qRepo.active[6801].IsComplete() {
		t.Fatalf("after 1 kill expected traitor 6801 complete")
	}
}

func TestClassBattle_WrongMasterRefused(t *testing.T) {
	qp := &domainquest.QuestProgress{
		ID: 3, CharacterID: 91, QuestID: 6701, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 1068, Required: 2, Current: 0}},
	}
	h, _, ctxWrongMaster, tr1 := newClassBattleHarness(t, 4, 12, qp)
	_, _ = h.handleClassQuestBattleScript(ctxWrongMaster, 91, "class_quest_battle_310_6701")
	if _, ok := tr1.find("onBattleStart"); ok {
		t.Fatalf("other clan master must NOT start battle")
	}

	h2, _, ctxWrongMap, tr2 := newClassBattleHarness(t, 4, 3, qp)
	_, _ = h2.handleClassQuestBattleScript(ctxWrongMap, 91, "class_quest_battle_489_6701")
	if _, ok := tr2.find("onBattleStart"); ok {
		t.Fatalf("wrong map must NOT start battle")
	}
}

func TestClassBattle_AllTargetsBuild(t *testing.T) {
	gm := newClassBattleGameData(t)
	h, _, ctx, _ := newClassBattleHarness(t, 4, 32)
	var ids []int
	for id := 6701; id <= 6714; id++ {
		ids = append(ids, id)
	}
	for id := 6801; id <= 6806; id++ {
		ids = append(ids, id)
	}
	for _, qid := range ids {
		reqs := gm.GetQuestRequire(qid)
		if len(reqs) != 1 || int(reqs[0].Kind) != 2 {
			t.Fatalf("quest %d unexpected requires: %+v", qid, reqs)
		}
		cid := int(reqs[0].ItemID)
		lv := h.questEncounterLevel(qid)
		tpl, err := h.combatService.BuildCreatureTemplateAtLevel(ctx.Context, 91, cid, lv)
		if err != nil {
			t.Fatalf("quest %d creature %d level %d failed: %v", qid, cid, lv, err)
		}
		if tpl.ID != cid || tpl.Life <= 0 {
			t.Fatalf("quest %d invalid template: %+v", qid, tpl)
		}
		scaled := applyClassQuestBattleScale(qid, tpl)
		t.Logf("qid=%d cid=%d lv=%d baseHP=%d hp=%d baseAtk=%d atk=%d baseDef=%d def=%d",
			qid, cid, lv, tpl.Life, scaled.Life, tpl.Attack, scaled.Attack, tpl.Defense, scaled.Defense)
	}
}

func firstEnemy(t *testing.T, b *combatdomain.Battle) *combatdomain.Participant {
	t.Helper()
	if b == nil {
		t.Fatalf("battle is nil")
	}
	enemies := b.GetParticipantsBySide(combatdomain.SideEnemy)
	if len(enemies) == 0 {
		t.Fatalf("battle %s has no enemy participants", b.ID)
	}
	return enemies[0]
}

func TestFIX84R1_R2_PatrolAndTraitorBattleStatsScaled(t *testing.T) {
	qpPatrol := &domainquest.QuestProgress{
		ID: 1, CharacterID: 91, QuestID: 6701, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 1068, Required: 2, Current: 0}},
	}
	h, _, ctx, _ := newClassBattleHarness(t, 4, 32, qpPatrol)
	basePatrol, err := h.combatService.BuildCreatureTemplateAtLevel(ctx.Context, 91, 1068, h.questEncounterLevel(6701))
	if err != nil {
		t.Fatalf("build base patrol: %v", err)
	}
	if _, err := h.handleClassQuestBattleScript(ctx, 91, "class_quest_battle_489_6701"); err != nil {
		t.Fatalf("start patrol battle: %v", err)
	}
	bPatrol, _ := h.combatService.GetBattle(ctx.Connection.GetBattleID())
	ePatrol := firstEnemy(t, bPatrol)
	if ePatrol.MaxHP != (basePatrol.Life*20)/100 {
		t.Fatalf("patrol 6701 MaxHP = %d, want %d (20%% of %d)", ePatrol.MaxHP, (basePatrol.Life*20)/100, basePatrol.Life)
	}
	if ePatrol.Attack != (basePatrol.Attack*15)/100 {
		t.Fatalf("patrol 6701 Attack = %d, want %d (15%% of %d)", ePatrol.Attack, (basePatrol.Attack*15)/100, basePatrol.Attack)
	}
	_, wantPatrolDef := appcombat.ScaleRawDefenseForLevel(basePatrol.RawDefenseOrDefense(), basePatrol.Level, 25)
	if ePatrol.Defense != wantPatrolDef {
		t.Fatalf("patrol 6701 Defense = %d, want %d (25%% raw of %d)", ePatrol.Defense, wantPatrolDef, basePatrol.RawDefenseOrDefense())
	}
	if ePatrol.MagicAttack != (basePatrol.MagicAttack*15)/100 {
		t.Fatalf("patrol 6701 MagicAttack = %d, want %d (15%% of %d)", ePatrol.MagicAttack, (basePatrol.MagicAttack*15)/100, basePatrol.MagicAttack)
	}
	_, wantPatrolMDef := appcombat.ScaleRawDefenseForLevel(basePatrol.RawMagicDefenseOrDefense(), basePatrol.Level, 25)
	if ePatrol.MagicDefense != wantPatrolMDef {
		t.Fatalf("patrol 6701 MagicDefense = %d, want %d (25%% raw of %d)", ePatrol.MagicDefense, wantPatrolMDef, basePatrol.RawMagicDefenseOrDefense())
	}
	if ePatrol.Speed != basePatrol.Speed {
		t.Fatalf("patrol 6701 Speed changed: got %d, want %d", ePatrol.Speed, basePatrol.Speed)
	}

	qpTraitor := &domainquest.QuestProgress{
		ID: 2, CharacterID: 91, QuestID: 6801, Status: domainquest.QuestStatusActive,
		Objectives: []domainquest.Objective{{Type: domainquest.ObjectiveKillMonster, Target: 635, Required: 1, Current: 0}},
	}
	h2, _, ctx2, _ := newClassBattleHarness(t, 4, 32, qpTraitor)
	baseTraitor, err := h2.combatService.BuildCreatureTemplateAtLevel(ctx2.Context, 91, 635, h2.questEncounterLevel(6801))
	if err != nil {
		t.Fatalf("build base traitor: %v", err)
	}
	if _, err := h2.handleClassQuestBattleScript(ctx2, 91, "class_quest_battle_489_6801"); err != nil {
		t.Fatalf("start traitor battle: %v", err)
	}
	bTraitor, _ := h2.combatService.GetBattle(ctx2.Connection.GetBattleID())
	eTraitor := firstEnemy(t, bTraitor)
	if eTraitor.MaxHP != (baseTraitor.Life*20)/100 {
		t.Fatalf("traitor 6801 MaxHP = %d, want %d (20%% of %d)", eTraitor.MaxHP, (baseTraitor.Life*20)/100, baseTraitor.Life)
	}
	if eTraitor.Attack != (baseTraitor.Attack*25)/100 {
		t.Fatalf("traitor 6801 Attack = %d, want %d (25%% of %d)", eTraitor.Attack, (baseTraitor.Attack*25)/100, baseTraitor.Attack)
	}
	_, wantTraitorDef := appcombat.ScaleRawDefenseForLevel(baseTraitor.RawDefenseOrDefense(), baseTraitor.Level, 25)
	if eTraitor.Defense != wantTraitorDef {
		t.Fatalf("traitor 6801 Defense = %d, want %d (25%% raw of %d)", eTraitor.Defense, wantTraitorDef, baseTraitor.RawDefenseOrDefense())
	}
	if eTraitor.MagicAttack != (baseTraitor.MagicAttack*25)/100 {
		t.Fatalf("traitor 6801 MagicAttack = %d, want %d (25%% of %d)", eTraitor.MagicAttack, (baseTraitor.MagicAttack*25)/100, baseTraitor.MagicAttack)
	}
	_, wantTraitorMDef := appcombat.ScaleRawDefenseForLevel(baseTraitor.RawMagicDefenseOrDefense(), baseTraitor.Level, 25)
	if eTraitor.MagicDefense != wantTraitorMDef {
		t.Fatalf("traitor 6801 MagicDefense = %d, want %d (25%% raw of %d)", eTraitor.MagicDefense, wantTraitorMDef, baseTraitor.RawMagicDefenseOrDefense())
	}
	if eTraitor.Speed != baseTraitor.Speed {
		t.Fatalf("traitor 6801 Speed changed: got %d, want %d", eTraitor.Speed, baseTraitor.Speed)
	}

	h3, _, ctx3, _ := newClassBattleHarness(t, 4, 32)
	qb, _ := json.Marshal(models.QuestTemplate{ID: 1940, Name: "FIX66 Boss", Type: 1, MinLevel: 80, Gender: 2})
	_ = h3.gameData.GetCache().LoadTable(models.TableQuest, []json.RawMessage{qb})
	baseBoss, err := h3.combatService.BuildCreatureTemplateAtLevel(ctx3.Context, 91, 635, h3.questEncounterLevel(1940))
	if err != nil {
		t.Fatalf("build base fix66 boss: %v", err)
	}
	if _, _, err := h3.startQuestBattleForQuest(ctx3, 91, 1940, []int{635}); err != nil {
		t.Fatalf("start fix66 boss battle: %v", err)
	}
	bBoss, _ := h3.combatService.GetBattle(ctx3.Connection.GetBattleID())
	eBoss := firstEnemy(t, bBoss)
	if eBoss.MaxHP != baseBoss.Life || eBoss.Attack != baseBoss.Attack || eBoss.Defense != baseBoss.Defense {
		t.Fatalf("FIX_66 boss 1940 stats altered: got HP=%d Atk=%d Def=%d, want HP=%d Atk=%d Def=%d",
			eBoss.MaxHP, eBoss.Attack, eBoss.Defense, baseBoss.Life, baseBoss.Attack, baseBoss.Defense)
	}
}
