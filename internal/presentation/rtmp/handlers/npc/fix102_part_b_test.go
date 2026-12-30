// FIX_102 Part B tests: NPC 1633 visibility, daily ticket, solo entry, ticket expiry, rollback, and Cổ Đồng exchange.
package npc_test

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appgroup "mcgame-server/internal/application/group"
	appzombielair "mcgame-server/internal/application/zombielair"
	domainchar "mcgame-server/internal/domain/character"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	zombielairhandler "mcgame-server/internal/presentation/rtmp/handlers/zombielair"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap/zaptest"
)

type zlMemDaily struct {
	mu   sync.Mutex
	used map[string]int
}

func newZLMemDaily() *zlMemDaily { return &zlMemDaily{used: make(map[string]int)} }

func (d *zlMemDaily) key(charID int64, counterKey int, day time.Time) string {
	return strconv.FormatInt(charID, 10) + ":" + strconv.Itoa(counterKey) + ":" + day.Format("2006-01-02")
}

func (d *zlMemDaily) ConsumeDailyUse(_ context.Context, charID int64, counterKey int, day time.Time, maxPerDay int) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, counterKey, day)
	if d.used[k] >= maxPerDay {
		return false, nil
	}
	d.used[k]++
	return true, nil
}

func (d *zlMemDaily) RefundDailyUse(_ context.Context, charID int64, counterKey int, day time.Time, delta int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, counterKey, day)
	d.used[k] -= delta
	if d.used[k] < 0 {
		d.used[k] = 0
	}
	return nil
}

func (d *zlMemDaily) GetDailyUse(_ context.Context, charID int64, counterKey int, day time.Time) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.used[d.key(charID, counterKey, day)], nil
}

type zlFakePets struct {
	pet *domainpet.Pet
	err error
}

func (p *zlFakePets) GetActivePet(_ context.Context, _ int64) (*domainpet.Pet, error) {
	return p.pet, nil
}

func (p *zlFakePets) GainExperience(_ context.Context, _ int64, _ int64, amount int64) (*domainpet.Pet, bool, error) {
	if p.err != nil {
		return nil, false, p.err
	}
	p.pet.Experience += amount
	return p.pet, false, nil
}

type zlTrip struct {
	*dungeonTrip
	chars *zlWrapCharRepo
	daily *zlMemDaily
	pets  *zlFakePets
	svc   *appzombielair.Service
	h     *zombielairhandler.Handler
	now   time.Time
	open  bool
}

type zlWrapCharRepo struct {
	domainchar.Repository
	failUpdate bool
}

func (r *zlWrapCharRepo) Update(ctx context.Context, c *domainchar.Character) error {
	if r.failUpdate {
		return errors.New("char repo down")
	}
	return r.Repository.Update(ctx, c)
}

