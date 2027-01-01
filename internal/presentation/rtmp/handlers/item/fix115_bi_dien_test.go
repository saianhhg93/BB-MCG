// FIX_115 Part A handler tests: Bí Điển free/paid unlock, no-bypass UseMultiItem, rollback on consume failure, and full Flash/H5 craft chain.
package item

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	appmystre "mcgame-server/internal/application/mysterytreasure"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	mysHandlerPkg "mcgame-server/internal/presentation/rtmp/handlers/mysterytreasure"
	"mcgame-server/internal/testsupport/memrepo"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type fix115FailingDeleteRepo struct {
	*memrepo.Items
	failDelete bool
}

func (r *fix115FailingDeleteRepo) Delete(ctx context.Context, id int64) error {
	if r.failDelete {
		return errors.New("db delete failure")
	}
	return r.Items.Delete(ctx, id)
}

func newFix115BiDienBench(t *testing.T, protocol string, gold int64, failDelete bool) (*Handler, *appitem.Service, *appmystre.Service, *memrepo.Items, *fix115FailingDeleteRepo, *fix44Transport, *rtmp.RPCContext, *memrepo.Characters) {
	t.Helper()
	logger := zap.NewNop()
	gd := gamedata.NewManager(nil, logger)

	rawItems := []models.ItemTemplateTemplate{
		{ID: 6306, Name: "Bí Điển Thần Binh Cấp 1", Type: 500, ReqLevel: 50, StackMax: 99, Description: "Kiến thức bí truyền còn sót lại, một khi sử dụng thì sẽ tự tiêu hủy và kích hoạt 1 Bí Bảo 3 sao cấp 1"},
		{ID: 6318, Name: "Bí Điển Pháp Sức Cấp 1", Type: 500, ReqLevel: 50, StackMax: 99, Description: "kích hoạt 1 Bí Bảo 3 sao cấp 1"},
		{ID: 6324, Name: "Bí Điển Cổ Tịch Cấp 1", Type: 500, ReqLevel: 50, StackMax: 99, Description: "kích hoạt 1 Bí Bảo 3 sao cấp 1"},
		{ID: 6372, Name: "Bí Điển Thần Binh Cấp 1【Tốn Phí】", Type: 500, ReqLevel: 50, StackMax: 99, Description: "Cần tiêu phí 1320 vàng để mở"},
		{ID: 5042, Name: "Công thức Thần Binh 1", Type: 516, ReqLevel: 50, StackMax: 99},
		{ID: 7, Name: "Kim Loại", Type: 601, Kind: 6, StackMax: 999},
		{ID: 16, Name: "Kim Cương", Type: 600, Kind: 6, StackMax: 999},
		{ID: 18, Name: "Gỗ", Type: 602, Kind: 6, StackMax: 999},
		{ID: 22, Name: "Ngọc", Type: 603, Kind: 6, StackMax: 999},
		{ID: 25, Name: "Vải Thô", Type: 604, Kind: 6, StackMax: 999},
		{ID: 27, Name: "Lông Thú", Type: 605, Kind: 6, StackMax: 999},
	}
	ib, _ := json.Marshal(rawItems)
	var iRows []json.RawMessage
	_ = json.Unmarshal(ib, &iRows)
	if err := gd.GetCache().LoadTable(models.TableItemTemplate, iRows); err != nil {
		t.Fatalf("load items: %v", err)
	}

	rawMystre := []models.MystreTemplate{
		{ID: 1001, Kind: 1, Level: 1, Star: 3, Name: "Thần Binh 3 Sao A"},
		{ID: 1002, Kind: 1, Level: 1, Star: 3, Name: "Thần Binh 3 Sao B"},
		{ID: 1003, Kind: 1, Level: 1, Star: 2, Name: "Thần Binh 2 Sao"},
		{ID: 4001, Kind: 4, Level: 1, Star: 3, Name: "Pháp Sức 3 Sao"},
		{ID: 3001, Kind: 3, Level: 1, Star: 3, Name: "Cổ Tịch 3 Sao"},
	}
	mb, _ := json.Marshal(rawMystre)
	var mRows []json.RawMessage
	_ = json.Unmarshal(mb, &mRows)
	if err := gd.GetCache().LoadTable(models.TableMystre, mRows); err != nil {
		t.Fatalf("load mystre: %v", err)
	}

	rawRecipes := []models.MystreRecipeTemplate{
		{ID: 1, Level: 1, St: "16-1-1", T1: 7, Q1: 2, N1: 1, T2: 18, Q2: 2, N2: 1, T3: 22, Q3: 2, N3: 1, T4: 25, Q4: 2, N4: 1, T5: 27, Q5: 2, N5: 1, T6: 16, Q6: 0, N6: 1},
	}
	rb, _ := json.Marshal(rawRecipes)
	var rRows []json.RawMessage
	_ = json.Unmarshal(rb, &rRows)
	if err := gd.GetCache().LoadTable(models.TableMystreRecipe, rRows); err != nil {
		t.Fatalf("load recipes: %v", err)
	}

	char := domainchar.NewCharacter(uuid.New(), "MysHero", 1, 0)
	char.ID = 88
	char.Level = 60
	char.Gold = gold
	char.BagSlots = 60
	charRepo := memrepo.NewCharacters(char)
	charRepoPtr := charRepo

	baseItems := memrepo.NewItems()
	itemRepo := &fix115FailingDeleteRepo{Items: baseItems, failDelete: failDelete}
	itemSvc := appitem.NewService(itemRepo, logger)
	itemSvc.SetGameDataManager(gd)
	itemSvc.SetCharacterRepository(charRepo)
	charSvc := appchar.NewService(charRepo, logger)

	mysSvc := appmystre.NewService(memrepo.NewFeatures(), logger)
	mysSvc.SetGameData(gd)
	mysSvc.SetItemBag(itemSvc)
	mysSvc.SetRandIntn(func(int) int { return 0 })
	itemSvc.SetMysteryCodexUnlocker(mysSvc)

	h := NewHandler(itemSvc, nil, charSvc, nil, gd, logger)
	h.SetMysteryTreasureService(mysSvc)
	h.sendCallbackFn = nil

	tr := &fix44Transport{kind: protocol}
	conn := rtmp.NewConnection(1, nil, nil, logger)
	conn.SetTransport(tr)
	conn.SetCharacter(strconv.FormatInt(char.ID, 10))
	ctx := &rtmp.RPCContext{Context: context.Background(), Connection: conn, CharacterID: strconv.FormatInt(char.ID, 10), ConnID: 1}
	return h, itemSvc, mysSvc, baseItems, itemRepo, tr, ctx, charRepoPtr
}

