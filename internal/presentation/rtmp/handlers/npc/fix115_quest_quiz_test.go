// FIX_115 Part F tests: NPC 489 quest 1951 quiz (3 consecutive correct answers grant item 3791 x1).
package npc

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115QuizQuestRepo struct {
	mu       sync.Mutex
	progress map[int]*domainquest.QuestProgress
}

func (r *fix115QuizQuestRepo) Save(_ context.Context, p *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.progress[p.QuestID] = p
	return nil
}
func (r *fix115QuizQuestRepo) FindByID(context.Context, int64) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *fix115QuizQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, qid int) (*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.progress[qid], nil
}
func (r *fix115QuizQuestRepo) FindActiveByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0, len(r.progress))
	for _, qp := range r.progress {
		if qp.Status == domainquest.QuestStatusActive || qp.Status == domainquest.QuestStatusCompleted {
			out = append(out, qp)
		}
	}
	return out, nil
}
func (r *fix115QuizQuestRepo) FindCompletedByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *fix115QuizQuestRepo) FindAllByCharacter(ctx context.Context, id int64) ([]*domainquest.QuestProgress, error) {
	return r.FindActiveByCharacter(ctx, id)
}
func (r *fix115QuizQuestRepo) Update(_ context.Context, p *domainquest.QuestProgress) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.progress[p.QuestID] = p
	return nil
}
func (r *fix115QuizQuestRepo) Delete(_ context.Context, _ int64) error { return nil }
func (r *fix115QuizQuestRepo) RecordHistory(context.Context, *domainquest.QuestHistory) error {
	return nil
}
func (r *fix115QuizQuestRepo) GetCompletedQuestIDs(context.Context, int64) ([]int, error) {
	return nil, nil
}

type fix115QuizTransport struct {
	mu    sync.Mutex
	calls map[string][][]interface{}
}

func (t *fix115QuizTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.calls == nil {
		t.calls = map[string][][]interface{}{}
	}
	t.calls[method] = append(t.calls[method], args)
	return nil
}
func (t *fix115QuizTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return t.WriteCommand(ctx, method, args)
}
func (t *fix115QuizTransport) WriteResult(context.Context, int64, interface{}) error { return nil }
func (t *fix115QuizTransport) WriteError(context.Context, int64, error) error        { return nil }
func (t *fix115QuizTransport) Kind() string                                          { return "flash" }
func (t *fix115QuizTransport) Close() error                                          { return nil }
func (t *fix115QuizTransport) all(method string) [][]interface{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	cp := make([][]interface{}, len(t.calls[method]))
	copy(cp, t.calls[method])
	return cp
}
func (t *fix115QuizTransport) lastOnList() (int, string, string, []map[string]interface{}, bool) {
	calls := t.all("onList")
	if len(calls) == 0 {
		return 0, "", "", nil, false
	}
	last := calls[len(calls)-1]
	opts, _ := last[3].([]map[string]interface{})
	return last[0].(int), last[1].(string), last[2].(string), opts, true
}

type fix115PosCharRepo struct {
	*memrepo.Characters
}

func (r *fix115PosCharRepo) UpdatePosition(ctx context.Context, id int64, pos domainchar.Position) error {
	c, err := r.Characters.FindByID(ctx, id)
	if err != nil {
		return err
	}
	c.MapID = pos.MapID
	c.PosX = pos.X
	c.PosY = pos.Y
	return r.Characters.Update(ctx, c)
}

