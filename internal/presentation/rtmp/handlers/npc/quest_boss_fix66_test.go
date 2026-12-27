package npc

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"testing"

	appcombat "mcgame-server/internal/application/combat"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/domain/creature"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/persistence/postgres"
	"mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix66Snapshot struct {
	BossQuestIDs []int                         `json:"boss_quest_ids"`
	Quests       []models.QuestTemplate        `json:"quests"`
	Requires     []models.QuestRequireTemplate `json:"requires"`
	NPCs         []models.NpcTemplate          `json:"npcs"`
	Creatures    []models.CreatureTemplate     `json:"creatures"`
}

type fix66NPCQuestRepo struct {
	domainquest.Repository
	active []*domainquest.QuestProgress
}

func (r *fix66NPCQuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return r.active, nil
}
func (r *fix66NPCQuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *fix66NPCQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

type fix66NPCCharRepo struct {
	domainchar.Repository
	c *domainchar.Character
}

func (r *fix66NPCCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.c, nil
}
func (r *fix66NPCCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.c = c
	return nil
}

type fix66NPCPetRepo struct {
	domainpet.Repository
}

func (r *fix66NPCPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (r *fix66NPCPetRepo) FindActiveByCharacter(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}

type fix66CaptureTransport struct {
	mu    sync.Mutex
	calls []fix66Call
}

type fix66Call struct {
	method string
	args   []interface{}
}

func (t *fix66CaptureTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	t.calls = append(t.calls, fix66Call{method: method, args: args})
	t.mu.Unlock()
	return nil
}
func (t *fix66CaptureTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *fix66CaptureTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix66CaptureTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix66CaptureTransport) Kind() string                                          { return "mock" }
func (t *fix66CaptureTransport) Close() error                                          { return nil }
func (t *fix66CaptureTransport) find(method string) (fix66Call, bool) {
	t.mu.Lock()
	defer t.mu.Unlock()
	for _, c := range t.calls {
		if c.method == method {
			return c, true
		}
	}
	return fix66Call{}, false
}

func loadFix66BossSnapshot(t *testing.T) (*fix66Snapshot, *gamedata.Manager) {
	t.Helper()
	raw, err := os.ReadFile("testdata/fix66_boss_quests.json")
	if err != nil {
		t.Fatalf("read testdata: %v", err)
	}
	var snap fix66Snapshot
	if err := json.Unmarshal(raw, &snap); err != nil {
		t.Fatalf("unmarshal testdata: %v", err)
	}
	gd := gamedata.NewManager(nil, zap.NewNop())
	var qRaws, rRaws, nRaws, cRaws []json.RawMessage
	for _, q := range snap.Quests {
		b, _ := json.Marshal(q)
		qRaws = append(qRaws, b)
	}
	for _, r := range snap.Requires {
		b, _ := json.Marshal(r)
		rRaws = append(rRaws, b)
	}
	for _, n := range snap.NPCs {
		b, _ := json.Marshal(n)
		nRaws = append(nRaws, b)
	}
	for _, c := range snap.Creatures {
		b, _ := json.Marshal(c)
		cRaws = append(cRaws, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, qRaws)
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, rRaws)
	_ = gd.GetCache().LoadTable(models.TableNpc, nRaws)
	_ = gd.GetCache().LoadTable(models.TableCreature, cRaws)
	return &snap, gd
}

func newFix66NPCHarness(gd *gamedata.Manager, active []*domainquest.QuestProgress, mapID int) (*Handler, *rtmp.RPCContext, *fix66CaptureTransport) {
	char := domainchar.NewCharacter(uuid.New(), "BossHero", 1, 0)
	char.ID, char.Level, char.MaxHP, char.CurrentHP, char.MaxMP, char.CurrentMP = 7, 150, 2000, 2000, 1000, 1000
	charRepo := &fix66NPCCharRepo{c: char}
	qRepo := &fix66NPCQuestRepo{active: active}
	qs := appquest.NewService(qRepo, zap.NewNop())
	qs.SetGameDataManager(gd)
	qs.SetCharacterRepository(charRepo)
	battleRepo := postgres.NewInMemoryBattleRepository()
	cs := appcombat.NewService(battleRepo, nil, nil, charRepo, nil, &fix66NPCPetRepo{}, zap.NewNop())
	cs.SetGameDataManager(gd)
	h := &Handler{
		questService:  qs,
		combatService: cs,
		gameData:      gd,
		logger:        zap.NewNop(),
	}
	tr := &fix66CaptureTransport{}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetCharacter("7")
	conn.SetSceneInfo(mapID, 7)
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "7", Connection: conn}
	return h, ctx, tr
}

func TestFIX66C1_NineNPCsUnmasked(t *testing.T) {
	for _, exitID := range []int{1742, 2412} {
		spec := findInstanceExitByNPC(exitID)
		if spec == nil || !spec.KeepQuests {
			t.Fatalf("exit NPC %d must have KeepQuests=true", exitID)
		}
	}

	gd := gamedata.NewManager(nil, zap.NewNop())
	var qRaws, nRaws []json.RawMessage
	for _, npcID := range []int{280, 421, 489, 929, 937, 1227, 1637} {
		nType := float64(1)
		nClass := float64(0)
		if npcID == 489 {
			nType = float64(creature.NPCTypeClassQuest)
			nClass = 4
		}
		nb, _ := json.Marshal(models.NpcTemplate{ID: int64(npcID), Name: fmt.Sprintf("NPC %d", npcID), Type: nType, ClassID: nClass, PosMapID: 9})
		nRaws = append(nRaws, nb)
		qb, _ := json.Marshal(models.QuestTemplate{ID: int64(40000 + npcID), Name: "Q", StartNPC: float64(npcID), FinishNPC: float64(npcID), Gender: 2})
		qRaws = append(qRaws, qb)
	}
	_ = gd.GetCache().LoadTable(models.TableNpc, nRaws)
	_ = gd.GetCache().LoadTable(models.TableQuest, qRaws)

	h, ctx, tr := newFix66NPCHarness(gd, nil, 9)
	for _, script := range []string{"related_quests_280", "quest_spirit_929", "view_quest_937", "farm_quests_1227"} {
		tr.calls = nil
		_, _ = h.NpcScript(ctx, []interface{}{script})
		if _, ok := tr.find("npcFuncInit"); !ok {
			t.Fatalf("%s must open real npcFuncInit", script)
		}
	}

	tr.calls = nil
	_, _ = h.NpcScript(ctx, []interface{}{"auto_spirit_929"})
	if _, ok := tr.find("npcFuncInit"); ok {
		t.Fatalf("auto_spirit_929 must stay unchanged")
	}

	tr.calls = nil
	if !h.tryHandleClassMasterClick(ctx, 7, 489) {
		t.Fatalf("tryHandleClassMasterClick must handle 489")
	}
	if _, ok := tr.find("npcFuncInit"); !ok {
		t.Fatalf("NPC 489 with quests must open npcFuncInit")
	}

	for _, menuNPC := range []int{421, 1637} {
		opts := h.prependQuestOptionIfAvailable(ctx, 7, menuNPC, []map[string]interface{}{{"label": "Existing", "func": "x"}})
		if len(opts) != 2 || opts[0]["func"] != npcInteractionFuncID(menuNPC) {
			t.Fatalf("NPC %d must prepend quest option when quests exist, got %#v", menuNPC, opts)
		}
	}

	emptyGD := gamedata.NewManager(nil, zap.NewNop())
	n489, _ := json.Marshal(models.NpcTemplate{ID: 489, Name: "Đạo Sư Thiên Khung", Type: float64(creature.NPCTypeClassQuest), ClassID: 4, PosMapID: 9})
	_ = emptyGD.GetCache().LoadTable(models.TableNpc, []json.RawMessage{n489})
	hEmpty, ctxEmpty, trEmpty := newFix66NPCHarness(emptyGD, nil, 9)
	if opts := hEmpty.prependQuestOptionIfAvailable(ctxEmpty, 7, 421, []map[string]interface{}{{"label": "Existing", "func": "x"}}); len(opts) != 1 {
		t.Fatalf("NPC 421 without quests must omit quest option, got %#v", opts)
	}
	if !hEmpty.tryHandleClassMasterClick(ctxEmpty, 7, 489) {
		t.Fatalf("tryHandleClassMasterClick must handle 489")
	}
	call, ok := trEmpty.find("onClassQuest")
	if !ok {
		t.Fatalf("NPC 489 without quests must emit onClassQuest flag 3, got %#v", trEmpty.calls)
	}
	payload, _ := call.args[0].(map[string]interface{})
	if payload["flag"] != 3 {
		t.Fatalf("NPC 489 without quests expected flag 3, got %#v", call.args)
	}
}

func TestFIX66C2_All23BossQuestsAndSubTypeFilter(t *testing.T) {
	snap, gd := loadFix66BossSnapshot(t)
	if len(snap.BossQuestIDs) != 23 {
		t.Fatalf("expected 23 boss quest IDs, got %d", len(snap.BossQuestIDs))
	}

	for _, qid := range snap.BossQuestIDs {
		qTpl := gd.GetQuest(qid)
		if qTpl == nil {
			t.Fatalf("missing quest %d in snapshot", qid)
		}
		var objs []domainquest.Objective
		for _, req := range gd.GetQuestRequire(qid) {
			if int(req.Kind) == 2 && int(req.ItemID) > 0 {
				num := int(req.Num)
				if num <= 0 {
					num = 1
				}
				objs = append(objs, domainquest.Objective{Type: domainquest.ObjectiveKillMonster, Target: int(req.ItemID), Required: num, Current: 0})
			}
		}
		if len(objs) == 0 {
			t.Fatalf("boss quest %d missing kind=2 require", qid)
		}
		qp := &domainquest.QuestProgress{ID: int64(qid), CharacterID: 7, QuestID: qid, Status: domainquest.QuestStatusActive, Objectives: objs}
		npcID := int(qTpl.StartNPC)
		npcTpl := gd.GetNPC(npcID)
		if npcTpl == nil {
			t.Fatalf("missing start NPC %d for quest %d", npcID, qid)
		}

		h, ctx, tr := newFix66NPCHarness(gd, []*domainquest.QuestProgress{qp}, int(npcTpl.PosMapID))
		handled, _, err := h.tryHandleBossQuestOverrideClick(ctx, 7, npcID)
		if err != nil || !handled {
			t.Fatalf("quest %d NPC %d not handled: handled=%v err=%v", qid, npcID, handled, err)
		}
		if isQuestBattleNPCType(creature.NPCType(npcTpl.Type)) {
			if _, ok := tr.find("onBattleStart"); !ok {
				t.Fatalf("quest %d battle NPC %d must send onBattleStart", qid, npcID)
			}
		} else {
			call, ok := tr.find("onList")
			if !ok {
				t.Fatalf("quest %d normal NPC %d must send onList", qid, npcID)
			}
			opts := call.args[3].([]map[string]interface{})
			wantFunc := fmt.Sprintf("boss_quest_battle_%d_%d", npcID, qid)
			found := false
			for _, opt := range opts {
				if opt["func"] == wantFunc {
					found = true
				}
			}
			if !found {
				t.Fatalf("quest %d NPC %d menu missing %s: %#v", qid, npcID, wantFunc, opts)
			}
			tr.calls = nil
			hWrong, ctxWrong, trWrong := newFix66NPCHarness(gd, []*domainquest.QuestProgress{qp}, int(npcTpl.PosMapID)+999)
			_, _ = hWrong.NpcScript(ctxWrong, []interface{}{wantFunc})
			if _, bad := trWrong.find("onBattleStart"); bad {
				t.Fatalf("quest %d wrong map must not start battle", qid)
			}
			h2, ctx2, tr2 := newFix66NPCHarness(gd, []*domainquest.QuestProgress{qp}, int(npcTpl.PosMapID))
			_, _ = h2.NpcScript(ctx2, []interface{}{wantFunc})
			if _, ok := tr2.find("onBattleStart"); !ok {
				t.Fatalf("quest %d script %s must start battle", qid, wantFunc)
			}
		}

		for i := range qp.Objectives {
			qp.Objectives[i].Current = qp.Objectives[i].Required
		}
		if handledDone, _, _ := h.tryHandleBossQuestOverrideClick(ctx, 7, npcID); handledDone {
			t.Fatalf("quest %d completed objectives must not trigger battle/challenge", qid)
		}
	}

	hFilter, _, _ := newFix66NPCHarness(gd, nil, 9)
	if !hFilter.questBattleMatchesNPC(1940, 1840, []int{-1}) {
		t.Fatalf("sub_type=-1 must fall through to StartNPC/FinishNPC")
	}
	if !hFilter.questBattleMatchesNPC(1940, 1840, []int{0}) {
		t.Fatalf("sub_type=0 must fall through to StartNPC/FinishNPC")
	}
	if hFilter.questBattleMatchesNPC(4589, 1126, []int{4543}) {
		t.Fatalf("positive sub_type=4543 must not match unrelated quest 4589 via questBattleMatchesNPC")
	}
}