func TestFix115_BiDienFreeUnlocksAndSwapsPhapSucCoTich(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		h, _, mys, items, _, tr, ctx, _ := newFix115BiDienBench(t, protocol, 0, false)
		s6306 := &domainitem.Item{ID: 10, CharacterID: 88, TemplateID: 6306, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
		s6318 := &domainitem.Item{ID: 11, CharacterID: 88, TemplateID: 6318, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1}
		s6324 := &domainitem.Item{ID: 12, CharacterID: 88, TemplateID: 6324, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 2, StackCount: 1}
		items.Put(s6306)
		items.Put(s6318)
		items.Put(s6324)

		for _, id := range []int64{10, 11, 12} {
			res, err := h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(id)})
			if err != nil {
				t.Fatalf("use %d err: %v", id, err)
			}
			if m, ok := res.(map[string]interface{}); !ok || m["success"] != true {
				t.Fatalf("use %d failed: %v", id, res)
			}
		}

		st, _ := mys.Load(context.Background(), 88)
		if st.MysBook["1"]["1001"] != 1001 || st.MysBook["4"]["4001"] != 4001 || st.MysBook["3"]["3001"] != 3001 {
			t.Fatalf("unexpected MysBook: %+v", st.MysBook)
		}
		if len(tr.all("updateMysTreBook")) != 3 {
			t.Fatalf("expected 3 updateMysTreBook pushes, got %d", len(tr.all("updateMysTreBook")))
		}
		if len(tr.all("onUPP")) == 0 || len(tr.all("onInitViewProp")) == 0 {
			t.Fatalf("expected onUPP and onInitViewProp pushes, got upp=%d ivp=%d", len(tr.all("onUPP")), len(tr.all("onInitViewProp")))
		}
		msgs := tr.all("onSystemMidMsgOrNote")
		foundName := false
		for _, call := range msgs {
			if len(call) > 0 {
				if s, ok := call[0].(string); ok && strings.Contains(s, "Thần Binh 3 Sao A") {
					foundName = true
				}
			}
		}
		if !foundName {
			t.Fatalf("expected message containing Bí Bảo name, got %v", msgs)
		}
		if _, err := items.FindByID(context.Background(), 10); err == nil {
			t.Fatalf("6306 must be consumed after unlock")
		}
	})
}

