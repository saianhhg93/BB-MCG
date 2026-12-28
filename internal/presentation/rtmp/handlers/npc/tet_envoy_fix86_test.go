// FIX_86 Part C handler tests for NPC 243 (New Year Envoy) menu, map guard, grace period, and outside-event behavior.
package npc

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	appfestival "mcgame-server/internal/application/festival"
	appitem "mcgame-server/internal/application/item"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type npcTetCharRepo struct {
	char *domainchar.Character
}

func (r *npcTetCharRepo) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	cp := *r.char
	return &cp, nil
}
func (r *npcTetCharRepo) FindByAccountID(_ context.Context, _ uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *npcTetCharRepo) FindByMapID(_ context.Context, _ int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *npcTetCharRepo) FindByName(_ context.Context, _ string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *npcTetCharRepo) Create(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.char = &cp
	return nil
}
func (r *npcTetCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	cp := *c
	r.char = &cp
	return nil
}
func (r *npcTetCharRepo) Delete(_ context.Context, _ int64) error                { return nil }
func (r *npcTetCharRepo) ExistsByName(_ context.Context, _ string) (bool, error) { return false, nil }
func (r *npcTetCharRepo) UpdatePosition(_ context.Context, _ int64, _ domainchar.Position) error {
	return nil
}
func (r *npcTetCharRepo) UpdateStats(_ context.Context, _ int64, _, _, _ int) error { return nil }
func (r *npcTetCharRepo) SpendVigor(_ context.Context, _ int64, _ int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type npcTetQuestRepo struct {
	completed []int
}

func (r *npcTetQuestRepo) Save(_ context.Context, _ *domainquest.QuestProgress) error { return nil }
func (r *npcTetQuestRepo) FindByID(_ context.Context, _ int64) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *npcTetQuestRepo) FindByCharacterAndQuest(_ context.Context, _ int64, _ int) (*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *npcTetQuestRepo) FindActiveByCharacter(_ context.Context, _ int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *npcTetQuestRepo) FindCompletedByCharacter(_ context.Context, _ int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *npcTetQuestRepo) FindAllByCharacter(_ context.Context, _ int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}
func (r *npcTetQuestRepo) Update(_ context.Context, _ *domainquest.QuestProgress) error { return nil }
func (r *npcTetQuestRepo) Delete(_ context.Context, _ int64) error                      { return nil }
func (r *npcTetQuestRepo) RecordHistory(_ context.Context, _ *domainquest.QuestHistory) error {
	return nil
}
func (r *npcTetQuestRepo) GetCompletedQuestIDs(_ context.Context, _ int64) ([]int, error) {
	return r.completed, nil
}

type npcTetLimiter struct{}

func (npcTetLimiter) ConsumeDailyUse(_ context.Context, _ int64, _ int, _ time.Time, _ int) (bool, error) {
	return true, nil
}
func (npcTetLimiter) RefundDailyUse(_ context.Context, _ int64, _ int, _ time.Time, _ int) error {
	return nil
}

func newTetEnvoyTestHandler(t *testing.T, now time.Time, mapID int, qRepo *npcTetQuestRepo) (*Handler, *appfestival.Service, *npcTetCharRepo, *infrartmp.RPCContext) {
	t.Helper()
	logger := zaptest.NewLogger(t)
	gd := gamedata.NewManager(nil, logger)

	rawNPC, _ := json.Marshal(models.NpcTemplate{ID: 243, Name: "Sứ Giả Năm Mới", PosMapID: 9, ShopID: 72, Type: 1, OnServiceText: "Chúc mừng năm mới!"})
	_ = gd.GetCache().LoadTable(models.TableNpc, []json.RawMessage{rawNPC})
	rawMap, _ := json.Marshal(models.MapTemplate{ID: 40, Name: "Thiên Lục Châu", T: 1})
	_ = gd.GetCache().LoadTable(models.TableMap, []json.RawMessage{rawMap})
	rawCr, _ := json.Marshal(models.CreatureTemplate{ID: 43, Name: "Độc Nhãn Ốc Đảo"})
	_ = gd.GetCache().LoadTable(models.TableCreature, []json.RawMessage{rawCr})
	rawMC, _ := json.Marshal(models.MapCreatureTemplate{Mid: 40, Cid: 43})
	_ = gd.GetCache().LoadTable(models.TableMapCreature, []json.RawMessage{rawMC})
	rawQuests := make([]json.RawMessage, 0, 5)
	for _, q := range []models.QuestTemplate{
		{ID: 1686, MinLevel: 25, MaxLevel: 34, MoneyNum: 500, MoneyType: 1},
		{ID: 1687, MinLevel: 35, MaxLevel: 44, MoneyNum: 700, MoneyType: 3},
		{ID: 1688, MinLevel: 45, MaxLevel: 54, MoneyNum: 1000, MoneyType: 3},
		{ID: 1689, MinLevel: 55, MaxLevel: 160, MoneyNum: 1500, MoneyType: 3},
		{ID: 5417, Name: "Làm Thiệp Năm Mới", Type: 6, Gender: 2, MinLevel: 50, MaxLevel: 200, StartNPC: 243, FinishNPC: 243},
	} {
		b, _ := json.Marshal(q)
		rawQuests = append(rawQuests, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, rawQuests)

	char := domainchar.NewCharacter(uuid.New(), "EnvoyTester", 1, 1)
	char.ID, char.Level, char.MapID, char.BagSlotNum = 1, 50, mapID, 30
	charRepo := &npcTetCharRepo{char: char}
	itemSvc := appitem.NewService(nil, logger)
	itemSvc.SetCharacterRepository(charRepo)
	itemSvc.SetGameDataManager(gd)

	if qRepo == nil {
		qRepo = &npcTetQuestRepo{}
	}
	questSvc := appquest.NewService(qRepo, logger)
	questSvc.SetGameDataManager(gd)
	questSvc.SetCharacterRepository(charRepo)

	festSvc := appfestival.NewService(charRepo, itemSvc, nil, gd, npcTetLimiter{}, nil, appfestival.DefaultTetConfig(), logger)
	festSvc.SetNowFunc(func() time.Time { return now })

	h := NewHandler(nil, nil, questSvc, nil, nil, logger)
	h.SetGameDataManager(gd)
	h.SetItemService(itemSvc)
	h.SetFestivalService(festSvc)

	conn := infrartmp.NewConnection(1, nil, nil, logger)
	conn.SetSceneInfo(mapID, 1)
	ctx := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: conn}
	return h, festSvc, charRepo, ctx
}