func newFix115QuizBench(t *testing.T, bagSlots int, activeQuest bool) (*Handler, *memrepo.Items, *fix115QuizQuestRepo, *fix115QuizTransport, *rtmp.RPCContext, *domainchar.Character, map[string]int) {
	t.Helper()
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawNPCs := []models.NpcTemplate{
		{ID: 489, Name: "Đạo Sư Thiên Khung", Type: 11, ClassID: 4, PosMapID: 32},
	}
	nb, _ := json.Marshal(rawNPCs)
	var nRows []json.RawMessage
	_ = json.Unmarshal(nb, &nRows)
	_ = gd.GetCache().LoadTable(models.TableNpc, nRows)

	rawMaps := []models.MapTemplate{
		{ID: 32, Name: "Map 32 Flyable", Flyable: 1, SafeX: 100, SafeY: 100},
		{ID: 10, Name: "Map 10 Ground Only", Flyable: -1, SafeX: 200, SafeY: 200},
		{ID: 11, Name: "Map 11 Flyable", Flyable: 1, SafeX: 300, SafeY: 300},
	}
	mpb, _ := json.Marshal(rawMaps)
	var mpRows []json.RawMessage
	_ = json.Unmarshal(mpb, &mpRows)
	_ = gd.GetCache().LoadTable(models.TableMap, mpRows)

	rawItems := []models.ItemTemplateTemplate{
		{ID: 3791, Name: "Biểu Tượng Thông Thái", Type: 508, Kind: 5, StackMax: 99},
	}
	ib, _ := json.Marshal(rawItems)
	var iRows []json.RawMessage
	_ = json.Unmarshal(ib, &iRows)
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, iRows)

	rawQuests := []models.QuestTemplate{
		{ID: 1951, Name: "Tái Xuất Truyền Thuyết 11-6", Type: 4, StartNPC: 489, FinishNPC: 489, MinLevel: 120, MaxLevel: 160, Gender: 2, ReqClass: "all"},
	}
	qb, _ := json.Marshal(rawQuests)
	var qRows []json.RawMessage
	_ = json.Unmarshal(qb, &qRows)
	_ = gd.GetCache().LoadTable(models.TableQuest, qRows)

	rawReq := []models.QuestRequireTemplate{
		{ID: 8335, Qid: 1951, ItemID: 3791, Num: 1, Type: 29, Kind: 1, Q: -1},
	}
	rqb, _ := json.Marshal(rawReq)
	var rqRows []json.RawMessage
	_ = json.Unmarshal(rqb, &rqRows)
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, rqRows)

	rightByPrompt := map[string]int{}
	var answers []models.AnswerTemplate
	for i := 1; i <= 6; i++ {
		prompt := fmt.Sprintf("Câu hỏi thử thách số %d?", i)
		rightByPrompt[prompt] = (i - 1) % 4
		letter := string(rune('A' + ((i - 1) % 4)))
		answers = append(answers, models.AnswerTemplate{
			ID: int64(i), T: prompt, A: "Đáp án A", B: "Đáp án B", C: "Đáp án C", D: "Đáp án D", R: letter,
		})
	}
	ab, _ := json.Marshal(answers)
	var aRows []json.RawMessage
	_ = json.Unmarshal(ab, &aRows)
	_ = gd.GetCache().LoadTable(models.TableAnswer, aRows)

	char := domainchar.NewCharacter(uuid.New(), "QuizHero", 1, 0)
	char.ID = 301
	char.Level = 130
	char.MapID = 32
	char.BagSlots = bagSlots
	charRepo := &fix115PosCharRepo{Characters: memrepo.NewCharacters(char)}
	charSvc := appchar.NewService(charRepo, logger)

	itemRepo := memrepo.NewItems()
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)

	qRepo := &fix115QuizQuestRepo{progress: map[int]*domainquest.QuestProgress{}}
	if activeQuest {
		qRepo.progress[1951] = domainquest.NewQuestProgress(char.ID, 1951, []domainquest.Objective{
			{Type: domainquest.ObjectiveCollectItem, Target: 3791, Required: 1, Current: 0},
		})
	}
	qSvc := appquest.NewService(qRepo, logger)
	qSvc.SetGameDataManager(gd)
	qSvc.SetCharacterRepository(charRepo)
	qSvc.SetItemService(itemSvc)

	sm := rtmp.NewSceneManager()
	sceneSvc := appscene.NewService(charRepo, nil, nil, nil, logger)
	sceneSvc.SetGameDataManager(gd)
	h := NewHandler(sceneSvc, charSvc, qSvc, sm, nil, logger)
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)

	tr := &fix115QuizTransport{}
	conn := rtmp.NewConnection(1, nil, nil, logger)
	conn.SetTransport(tr)
	conn.SetCharacter(strconv.FormatInt(char.ID, 10))
	conn.SetOnMapChangeCallback(func(c *rtmp.Connection, charID int64, _, newMapID int) {
		if mt := gd.GetMap(newMapID); mt != nil && int(mt.Flyable) != 1 {
			c.SetFlying(false)
		}
		h.ClearQuestQuiz(charID)
	})
	conn.SetSceneInfo(32, char.ID)
	ctx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, CharacterID: strconv.FormatInt(char.ID, 10), ConnID: 1}
	return h, itemRepo, qRepo, tr, ctx, char, rightByPrompt
}