func TestFix115_BiDienPaidChargesGoldAndRefusesCompleteOrMultiBypass(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		h, _, mys, items, _, tr, ctx, charRepo := newFix115BiDienBench(t, protocol, 2000, false)
		paid := &domainitem.Item{ID: 20, CharacterID: 88, TemplateID: 6372, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 2}
		items.Put(paid)

		_, err := h.UseMultiItem(ctx, []interface{}{float64(0), float64(0), float64(paid.ID), float64(2)})
		if err != nil {
			t.Fatalf("UseMultiItem err: %v", err)
		}
		if c, _ := charRepo.FindByID(context.Background(), 88); c.Gold != 2000 || len(tr.all("usePackageByMoney")) != 1 {
			t.Fatalf("UseMultiItem must route to confirm dialog without charging yet: gold=%d confirms=%v", c.Gold, tr.all("usePackageByMoney"))
		}
		confirm := tr.all("usePackageByMoney")[0]
		if confirm[0] != "gold" || confirm[1] != float64(1320) || confirm[2] != float64(paid.CalculateSID()) {
			t.Fatalf("unexpected confirm payload: %v", confirm)
		}

		res, err := h.OnUsePackageByMoney(ctx, []interface{}{float64(paid.CalculateSID())})
		if err != nil || res != true {
			t.Fatalf("OnUsePackageByMoney failed: res=%v err=%v", res, err)
		}
		if c, _ := charRepo.FindByID(context.Background(), 88); c.Gold != 680 {
			t.Fatalf("expected gold 680 after charging 1320, got %d", c.Gold)
		}
		after, _ := items.FindByID(context.Background(), paid.ID)
		if after == nil || after.StackCount != 1 {
			t.Fatalf("expected 1 paid scroll left, got %+v", after)
		}

		_, _ = h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(paid.ID)})
		if len(tr.all("usePackageByMoney")) != 1 {
			t.Fatalf("insufficient gold must not send confirm dialog")
		}
		if c, _ := charRepo.FindByID(context.Background(), 88); c.Gold != 680 {
			t.Fatalf("insufficient gold must not deduct")
		}

		c, _ := charRepo.FindByID(context.Background(), 88)
		c.Gold = 5000
		_ = charRepo.Update(context.Background(), c)
		st, _ := mys.Load(context.Background(), 88)
		st.MysBook["1"]["1002"] = 1002
		_ = mys.Save(context.Background(), 88, st)

		_, _ = h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(paid.ID)})
		if len(tr.all("usePackageByMoney")) != 1 {
			t.Fatalf("already-unlocked paid Bi Dien must refuse BEFORE confirm dialog")
		}
		if c2, _ := charRepo.FindByID(context.Background(), 88); c2.Gold != 5000 {
			t.Fatalf("already-unlocked paid Bi Dien must not charge gold")
		}
		after2, _ := items.FindByID(context.Background(), paid.ID)
		if after2 == nil || after2.StackCount != 1 {
			t.Fatalf("already-unlocked paid Bi Dien must not consume item")
		}
	})
}

