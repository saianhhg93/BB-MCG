// FIX_103 Part C E2E tests through real combat, angel, npc and quest handlers for all 4 requirement kinds and NPCs 272/280/304.
package npc_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

	appangel "mcgame-server/internal/application/angel"
	apppet "mcgame-server/internal/application/pet"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/gamedata/predef"
	angelhandler "mcgame-server/internal/presentation/rtmp/handlers/angel"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap/zaptest"
)

type angelE2EPetRepo struct {
	domainpet.Repository
	mu   sync.Mutex
	pets map[int64]*domainpet.Pet
}

func (r *angelE2EPetRepo) FindByID(_ context.Context, id int64) (*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.pets[id]
	if !ok {
		return nil, errors.New("not found")
	}
	cp := *p
	return &cp, nil
}
func (r *angelE2EPetRepo) FindByCharacterID(_ context.Context, charID int64) ([]*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*domainpet.Pet, 0)
	for _, p := range r.pets {
		if p.CharacterID == charID {
			cp := *p
			out = append(out, &cp)
		}
	}
	return out, nil
}
func (r *angelE2EPetRepo) FindActiveByCharacterID(_ context.Context, charID int64) (*domainpet.Pet, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, p := range r.pets {
		if p.CharacterID == charID && p.ClientState() == int(domainpet.PetStateBattle) {
			cp := *p
			return &cp, nil
		}
	}
	return nil, nil
}
func (r *angelE2EPetRepo) Save(_ context.Context, p *domainpet.Pet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *p
	r.pets[p.ID] = &cp
	return nil
}
func (r *angelE2EPetRepo) Update(_ context.Context, p *domainpet.Pet) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	cp := *p
	r.pets[p.ID] = &cp
	return nil
}
func (r *angelE2EPetRepo) Delete(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.pets, id)
	return nil
}

func loadAngelE2EGameData(t *testing.T, gd *gamedata.Manager) {
	t.Helper()
	var rawQ []json.RawMessage
	for _, q := range []models.QuestTemplate{
		{ID: 9017, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-1", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 272, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all", StartText: "Diệt 10 quái!"},
		{ID: 9013, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-1", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 280, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all", StartText: "Bắt 1 pet!"},
		{ID: 9006, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-2", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 304, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all", StartText: "Nộp 1 Thăng Tinh!"},
		{ID: 9000, Name: "Thiên Sứ Hạ Phàm", Type: 12, SubType: "12-3", MinLevel: 20, MaxLevel: 160, StartNPC: -1, FinishNPC: 304, AwardExpRe: -1, MoneyNum: 0, MoneyType: 2, Gender: 2, ReqClass: "all", StartText: "Nộp 2 Liệt Văn!"},
	} {
		b, _ := json.Marshal(q)
		rawQ = append(rawQ, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuest, rawQ)

	var rawReq []json.RawMessage
	for _, r := range []models.QuestRequireTemplate{
		{ID: 1, Qid: 9017, Kind: 2, Type: 12, ItemID: 78, Num: 10, Q: 1},
		{ID: 2, Qid: 9013, Kind: 3, Type: 12, ItemID: 7, Num: 1, Q: 1},
		{ID: 3, Qid: 9006, Kind: 1, Type: 29, ItemID: 5, Num: 1, Q: -1},
		{ID: 4, Qid: 9000, Kind: 1, Type: 29, ItemID: 49, Num: 2, Q: -1},
	} {
		b, _ := json.Marshal(r)
		rawReq = append(rawReq, b)
	}
	_ = gd.GetCache().LoadTable(models.TableQuestRequire, rawReq)

	var rawNPC []json.RawMessage
	for _, n := range []models.NpcTemplate{
		{ID: 104, Name: "Eva", Type: 1, PosMapID: 22},
		{ID: 272, Name: "Tộc Trưởng Bối Tư", Type: 1, PosMapID: 9},
		{ID: 280, Name: "Tiệm Pet Tôn Lệ", Type: 2, ShopID: 43, PosMapID: 9},
		{ID: 304, Name: "Tiệm Trang Sức Khả Vi Nhi", Type: 2, ShopID: 27, PosMapID: 9},
	} {
		b, _ := json.Marshal(n)
		rawNPC = append(rawNPC, b)
	}
	_ = gd.GetCache().LoadTable(models.TableNpc, rawNPC)

	var rawItems []json.RawMessage
	for _, it := range []models.ItemTemplateTemplate{
		{ID: 5, Name: "Thăng Tinh Thạch", Kind: 5, StackMax: 99999},
		{ID: 16, Name: "Kim Cương", Kind: 6, StackMax: 99999},
		{ID: 49, Name: "Liệt Văn Xảo Thạch", Kind: 5, StackMax: 99999},
		{ID: 4673, Name: "Mảnh Vụn Ấn Thạch", Kind: 5, StackMax: 99999},
	} {
		b, _ := json.Marshal(it)
		rawItems = append(rawItems, b)
	}
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, rawItems)

	var rawCreatures []json.RawMessage
	for _, c := range []models.CreatureTemplate{
		{ID: 7, Name: "Slime", UseLv: 1},
		{ID: 78, Name: "Wild Wolf", UseLv: 20},
	} {
		b, _ := json.Marshal(c)
		rawCreatures = append(rawCreatures, b)
	}
	_ = gd.GetCache().LoadTable(models.TableCreature, rawCreatures)
}