func TestFix115_QuestQuizThreeInARowAwards3791(t *testing.T) {
	h, itemRepo, qRepo, tr, ctx, char, rightByPrompt := newFix115QuizBench(t, 60, true)

	if _, err := h.ClickNpc(ctx, []interface{}{float64(489)}); err != nil {
		t.Fatalf("ClickNpc(489) err: %v", err)
	}
	npcID, _, _, opts, ok := tr.lastOnList()
	if !ok || npcID != 489 || len(opts) != 2 {
		t.Fatalf("expected onList with 2 options on NPC 489, got ok=%v npc=%d opts=%v", ok, npcID, opts)
	}
	if opts[1]["func"] != "open_npc_interaction_489" {
		t.Fatalf("second option must open normal NPC 489 interaction, got %v", opts[1])
	}

	if _, err := h.NpcScript(ctx, []interface{}{opts[0]["func"]}); err != nil {
		t.Fatalf("start quiz err: %v", err)
	}

	seen := map[string]bool{}
	var firstTokenFunc string
	for step := 1; step <= 3; step++ {
		_, _, prompt, qOpts, ok := tr.lastOnList()
		if !ok || len(qOpts) != 4 {
			t.Fatalf("step %d: expected 4-option quiz onList, got %v", step, qOpts)
		}
		if !strings.Contains(prompt, fmt.Sprintf("Câu %d/3", step)) {
			t.Fatalf("step %d: prompt must include Câu %d/3, got %q", step, step, prompt)
		}
		base := strings.TrimSpace(strings.SplitN(prompt, "\n", 2)[1])
		if seen[base] {
			t.Fatalf("repeated question within same streak: %q", base)
		}
		seen[base] = true
		right := rightByPrompt[base]
		if step == 1 {
			firstTokenFunc = qOpts[right]["func"].(string)
		}
		if _, err := h.NpcScript(ctx, []interface{}{qOpts[right]["func"]}); err != nil {
			t.Fatalf("step %d answer err: %v", step, err)
		}
	}

	count, err := h.countBagItem(context.Background(), char.ID, 3791)
	if err != nil || count != 1 {
		t.Fatalf("expected 3791 x1 in bag, got %d err=%v", count, err)
	}
	qp := qRepo.progress[1951]
	if qp == nil || qp.Objectives[0].Current != 1 {
		t.Fatalf("expected quest 1951 progress 1/1, got %+v", qp)
	}
	if _, _, err := h.questService.CompleteQuest(context.Background(), char.ID, 1951); err != nil {
		t.Fatalf("R4: quest 1951 must be completable after earning 3791, err: %v", err)
	}
	countAfterTurnIn, _ := h.countBagItem(context.Background(), char.ID, 3791)
	if countAfterTurnIn != 0 {
		t.Fatalf("R4: completing quest 1951 must consume 3791 x1, got remaining %d", countAfterTurnIn)
	}
	if _, err := h.NpcScript(ctx, []interface{}{firstTokenFunc}); err != nil {
		t.Fatalf("replay err: %v", err)
	}
	countAfterReplay, _ := h.countBagItem(context.Background(), char.ID, 3791)
	if countAfterReplay != 0 {
		t.Fatalf("replayed token must not award extra item after turn-in, got %d", countAfterReplay)
	}
	_ = itemRepo
}

func TestFix115_QuestQuizWrongResetsStreakAndSkipsWhenOwned(t *testing.T) {
	h, itemRepo, _, tr, ctx, char, rightByPrompt := newFix115QuizBench(t, 60, true)
	_, _ = h.ClickNpc(ctx, []interface{}{float64(489)})
	_, _, _, opts, _ := tr.lastOnList()
	_, _ = h.NpcScript(ctx, []interface{}{opts[0]["func"]})

	for step := 1; step <= 2; step++ {
		_, _, prompt, qOpts, _ := tr.lastOnList()
		base := strings.TrimSpace(strings.SplitN(prompt, "\n", 2)[1])
		_, _ = h.NpcScript(ctx, []interface{}{qOpts[rightByPrompt[base]]["func"]})
	}
	_, _, prompt, qOpts, _ := tr.lastOnList()
	base := strings.TrimSpace(strings.SplitN(prompt, "\n", 2)[1])
	wrong := (rightByPrompt[base] + 1) % 4
	_, _ = h.NpcScript(ctx, []interface{}{qOpts[wrong]["func"]})

	_, _, resetPrompt, _, _ := tr.lastOnList()
	if !strings.Contains(resetPrompt, "Câu 1/3") {
		t.Fatalf("wrong answer must reset streak to Câu 1/3, got %q", resetPrompt)
	}
	if c, _ := h.countBagItem(context.Background(), char.ID, 3791); c != 0 {
		t.Fatalf("wrong answer must not grant 3791")
	}

	itemRepo.Put(&domainitem.Item{ID: 777, CharacterID: char.ID, TemplateID: 3791, ItemType: domainitem.ItemTypeQuest, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1})
	before := len(tr.all("onList"))
	_, _ = h.ClickNpc(ctx, []interface{}{float64(489)})
	if len(tr.all("onList")) != before {
		t.Fatalf("already owning 3791 must not open quiz menu again")
	}
}