func loadZLGameData(t *testing.T, gd *gamedata.Manager) {
	t.Helper()
	load := func(table string, rows ...interface{}) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			b, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			raw = append(raw, b)
		}
		if err := gd.GetCache().LoadTable(table, raw); err != nil {
			t.Fatal(err)
		}
	}
	load(models.TableMap,
		models.MapTemplate{ID: 9, Name: "Đông Huyền Thành", SafeX: 2057, SafeY: 1309},
		models.MapTemplate{ID: 2010, Name: "Tầng 1 Sào Huyệt Cương Thi", SafeX: 590, SafeY: 300},
		models.MapTemplate{ID: 2011, Name: "Tầng 2 Sào Huyệt Cương Thi", SafeX: 590, SafeY: 300},
		models.MapTemplate{ID: 2012, Name: "Tầng 3 Sào Huyệt Cương Thi", SafeX: 590, SafeY: 300},
	)
	load(models.TableNpc,
		models.NpcTemplate{ID: 1633, Name: "Kẻ Gác Cổng Địa Ngục", PosMapID: 9, PosX: 3145, PosY: 1180, ResCode: 2060090100100, Type: 1, ShopID: 117},
		models.NpcTemplate{ID: 1927, Name: "Cương Thi R", ResCode: 2060100000027, Type: 19},
		models.NpcTemplate{ID: 1928, Name: "Cương Thi W", ResCode: 2060100000027, Type: 19},
		models.NpcTemplate{ID: 1938, Name: "Tiểu Cương Thi", PosMapID: 2010, PosX: 820, PosY: 230, ResCode: 2060100000027, Type: 1},
		models.NpcTemplate{ID: 1939, Name: "Tiểu Cương Thi", PosMapID: 2011, PosX: 820, PosY: 230, ResCode: 2060100000027, Type: 1},
		models.NpcTemplate{ID: 1940, Name: "Tiểu Cương Thi", PosMapID: 2012, PosX: 820, PosY: 230, ResCode: 2060100000027, Type: 1},
		models.NpcTemplate{ID: 1942, Name: "Vua Cương Thi", ResCode: 2060090100028, Type: 19},
	)
	load(models.TableItemTemplate,
		models.ItemTemplateTemplate{ID: 291, Name: "Túi Quà Tết Trung Nguyên", Type: 550, Kind: 5, StackMax: 1, T: 43200},
		models.ItemTemplateTemplate{ID: 3901, Name: "Cổ Đồng", Type: 508, Kind: 5, StackMax: 99999, T: 202708182359},
		models.ItemTemplateTemplate{ID: 3902, Name: "Giấy Chiêu Mộ Binh Đoàn Cương Thi", Type: 508, Kind: 5, StackMax: 1, T: 1440},
		models.ItemTemplateTemplate{ID: 6741, Name: "Túi Quà Tết Trung Nguyên Kinh Hỷ", Type: 550, Kind: 5, StackMax: 99999, T: 43200},
	)
	load(models.TableCreature,
		models.CreatureTemplate{ID: 1405, Name: "Tiểu Cương Thi 1", UseLv: 20, ResCode: 2060100000027},
		models.CreatureTemplate{ID: 1406, Name: "Tiểu Cương Thi 2", UseLv: 20, ResCode: 2060100000027},
		models.CreatureTemplate{ID: 1430, Name: "Tiểu Cương Thi 3", UseLv: 20, ResCode: 2060100000027},
		models.CreatureTemplate{ID: 1431, Name: "Vua Cương Thi", UseLv: 20, ResCode: 2060100200004},
		models.CreatureTemplate{ID: 2192, Name: "Kiếm Thánh", UseLv: 80, Life: 10000, AttStrength: 500, AttAgility: 200, AttStamina: 500, AttIntelligence: 500, AttEnergy: 200, GrowBase: 100},
	)
}

func newZLTrip(t *testing.T, open bool, ids ...int64) *zlTrip {
	t.Helper()
	d := newDungeonTrip(t, 9, ids...)
	loadZLGameData(t, d.gd)
	for _, id := range ids {
		d.charRepo.chars[id].Level = 120
		d.charRepo.chars[id].BagSlotNum = 30
	}
	zt := &zlTrip{
		dungeonTrip: d,
		chars:       &zlWrapCharRepo{Repository: d.charRepo},
		daily:       newZLMemDaily(),
		pets:        &zlFakePets{},
		now:         time.Date(2027, 8, 16, 10, 0, 0, 0, gametime.ICT),
		open:        open,
	}
	if !open {
		zt.now = time.Date(2027, 8, 1, 10, 0, 0, 0, gametime.ICT)
	}
	d.runSvc.SetClock(func() time.Time { return zt.now })
	logger := zaptest.NewLogger(t)
	charSvc := appchar.NewService(zt.chars, logger)
	zt.svc = appzombielair.NewService(appzombielair.Deps{
		Runs: d.runSvc, Chars: charSvc, Items: d.itemSvc, Pets: zt.pets, Daily: zt.daily, Data: d.gd,
		Cfg: appzombielair.DefaultConfig(), NowFn: func() time.Time { return zt.now }, Roll: func(int) int { return 0 }, Logger: logger,
	})
	zt.h = zombielairhandler.NewHandler(zombielairhandler.Deps{
		Lair: zt.svc, Runs: d.runSvc, Groups: appgroup.NewService(d.groupRepo), Chars: charSvc, Items: d.itemSvc,
		Battles: d.combatH, Scenes: d.sceneH, Places: places{d.dtHarness}, Data: d.gd, Server: d.srv,
		OpenShop: d.npcH.OpenShop, Logger: logger,
	})
	d.npcH.SetZombieLair(zt.h)
	d.sceneH.AddEventSpawns(zt.h)
	return zt
}

func (zt *zlTrip) countItem(charID int64, tid int) int {
	items, _ := zt.itemSvc.GetAllItems(context.Background(), charID)
	total := 0
	for _, it := range items {
		if it != nil && it.TemplateID == tid && it.StackCount > 0 {
			total += it.StackCount
		}
	}
	return total
}