func TestFIX103C_NPC272_280_304_TurnInDialogsAndShopFallback(t *testing.T) {
	d := newDungeonTrip(t, 9, 1)
	loadAngelE2EGameData(t, d.gd)
	d.charRepo.chars[1].Level = 50
	d.charRepo.chars[1].BagSlotNum = 30

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	logger := zaptest.NewLogger(t)
	daily := newZLMemDaily()
	angelSvc := appangel.NewService(appangel.Deps{
		Data: d.gd, Quests: d.questRepo, Daily: daily, NowFn: func() time.Time { return now }, Roll: func(int) int { return 0 }, Logger: logger,
	})
	angelSvc.SetEncounterRate(100)
	d.questSvc.SetAngelQuestGate(angelSvc)
	angelH := angelhandler.NewHandler(angelhandler.Deps{
		Angel: angelSvc, Quests: d.questSvc, Callbacks: d.questH, Battles: d.combatH, Data: d.gd, Server: d.srv, Logger: logger,
	})
	d.npcH.SetAngelBlessing(angelH)

	ctx := d.ctx(1)

	if _, err := d.npcH.ClickNpc(ctx, []interface{}{float64(304)}); err != nil {
		t.Fatal(err)
	}
	if !sawDTMsg(d.spies[1], "onOpenShop") && !sawDTMsg(d.spies[1], "openShopById") {
		t.Fatalf("NPC 304 without active quest must open shop directly, got %v", dtMsgMethods(d.spies[1]))
	}

	d.spies[1].msgs = nil
	qp304 := domainquest.NewQuestProgress(1, 9000, d.questSvc.GetInitialObjectives(9000))
	_ = d.questRepo.Save(ctx.Context, qp304)
	stone := domainitem.NewItem(1, 49, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	stone.StackCount = 2
	_ = d.itemRepo.Create(ctx.Context, stone)
	if _, err := d.npcH.ClickNpc(ctx, []interface{}{float64(304)}); err != nil {
		t.Fatal(err)
	}
	if !sawDTMsg(d.spies[1], "npcFuncInit") {
		t.Fatalf("NPC 304 with active quest 9000 must open npcFuncInit, got %v", dtMsgMethods(d.spies[1]))
	}
	res, err := d.questH.FinishQuest(ctx, []interface{}{float64(9000)})
	if err != nil {
		t.Fatal(err)
	}
	if m, _ := res.(map[string]interface{}); m["flag"] != true {
		t.Fatalf("FinishQuest(9000) failed: %#v", res)
	}
	wantMoney := int64(math.Round(float64(predef.BasicGetMoney[50]) * 2.0))
	if d.charRepo.chars[1].MoneyBind != wantMoney || d.charRepo.chars[1].Money != 0 {
		t.Fatalf("FinishQuest(9000) must pay moneyBind=%d money=0, got moneyBind=%d money=%d", wantMoney, d.charRepo.chars[1].MoneyBind, d.charRepo.chars[1].Money)
	}

	d.spies[1].msgs = nil
	qp272 := domainquest.NewQuestProgress(1, 9017, d.questSvc.GetInitialObjectives(9017))
	qp272.Objectives[0].Current = 10
	_ = d.questRepo.Save(ctx.Context, qp272)
	if _, err := d.npcH.ClickNpc(ctx, []interface{}{float64(272)}); err != nil {
		t.Fatal(err)
	}
	if !sawDTMsg(d.spies[1], "npcFuncInit") {
		t.Fatalf("NPC 272 with active quest 9017 must open npcFuncInit, got %v", dtMsgMethods(d.spies[1]))
	}

	d.spies[1].msgs = nil
	qp280 := domainquest.NewQuestProgress(1, 9013, d.questSvc.GetInitialObjectives(9013))
	_ = d.questRepo.Save(ctx.Context, qp280)
	if _, err := d.npcH.ClickNpc(ctx, []interface{}{float64(280)}); err != nil {
		t.Fatal(err)
	}
	if !sawDTMsg(d.spies[1], "onList") {
		t.Fatalf("NPC 280 must open onList menu, got %v", dtMsgMethods(d.spies[1]))
	}
	d.spies[1].msgs = nil
	if _, err := d.npcH.NpcScript(ctx, []interface{}{"related_quests_280"}); err != nil {
		t.Fatal(err)
	}
	if !sawDTMsg(d.spies[1], "npcFuncInit") {
		t.Fatalf("related_quests_280 must open npcFuncInit, got %v", dtMsgMethods(d.spies[1]))
	}
}

func TestFIX103C_FourRequirementTypesEndToEnd(t *testing.T) {
	d := newDungeonTrip(t, 9, 1)
	loadAngelE2EGameData(t, d.gd)
	d.charRepo.chars[1].Level = 50
	d.charRepo.chars[1].BagSlotNum = 30
	petRepo := &angelE2EPetRepo{pets: map[int64]*domainpet.Pet{
		101: {ID: 101, CharacterID: 1, TemplateID: 7, Name: "Slime", Level: 10, GrowRate: 1.2, Property: map[string]interface{}{"state": int(domainpet.PetStateRest)}},
	}}
	petSvc := apppet.NewService(petRepo, zaptest.NewLogger(t))
	petSvc.SetGameDataManager(d.gd)
	d.questSvc.SetPetService(petSvc)
	d.questH.SetPetService(petSvc)

	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	rollQueue := []int{}
	angelSvc := appangel.NewService(appangel.Deps{
		Data: d.gd, Quests: d.questRepo, Daily: newZLMemDaily(), NowFn: func() time.Time { return now },
		Roll: func(int) int {
			if len(rollQueue) == 0 {
				return 0
			}
			v := rollQueue[0]
			rollQueue = rollQueue[1:]
			return v
		},
		Logger: zaptest.NewLogger(t),
	})
	angelSvc.SetEncounterRate(100)
	d.questSvc.SetAngelQuestGate(angelSvc)
	angelH := angelhandler.NewHandler(angelhandler.Deps{
		Angel: angelSvc, Quests: d.questSvc, Callbacks: d.questH, Battles: d.combatH, Data: d.gd, Server: d.srv, Logger: zaptest.NewLogger(t),
	})
	d.npcH.SetAngelBlessing(angelH)
	ctx := d.ctx(1)

	runStep := func(name string, tierRoll, idxRoll, wantQID int, moneyMul float64, prep func(), check func()) {
		t.Helper()
		t.Run(name, func(t *testing.T) {
			d.spies[1].msgs = nil
			d.charRepo.chars[1].Money = 0
			d.charRepo.chars[1].MoneyBind = 0
			rollQueue = []int{tierRoll, idxRoll}
			angelSvc.OnWildBattleVictory(ctx.Context, []int64{1}, []int{50})
			angelH.AfterBattle(ctx.Context, 1)
			if !sawDTMsg(d.spies[1], "onList") {
				t.Fatalf("expected Eva onList callback, got %v", dtMsgMethods(d.spies[1]))
			}
			d.spies[1].msgs = nil
			if _, err := d.npcH.NpcScript(ctx, []interface{}{fmt.Sprintf("angel_accept_%d", wantQID)}); err != nil {
				t.Fatal(err)
			}
			if !sawDTMsg(d.spies[1], "onAddChaQuest") {
				t.Fatalf("expected onAddChaQuest after accepting %d, got %v", wantQID, dtMsgMethods(d.spies[1]))
			}
			if prep != nil {
				prep()
			}
			d.spies[1].msgs = nil
			res, err := d.questH.FinishQuest(ctx, []interface{}{float64(wantQID)})
			if err != nil {
				t.Fatal(err)
			}
			if m, _ := res.(map[string]interface{}); m["flag"] != true {
				t.Fatalf("FinishQuest(%d) failed: %#v", wantQID, res)
			}
			wantMoney := int64(math.Round(float64(predef.BasicGetMoney[50]) * moneyMul))
			if d.charRepo.chars[1].MoneyBind != wantMoney || d.charRepo.chars[1].Money != 0 {
				t.Fatalf("quest %d: got moneyBind=%d money=%d, want %d/0", wantQID, d.charRepo.chars[1].MoneyBind, d.charRepo.chars[1].Money, wantMoney)
			}
			if !sawDTMsg(d.spies[1], "onAddMoney") {
				t.Fatalf("quest %d: expected onAddMoney callback, got %v", wantQID, dtMsgMethods(d.spies[1]))
			}
			if check != nil {
				check()
			}
		})
	}

	runStep("kill_10_monsters_9017", 0, 1, 9017, 0.5, func() {
		for i := 0; i < 10; i++ {
			_, _ = d.questSvc.OnMonsterKilled(ctx.Context, 1, 78)
		}
	}, nil)

	runStep("submit_pet_9013", 0, 0, 9013, 0.5, nil, func() {
		if _, ok := petRepo.pets[101]; ok {
			t.Fatal("submitted pet 101 must be deleted")
		}
		if !sawDTMsg(d.spies[1], "onDelPet") {
			t.Fatalf("expected onDelPet callback, got %v", dtMsgMethods(d.spies[1]))
		}
	})

	runStep("submit_liet_van_9000", 95, 0, 9000, 2.0, func() {
		it := domainitem.NewItem(1, 49, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
		it.StackCount = 2
		_ = d.itemRepo.Create(ctx.Context, it)
	}, func() {
		if !sawDTMsg(d.spies[1], "onAddItem") {
			t.Fatalf("expected onAddItem callback for 12-3 rewards, got %v", dtMsgMethods(d.spies[1]))
		}
	})

	now = now.Add(24 * time.Hour)
	runStep("submit_thang_tinh_9006", 75, 0, 9006, 1.0, func() {
		it := domainitem.NewItem(1, 5, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
		it.StackCount = 1
		_ = d.itemRepo.Create(ctx.Context, it)
	}, func() {
		if !sawDTMsg(d.spies[1], "onAddItem") {
			t.Fatalf("expected onAddItem callback for 12-2 rewards, got %v", dtMsgMethods(d.spies[1]))
		}
	})
}

func sawDTMsg(spy *dtSpyTransport, method string) bool {
	if spy == nil {
		return false
	}
	spy.mu.Lock()
	defer spy.mu.Unlock()
	for _, m := range spy.msgs {
		if m.method == method {
			return true
		}
	}
	return false
}

func dtMsgMethods(spy *dtSpyTransport) []string {
	if spy == nil {
		return nil
	}
	spy.mu.Lock()
	defer spy.mu.Unlock()
	out := make([]string, 0, len(spy.msgs))
	for _, m := range spy.msgs {
		out = append(out, m.method)
	}
	return out
}