func TestFIX86C_TetEnvoyOutsideEventFallsThrough(t *testing.T) {
	outside := time.Date(2027, 1, 29, 12, 0, 0, 0, gametime.ICT)

	hWithQuest, _, _, ctxWith := newTetEnvoyTestHandler(t, outside, 9, &npcTetQuestRepo{})
	interWith := hWithQuest.buildNPCInteractionData(ctxWith.Context, 1, 243)
	if !interWith.hasQuest {
		t.Fatal("expected available quest 5417 on NPC 243")
	}
	if hWithQuest.tryHandleTetEnvoyClick(ctxWith, 1, 243) {
		t.Fatal("outside event with quest, NPC 243 must fall through to npcFuncInit")
	}
	if _, err := hWithQuest.ClickNpc(ctxWith, []interface{}{float64(243)}); err != nil {
		t.Fatalf("ClickNpc outside event with quest returned err: %v", err)
	}

	hNoQuest, _, _, ctxNo := newTetEnvoyTestHandler(t, outside, 9, &npcTetQuestRepo{completed: []int{5417}})
	interNo := hNoQuest.buildNPCInteractionData(ctxNo.Context, 1, 243)
	if interNo.hasQuest || interNo.directShopID != 72 {
		t.Fatalf("expected no quest and directShopID=72, got hasQuest=%v shop=%d", interNo.hasQuest, interNo.directShopID)
	}
	if hNoQuest.tryHandleTetEnvoyClick(ctxNo, 1, 243) {
		t.Fatal("outside event without quest, NPC 243 must fall through to direct shop 72")
	}
	if _, err := hNoQuest.ClickNpc(ctxNo, []interface{}{float64(243)}); err != nil {
		t.Fatalf("ClickNpc outside event without quest returned err: %v", err)
	}
}

func TestFIX86C_TetEnvoyWrongMapNpcScriptRejected(t *testing.T) {
	h, _, charRepo, ctx := newTetEnvoyTestHandler(t, time.Date(2027, 2, 1, 12, 0, 0, 0, gametime.ICT), 3, nil)
	if _, err := h.NpcScript(ctx, []interface{}{"tet_lucky_money"}); err != nil {
		t.Fatalf("NpcScript returned unexpected err: %v", err)
	}
	if charRepo.char.GoldBind != 0 {
		t.Fatalf("direct NpcScript from map 3 must not grant goldBind, got %d", charRepo.char.GoldBind)
	}
}

func TestFIX86C_TetEnvoyGracePeriodAndRules(t *testing.T) {
	graceTime := time.Date(2027, 2, 22, 12, 0, 0, 0, gametime.ICT)
	h, festSvc, _, ctx := newTetEnvoyTestHandler(t, graceTime, 9, nil)
	if !festSvc.IsEventOpen() || festSvc.IsLuckyMoneyOpen() {
		t.Fatalf("grace period expected IsEventOpen=true IsLuckyMoneyOpen=false, got %v/%v", festSvc.IsEventOpen(), festSvc.IsLuckyMoneyOpen())
	}
	text := festSvc.BuildRulesText()
	for _, want := range []string{"30/01/2027", "20/02/2027", "23/02/2027", "5 lần/ngày", "100 Kẹo Ngưu Ngưu", "Độc Nhãn Ốc Đảo", "Thiên Lục Châu", "không phân theo cấp người chơi"} {
		if !strings.Contains(text, want) {
			t.Fatalf("rules text missing %q:\n%s", want, text)
		}
	}
	if !h.tryHandleTetEnvoyClick(ctx, 1, 243) {
		t.Fatal("during grace period, NPC 243 click must be handled")
	}
}