func TestFix102_GatekeeperClosedHidesAndBlocksShopAndScripts(t *testing.T) {
	zt := newZLTrip(t, false, 1)
	list := map[string]interface{}{}
	zt.h.AddTo(list, 9, 1)
	if _, found := list["1633"]; found {
		t.Fatal("NPC 1633 must be hidden when event is closed")
	}
	if _, err := zt.npcH.ClickNpc(zt.ctx(1), []interface{}{float64(1633)}); err != nil {
		t.Fatal(err)
	}
	if len(zt.all(1, "openShopById")) != 0 || len(zt.all(1, "onOpenShop")) != 0 {
		t.Fatal("closed click on 1633 must not fall through to open shop 117")
	}
	if _, err := zt.npcH.NpcFuncClick(zt.ctx(1), []interface{}{float64(1633)}); err != nil {
		t.Fatal(err)
	}
	if len(zt.all(1, "openShopById")) != 0 || len(zt.all(1, "onOpenShop")) != 0 {
		t.Fatal("closed NpcFuncClick on 1633 must not open shop 117")
	}
	for _, fn := range []string{"zl_ticket", "zl_enter", "zl_ex_char_1", "zl_ex_pet_1", "zl_shop"} {
		if _, err := zt.npcH.NpcScript(zt.ctx(1), []interface{}{fn}); err != nil {
			t.Fatal(err)
		}
	}
	if zt.countItem(1, 3902) != 0 {
		t.Fatal("closed event granted ticket")
	}
}

func TestFix102_DailyTicketFullBagAndConcurrency(t *testing.T) {
	zt := newZLTrip(t, true, 1, 2)
	zt.charRepo.chars[1].BagSlots = 0
	for zt.bagHasRoom(1) {
		zt.give(1, 3902, 1)
	}
	if _, err := zt.npcH.NpcScript(zt.ctx(1), []interface{}{"zl_ticket"}); err != nil {
		t.Fatal(err)
	}
	if used, _ := zt.daily.GetDailyUse(context.Background(), 1, appzombielair.DailyTicketCounterKey, gametime.StartOfDay(zt.now)); used != 0 {
		t.Fatalf("full bag must not consume daily quota, got used=%d", used)
	}
	var wg sync.WaitGroup
	for range 2 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = zt.svc.ClaimDailyTicket(context.Background(), 2)
		}()
	}
	wg.Wait()
	if got := zt.countItem(2, 3902); got != 1 {
		t.Fatalf("concurrent ticket claims produced %d tickets, want 1", got)
	}
}

func TestFix102_OutsideScriptsRequireMap9AndNoBattle(t *testing.T) {
	zt := newZLTrip(t, true, 1)
	zt.give(1, 3902, 1)
	zt.give(1, 3901, 2)
	zt.conns[1].SetSceneInfo(14, 1)
	zt.charRepo.chars[1].MapID = 14
	for _, fn := range []string{"zl_ticket", "zl_enter", "zl_ex_char_1", "zl_shop"} {
		if _, err := zt.npcH.NpcScript(zt.ctx(1), []interface{}{fn}); err != nil {
			t.Fatal(err)
		}
	}
	if zt.countItem(1, 3902) != 1 || zt.countItem(1, 3901) != 2 {
		t.Fatalf("wrong-map script mutated items: tickets=%d coins=%d", zt.countItem(1, 3902), zt.countItem(1, 3901))
	}
	if _, inRun := zt.runSvc.ActiveRunForChar(1); inRun {
		t.Fatal("wrong-map zl_enter must not start a run")
	}
	zt.conns[1].SetSceneInfo(9, 1)
	zt.charRepo.chars[1].MapID = 9
	zt.conns[1].SetBattleID("b-test")
	for _, fn := range []string{"zl_ticket", "zl_enter", "zl_ex_char_1", "zl_shop"} {
		if _, err := zt.npcH.NpcScript(zt.ctx(1), []interface{}{fn}); err != nil {
			t.Fatal(err)
		}
	}
	zt.conns[1].SetBattleID("")
	if zt.countItem(1, 3902) != 1 || zt.countItem(1, 3901) != 2 {
		t.Fatalf("in-battle script mutated items: tickets=%d coins=%d", zt.countItem(1, 3902), zt.countItem(1, 3901))
	}
	if _, inRun := zt.runSvc.ActiveRunForChar(1); inRun {
		t.Fatal("in-battle zl_enter must not start a run")
	}
}