func TestFix115_QuestQuizFullBagConcurrentAndReset(t *testing.T) {
	h, itemRepo, _, tr, ctx, char, rightByPrompt := newFix115QuizBench(t, 60, true)
	char.SetBagSlotNum(2)
	for i := 0; i < 60; i++ {
		itemRepo.Put(&domainitem.Item{ID: int64(100 + i), CharacterID: char.ID, TemplateID: 1000 + i, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: i, StackCount: 1})
	}
	char.BagSlots = 60
	_ = h.charService.Update(context.Background(), char)
	if _, err := h.ClickNpc(ctx, []interface{}{float64(489)}); err != nil {
		t.Fatal(err)
	}
	_, _, _, opts, _ := tr.lastOnList()
	beforeLists := len(tr.all("onList"))
	_, _ = h.NpcScript(ctx, []interface{}{opts[0]["func"]})
	if len(tr.all("onList")) != beforeLists {
		t.Fatalf("full bag before Q1 must refuse without sending question")
	}

	_ = itemRepo.Delete(context.Background(), 100)
	_, _ = h.NpcScript(ctx, []interface{}{opts[0]["func"]})
	_, _, prompt, qOpts, ok := tr.lastOnList()
	if !ok || len(qOpts) != 4 {
		t.Fatalf("after freeing bag, quiz should start; got ok=%v opts=%v note=%v", ok, qOpts, tr.all("onSystemMidMsg"))
	}
	base := strings.TrimSpace(strings.SplitN(prompt, "\n", 2)[1])
	answerFunc := qOpts[rightByPrompt[base]]["func"].(string)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() { defer wg.Done(); _, _ = h.NpcScript(ctx, []interface{}{answerFunc}) }()
	go func() { defer wg.Done(); _, _ = h.NpcScript(ctx, []interface{}{answerFunc}) }()
	wg.Wait()

	h.ClearQuestQuiz(char.ID)
	if _, _, _, _, exists := h.quizSessionPeek(char.ID); exists {
		t.Fatalf("ClearQuestQuiz must remove session from memory")
	}
}

func TestFix115_R1R2_TeleportClearsFlightAndQuiz(t *testing.T) {
	h, _, _, tr, ctx, char, rightByPrompt := newFix115QuizBench(t, 60, true)
	ctx.Connection.SetFlying(true)

	_, _ = h.ClickNpc(ctx, []interface{}{float64(489)})
	_, _, _, opts, _ := tr.lastOnList()
	_, _ = h.NpcScript(ctx, []interface{}{opts[0]["func"]})
	for step := 1; step <= 2; step++ {
		_, _, prompt, qOpts, _ := tr.lastOnList()
		base := strings.TrimSpace(strings.SplitN(prompt, "\n", 2)[1])
		_, _ = h.NpcScript(ctx, []interface{}{qOpts[rightByPrompt[base]]["func"]})
	}
	_, _, _, q3Opts, _ := tr.lastOnList()
	q3Func := q3Opts[0]["func"].(string)

	if err := h.moveCharacterToPoint(ctx, char.ID, 10, 200, 200); err != nil {
		t.Fatalf("moveCharacterToPoint to map 10 err: %v", err)
	}
	if ctx.Connection.IsFlying() {
		t.Fatalf("R1: teleporting from map 32 to non-flyable map 10 must clear flying flag")
	}
	if _, _, _, _, exists := h.quizSessionPeek(char.ID); exists {
		t.Fatalf("R2: teleporting away from map 32 must clear quiz session")
	}
	_, _ = h.NpcScript(ctx, []interface{}{q3Func})
	if c, _ := h.countBagItem(context.Background(), char.ID, 3791); c != 0 {
		t.Fatalf("R2: replaying Q3 token after teleport must not grant 3791")
	}

	h2, _, _, tr2, ctx2, char2, rightByPrompt2 := newFix115QuizBench(t, 60, true)
	ctx2.Connection.SetFlying(true)
	_, _ = h2.ClickNpc(ctx2, []interface{}{float64(489)})
	_, _, _, opts2, _ := tr2.lastOnList()
	_, _ = h2.NpcScript(ctx2, []interface{}{opts2[0]["func"]})
	_, _, prompt2, q1Opts2, _ := tr2.lastOnList()
	base2 := strings.TrimSpace(strings.SplitN(prompt2, "\n", 2)[1])
	_, _ = h2.NpcScript(ctx2, []interface{}{q1Opts2[rightByPrompt2[base2]]["func"]})

	if err := h2.moveCharacterToPoint(ctx2, char2.ID, 11, 300, 300); err != nil {
		t.Fatalf("moveCharacterToPoint to map 11 err: %v", err)
	}
	if !ctx2.Connection.IsFlying() {
		t.Fatalf("teleporting to flyable map 11 must preserve flying flag")
	}
	if _, _, _, _, exists := h2.quizSessionPeek(char2.ID); exists {
		t.Fatalf("R2: teleporting to flyable map 11 must still clear quiz session")
	}
}