func TestFix115_BiDienRollbackOnConsumeFailure(t *testing.T) {
	h, _, mys, items, _, _, ctx, _ := newFix115BiDienBench(t, "flash", 0, true)
	scroll := &domainitem.Item{ID: 30, CharacterID: 88, TemplateID: 6306, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	items.Put(scroll)

	_, _ = h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(scroll.ID)})
	st, _ := mys.Load(context.Background(), 88)
	if len(st.MysBook["1"]) != 0 || len(st.ActiveObj) != 0 {
		t.Fatalf("expected unlock rolled back on delete failure, got book=%+v active=%+v", st.MysBook, st.ActiveObj)
	}
}

func TestFix115_BiDienConcurrentUseRaceSafe(t *testing.T) {
	h, _, mys, items, _, _, ctx, _ := newFix115BiDienBench(t, "flash", 0, false)
	s1 := &domainitem.Item{ID: 40, CharacterID: 88, TemplateID: 6306, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	s2 := &domainitem.Item{ID: 41, CharacterID: 88, TemplateID: 6306, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 1}
	items.Put(s1)
	items.Put(s2)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(s1.ID)})
	}()
	go func() {
		defer wg.Done()
		_, _ = h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(s2.ID)})
	}()
	wg.Wait()

	st, _ := mys.Load(context.Background(), 88)
	if len(st.MysBook["1"]) != 2 {
		t.Fatalf("expected both 3-star treasures unlocked without race overwrite, got %+v", st.MysBook)
	}
}

func TestFix115_R4_PaidBiDienRefundsGoldAndRollsBackOnDeleteFailure(t *testing.T) {
	h, _, mys, items, _, _, ctx, charRepo := newFix115BiDienBench(t, "flash", 2000, true)
	paid := &domainitem.Item{ID: 50, CharacterID: 88, TemplateID: 6372, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	items.Put(paid)

	res, err := h.OnUsePackageByMoney(ctx, []interface{}{float64(paid.CalculateSID())})
	if err != nil || res != false {
		t.Fatalf("expected OnUsePackageByMoney failure on delete error, got res=%v err=%v", res, err)
	}
	if c, _ := charRepo.FindByID(context.Background(), 88); c.Gold != 2000 {
		t.Fatalf("expected gold refunded to 2000, got %d", c.Gold)
	}
	st, _ := mys.Load(context.Background(), 88)
	if len(st.MysBook["1"]) != 0 || len(st.ActiveObj) != 0 {
		t.Fatalf("expected codex rolled back, got book=%+v active=%+v", st.MysBook, st.ActiveObj)
	}
	if left, err := items.FindByID(context.Background(), paid.ID); err != nil || left == nil || left.StackCount != 1 {
		t.Fatalf("expected paid scroll still intact in bag, got %+v err=%v", left, err)
	}
}

func TestFix115_R4_Learn5042AndMakeMysTreFullChainFlashAndH5(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		h, itemSvc, mys, items, _, tr, ctx, _ := newFix115BiDienBench(t, protocol, 0, false)
		mysH := mysHandlerPkg.NewHandler(mys, nil, zap.NewNop())
		mysH.SetItemService(itemSvc)
		mysH.SetGameDataManager(h.gameData)

		scroll := &domainitem.Item{ID: 60, CharacterID: 88, TemplateID: 5042, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
		items.Put(scroll)
		res, err := h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(scroll.ID)})
		if err != nil || res.(map[string]interface{})["success"] != true {
			t.Fatalf("learn 5042 failed: res=%v err=%v", res, err)
		}

		mats := []struct {
			id    int64
			tid   int
			color int
			slot  int
		}{
			{61, 7, 2, 1},
			{62, 18, 2, 2},
			{63, 22, 2, 3},
			{64, 25, 2, 4},
			{65, 27, 2, 5},
			{66, 16, -1, 6},
		}
		slotMap := map[string]interface{}{}
		stackMap := map[string]interface{}{}
		for _, m := range mats {
			it := &domainitem.Item{ID: m.id, CharacterID: 88, TemplateID: m.tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: m.slot, StackCount: 1, ColorCode: m.color}
			items.Put(it)
			if m.tid == 16 && it.ToDTO()["color"] != 0 {
				t.Fatalf("material 16 with ColorCode=-1 must serialize color=0 in DTO, got %v", it.ToDTO()["color"])
			}
			key := strconv.Itoa(m.slot)
			slotMap[key] = map[string]interface{}{"idx": float64(m.id)}
			stackMap[key] = float64(1)
		}

		if _, err := mysH.MakeMysTre(ctx, []interface{}{float64(1), slotMap, stackMap}); err != nil {
			t.Fatalf("MakeMysTre err: %v", err)
		}
		for _, m := range mats {
			if _, err := items.FindByID(context.Background(), m.id); err == nil {
				t.Fatalf("material %d (tid %d) must be consumed", m.id, m.tid)
			}
		}
		st, _ := mys.Load(context.Background(), 88)
		if len(st.Bag) != 1 || st.SkiPt != 10 {
			t.Fatalf("expected 1 crafted item in mysBag and SkiPt=10, got bag=%+v skiPt=%d", st.Bag, st.SkiPt)
		}
		for _, cb := range []string{"updateMysTreBag", "updateMysTreBook", "updateMysTreMakeData", "updateMysTreMakeTimes"} {
			if len(tr.all(cb)) == 0 {
				t.Fatalf("expected callback %s after MakeMysTre", cb)
			}
		}
	})
}