func TestFix102_EnterSoonestTicketExpiryAndCreateRunRollback(t *testing.T) {
	zt := newZLTrip(t, true, 1)
	ctx := context.Background()
	expired := domainitem.NewItem(1, 3902, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 0)
	expired.StackCount = 1
	expired.Properties = map[string]interface{}{"t": strconv.FormatInt(zt.now.Add(-time.Minute).UnixMilli(), 10)}
	_ = zt.itemRepo.Create(ctx, expired)
	if _, err := zt.npcH.NpcScript(zt.ctx(1), []interface{}{"zl_enter"}); err != nil {
		t.Fatal(err)
	}
	if _, inRun := zt.runSvc.ActiveRunForChar(1); inRun {
		t.Fatal("expired ticket must not allow entry")
	}
	if zt.countItem(1, 3902) != 1 {
		t.Fatal("expired ticket must not be consumed")
	}

	soon := domainitem.NewItem(1, 3902, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 1)
	soon.StackCount = 1
	soon.Properties = map[string]interface{}{"t": strconv.FormatInt(zt.now.Add(2*time.Hour).UnixMilli(), 10)}
	later := domainitem.NewItem(1, 3902, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 2)
	later.StackCount = 1
	later.Properties = map[string]interface{}{"t": strconv.FormatInt(zt.now.Add(20*time.Hour).UnixMilli(), 10)}
	_ = zt.itemRepo.Create(ctx, soon)
	_ = zt.itemRepo.Create(ctx, later)

	zt.runRepo.failCreate = true
	if _, _, err := zt.svc.Enter(ctx, 1, 1); err == nil {
		t.Fatal("expected CreateRun failure")
	}
	if zt.countItem(1, 3902) != 3 {
		t.Fatalf("CreateRun failure must roll back ticket, got %d", zt.countItem(1, 3902))
	}
	zt.runRepo.failCreate = false

	if _, _, err := zt.svc.Enter(ctx, 1, 1); err != nil {
		t.Fatalf("Enter failed: %v", err)
	}
	if _, err := zt.itemSvc.GetItemByID(ctx, 1, soon.ID); err == nil {
		t.Fatal("soonest expiring ticket should have been consumed first")
	}
	if _, err := zt.itemSvc.GetItemByID(ctx, 1, later.ID); err != nil {
		t.Fatal("later expiring ticket should remain in bag")
	}
}

func TestFix102_EnterRejectsGroup(t *testing.T) {
	zt := newZLTrip(t, true, 1, 2)
	zt.give(1, 3902, 1)
	_, err := zt.groupRepo.Create(context.Background(), &domaingroup.Group{LeaderID: 1, Members: []domaingroup.Member{{CharID: 1, Name: "P1"}, {CharID: 2, Name: "P2"}}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := zt.npcH.NpcScript(zt.ctx(1), []interface{}{"zl_enter"}); err != nil {
		t.Fatal(err)
	}
	if _, inRun := zt.runSvc.ActiveRunForChar(1); inRun {
		t.Fatal("player in a group must not enter")
	}
	if !strings.Contains(strings.Join(zt.said(1), " "), "Hãy rời nhóm trước") {
		t.Fatalf("expected solo refusal, heard %v", zt.said(1))
	}
}

func TestFix102_CoinExchangeRollbackAndPetGuard(t *testing.T) {
	zt := newZLTrip(t, true, 1)
	zt.give(1, 3901, 5)

	if _, err := zt.svc.ExchangeCoins(context.Background(), 1, true, false); !errors.Is(err, appzombielair.ErrNoActivePet) {
		t.Fatalf("pet exchange without pet: got %v, want ErrNoActivePet", err)
	}
	if got := zt.countItem(1, 3901); got != 5 {
		t.Fatalf("coins deducted despite no active pet: %d", got)
	}

	zt.chars.failUpdate = true
	if _, err := zt.svc.ExchangeCoins(context.Background(), 1, false, true); err == nil {
		t.Fatal("expected char update failure")
	}
	if got := zt.countItem(1, 3901); got != 5 {
		t.Fatalf("coins not rolled back on char update failure: %d", got)
	}
	zt.chars.failUpdate = false

	wantExp := appzombielair.CoinExchangeExp(120, 5)
	res, err := zt.svc.ExchangeCoins(context.Background(), 1, false, true)
	if err != nil || res.ExpGained != wantExp || zt.countItem(1, 3901) != 0 {
		t.Fatalf("char exchange: res=%+v err=%v coins=%d wantExp=%d", res, err, zt.countItem(1, 3901), wantExp)
	}

	zt.give(1, 3901, 2)
	zt.pets.pet = &domainpet.Pet{ID: 55, Name: "Pet"}
	zt.pets.err = errors.New("pet store down")
	if _, err := zt.svc.ExchangeCoins(context.Background(), 1, true, true); err == nil {
		t.Fatal("expected pet exp error")
	}
	if got := zt.countItem(1, 3901); got != 2 {
		t.Fatalf("coins not rolled back on pet error: %d", got)
	}
}