type fix115MemDungeonRepo struct {
	nextID int64
}

func (r *fix115MemDungeonRepo) CreateRun(_ context.Context, _ string, _ int64, _, _ int, _, _ time.Time, _ []int64) (int64, error) {
	r.nextID++
	return r.nextID, nil
}
func (r *fix115MemDungeonRepo) ListActiveRuns(context.Context) ([]*dungeonrun.Run, error) {
	return nil, nil
}
func (r *fix115MemDungeonRepo) UpdateProgress(context.Context, int64, dungeonrun.Progress) (bool, error) {
	return true, nil
}
func (r *fix115MemDungeonRepo) MarkMemberLeft(context.Context, int64, int64) (bool, int64, bool, error) {
	return true, 0, true, nil
}
func (r *fix115MemDungeonRepo) SetLeader(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *fix115MemDungeonRepo) EndRun(context.Context, int64) (bool, error) { return true, nil }
func (r *fix115MemDungeonRepo) SetMemberPendingReward(context.Context, int64, int64, dungeonrun.PendingReward) (bool, error) {
	return true, nil
}
func (r *fix115MemDungeonRepo) SetMemberDailyReward(context.Context, int64, int64, dungeonrun.PendingReward, string) (bool, error) {
	return true, nil
}
func (r *fix115MemDungeonRepo) ListDailyRewarded(context.Context, string, string, []int64) ([]int64, error) {
	return nil, nil
}
func (r *fix115MemDungeonRepo) ClaimMemberReward(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *fix115MemDungeonRepo) RevertMemberRewardPending(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *fix115MemDungeonRepo) ListPendingRewards(context.Context, int64) ([]dungeonrun.PendingRewardRecord, error) {
	return nil, nil
}

func TestFix115_R4_DungeonEntryClearsFlightAndQuiz(t *testing.T) {
	h, _, _, tr, ctx, char, _ := newFix115QuizBench(t, 60, true)
	h.dungeonRuns = dungeonrun.NewService(&fix115MemDungeonRepo{})
	ctx.Connection.SetFlying(true)

	_, _ = h.ClickNpc(ctx, []interface{}{float64(489)})
	_, _, _, opts, _ := tr.lastOnList()
	_, _ = h.NpcScript(ctx, []interface{}{opts[0]["func"]})
	if _, _, _, _, exists := h.quizSessionPeek(char.ID); !exists {
		t.Fatalf("expected active quiz session before dungeon entry")
	}

	spec := dungeonrun.DungeonSpec{
		Key:      "test_dungeon",
		Name:     "Test Dungeon",
		EntryMap: 10,
		Duration: 10 * time.Minute,
	}
	members := []entryMember{{id: char.ID, char: char, conn: ctx.Connection}}
	if _, err := h.createRunAndTeleportMembers(ctx, char.ID, 0, spec, 1, members); err != nil {
		t.Fatalf("createRunAndTeleportMembers returned error: %v", err)
	}
	if ctx.Connection.IsFlying() {
		t.Fatalf("dungeon entry to non-flyable map 10 must clear IsFlying")
	}
	if _, _, _, _, exists := h.quizSessionPeek(char.ID); exists {
		t.Fatalf("dungeon entry away from map 32 must clear quiz session")
	}
}