func TestFix115_R4_ConcurrentMakeMysTreAndBiDien(t *testing.T) {
	h, itemSvc, mys, items, _, _, ctx, _ := newFix115BiDienBench(t, "flash", 0, false)
	mysH := mysHandlerPkg.NewHandler(mys, nil, zap.NewNop())
	mysH.SetItemService(itemSvc)
	mysH.SetGameDataManager(h.gameData)

	st, _ := mys.Load(context.Background(), 88)
	st.LearnedRec["1"] = 1
	_ = mys.Save(context.Background(), 88, st)

	mats := []struct {
		id    int64
		tid   int
		color int
		slot  int
	}{
		{71, 7, 2, 1}, {72, 18, 2, 2}, {73, 22, 2, 3}, {74, 25, 2, 4}, {75, 27, 2, 5}, {76, 16, -1, 6},
	}
	slotMap := map[string]interface{}{}
	stackMap := map[string]interface{}{}
	for _, m := range mats {
		items.Put(&domainitem.Item{ID: m.id, CharacterID: 88, TemplateID: m.tid, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: m.slot, StackCount: 1, ColorCode: m.color})
		key := strconv.Itoa(m.slot)
		slotMap[key] = map[string]interface{}{"idx": float64(m.id)}
		stackMap[key] = float64(1)
	}
	biDien := &domainitem.Item{ID: 77, CharacterID: 88, TemplateID: 6318, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 7, StackCount: 1}
	items.Put(biDien)

	var wg sync.WaitGroup
	wg.Add(2)
	go func() {
		defer wg.Done()
		_, _ = mysH.MakeMysTre(ctx, []interface{}{float64(1), slotMap, stackMap})
	}()
	go func() {
		defer wg.Done()
		_, _ = h.UseItem(ctx, []interface{}{float64(0), float64(0), float64(biDien.ID)})
	}()
	wg.Wait()

	after, _ := mys.Load(context.Background(), 88)
	if len(after.MysBook["1"]) == 0 || after.MysBook["4"]["4001"] != 4001 {
		t.Fatalf("concurrent MakeMysTre + BiDien lost a codex write: %+v", after.MysBook)
	}
}
