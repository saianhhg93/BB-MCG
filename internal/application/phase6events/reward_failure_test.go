// Every paying or claiming action of the Phase 6C events under each failure: the player keeps gold, rewards, progress
// and claims exactly as they were, and a full bag moves the items to the mail.
package phase6events

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/rewardfake"
	"mcgame-server/pkg/gametime"
)

type world struct {
	svc      *Service
	chars    *rewardfake.Chars
	features *rewardfake.Features
	bag      *rewardfake.Bag
	mails    *rewardfake.Mailbox
	notes    int
}

type openDay string

func (d openDay) ServerOpenDate() string { return string(d) }

func newWorld(t *testing.T) *world {
	t.Helper()
	return newWorldWithPlans(t, managePlanTypes...)
}

func newWorldWithPlans(t *testing.T, plans ...string) *world {
	t.Helper()
	w := &world{features: rewardfake.NewFeatures()}
	w.chars = rewardfake.NewChars(11, func(c *domainchar.Character) {
		c.Gold, c.MoneyBind = 50000, 1000
		_ = c.AddCurrency(domainchar.CurrencyRebatePoint, 900)
	})
	items, bag, mails := rewardfake.Delivery()
	w.bag, w.mails = bag, mails
	w.svc = NewService(w.features, w.chars, nil, &fakeGD{}, items, nil)
	now := time.Date(2026, 9, 24, 12, 0, 0, 0, gametime.ICT)
	w.svc.SetNowFunc(func() time.Time { return now })
	w.svc.SetConfigProvider(openDay("2026-09-22"))
	w.svc.SetFailureNotifier(func(int64) { w.notes++ })
	st := map[string]interface{}{}
	mapFromState(st, "consume")["total"] = 20000
	mapFromState(st, "consume")["dayKey"] = w.svc.todayKey()
	mapFromState(st, "jhs")["4724"] = map[string]interface{}{"bt": 5, "ht": "0"}
	for _, name := range plans {
		plan := mapFromState(mapFromState(st, "managePlan"), name)
		plan["isBuy"], plan["num"], plan["buyAt"] = true, 1, 5
	}
	mw := w.svc.ensureMonthWelfare(st)
	entry := func(id int) interface{} {
		return map[string]interface{}{"item": map[string]interface{}{"iid": id}, "n": 1, "iid": id}
	}
	mw["bag"] = []interface{}{entry(4724), entry(4725)}
	mj := w.svc.ensureMoJin(st)
	mj["itemA"] = []interface{}{1, 1}
	w.svc.ensureTXKC(st)["p"] = 1
	w.svc.ensureMCZD(st, 11)
	w.svc.ensureWaWa(st)["exp"] = 100
	w.svc.ensureAnni(st)["pendingAward"] = 5262
	wc := w.svc.ensureWorldCup(st)
	wc["points"] = 50
	ret := w.svc.ensureReturnBucket(st)
	back := mapFromState(ret, "returner")
	back["isReturner"], back["pay"] = true, 500
	inv := mapFromState(ret, "inviter")
	inv["num"], inv["pay"] = 2, 500
	asi := mapFromState(st, "asi")
	w.svc.ensureASICycleLocked(asi)
	w.svc.ensureExtractCard(st)["drawn"] = 3
	if err := w.svc.putState(context.Background(), 11, st); err != nil {
		t.Fatal(err)
	}
	return w
}

func (w *world) snapshot() [6]interface{} {
	c := w.chars.Now()
	items := 0
	for _, n := range w.bag.Items {
		items += n
	}
	points, _ := c.GetGameCurrencyTotal(domainchar.CurrencyRebatePoint)
	return [6]interface{}{c.Gold, c.MoneyBind + c.GoldBind, c.CumulativeExpCapped(), points, items + len(w.mails.Sent), w.features.Raw(domainfeature.FeatureEventsPhase6C)}
}

type action struct {
	name  string
	items bool
	run   func(s *Service, ctx context.Context)
}

var actions = []action{
	{"sign in", true, func(s *Service, ctx context.Context) { s.ASISignIn(ctx, 11, 5) }},
	{"late sign in", true, func(s *Service, ctx context.Context) { s.ASIReSignIn(ctx, 11, 0) }},
	{"bingo draw", false, func(s *Service, ctx context.Context) { s.PlayHappyFrontLine(ctx, 11, 2) }},
	{"bingo reset", false, func(s *Service, ctx context.Context) { s.PlayHappyFrontLine(ctx, 11, 5) }},
	{"bingo prize", false, func(s *Service, ctx context.Context) { s.PlayHappyFrontLine(ctx, 11, 6) }},
	{"group buy all", true, func(s *Service, ctx context.Context) { s.BuyJuHuaSuanAll(ctx, 11) }},
	{"group buy one", true, func(s *Service, ctx context.Context) { s.BuyJuHuaSuanOne(ctx, 11, 4725) }},
	{"group buy daily", true, func(s *Service, ctx context.Context) { s.GetJuHuaSuanOne(ctx, 11, 4724) }},
	{"plan buy", false, func(s *Service, ctx context.Context) { s.BuyManagePlan(ctx, 11, "silver", 1) }},
	{"plan award", true, func(s *Service, ctx context.Context) { s.TakeManagePlanAward(ctx, 11, "gold", 1) }},
	{"plan total award", true, func(s *Service, ctx context.Context) { s.TakeManagePlanAward(ctx, 11, "all", 0) }},
	{"saver items", true, func(s *Service, ctx context.Context) { s.BuyManJiuJianItem(ctx, 11, "4724-2|4725-1", "") }},
	{"saver special", true, func(s *Service, ctx context.Context) { s.BuyManJiuJianSpecialItem(ctx, 11) }},
	{"saver wheel", false, func(s *Service, ctx context.Context) { s.PlayManJiuJianTurnTable(ctx, 11, 2) }},
	{"month shop", true, func(s *Service, ctx context.Context) { s.BuyMonthWelfareItem(ctx, 11, 4724) }},
	{"month gain", false, func(s *Service, ctx context.Context) { s.GainMonthlyWelfare(ctx, 11) }},
	{"month bag all", true, func(s *Service, ctx context.Context) { s.GetAllMonthWelfareItem(ctx, 11) }},
	{"month bag one", true, func(s *Service, ctx context.Context) { s.GetSingleMonthWelfareItem(ctx, 11, 0) }},
	{"month wheel", false, func(s *Service, ctx context.Context) { s.PlayMonthWelfareTurnTable(ctx, 11, 2) }},
	{"costume", false, func(s *Service, ctx context.Context) { s.ActiveMYTCItem(ctx, 11, 101) }},
	{"costume paint", true, func(s *Service, ctx context.Context) { s.BuyMYYanLiao(ctx, 11, 1) }},
	{"course exp", false, func(s *Service, ctx context.Context) { s.BuyTXKCEXP(ctx, 11, 500) }},
	{"course open", false, func(s *Service, ctx context.Context) { s.OpenTXKCAdvanceCourse(ctx, 11) }},
	{"course paid award", true, func(s *Service, ctx context.Context) { s.TakeTXKCAdvanAward(ctx, 11) }},
	{"course free award", true, func(s *Service, ctx context.Context) { s.TakeTXKCFreeAward(ctx, 11) }},
	{"arena fight", false, func(s *Service, ctx context.Context) { s.StartFightMCZD(ctx, 11) }},
	{"arena turns", false, func(s *Service, ctx context.Context) { s.MCZDAddMoreTime(ctx, 11) }},
	{"rebate", true, func(s *Service, ctx context.Context) { s.BuyRebateEverydayItem(ctx, 11, 4724) }},
	{"chip", false, func(s *Service, ctx context.Context) { s.ExchangeMoJinChip(ctx, 11, 0) }},
	{"chip set", false, func(s *Service, ctx context.Context) { s.ExchangeMoJinChipGroup(ctx, 11, 0) }},
	{"lucky box", false, func(s *Service, ctx context.Context) { s.GetMoJinLuckyBox(ctx, 11, 0) }},
	{"groupon", true, func(s *Service, ctx context.Context) { s.BuyGroupon(ctx, 11, 1) }},
	{"groupon gift", true, func(s *Service, ctx context.Context) { s.GetAllGrouponGift(ctx, 11) }},
	{"groupon money", false, func(s *Service, ctx context.Context) { s.GetGrouponMoney(ctx, 11) }},
	{"return gift", true, func(s *Service, ctx context.Context) { s.GetReturnGift(ctx, 11, "returner") }},
	{"invite gift", true, func(s *Service, ctx context.Context) { s.GetReturnGift(ctx, 11, "inviter") }},
	{"return gold", false, func(s *Service, ctx context.Context) { s.GetReturnReward(ctx, 11, "returner") }},
	{"invite gold", false, func(s *Service, ctx context.Context) { s.GetReturnReward(ctx, 11, "inviter") }},
	{"rank award", true, func(s *Service, ctx context.Context) { s.TakeActRankAward(ctx, 11, 0) }},
	{"section award", true, func(s *Service, ctx context.Context) { s.TakeSectionAward(ctx, 11, 0, 0) }},
	{"consume award", true, func(s *Service, ctx context.Context) { s.TakeConsumeAward(ctx, 11) }},
	{"consume stage", true, func(s *Service, ctx context.Context) { s.TakeStageConsumeAward(ctx, 11, 1) }},
	{"feast", true, func(s *Service, ctx context.Context) { s.TakeFeastGift(ctx, 11) }},
	{"game gift", true, func(s *Service, ctx context.Context) {
		s.GetGameGift(ctx, 11, map[string]interface{}{"0": 1, "1": 1})
	}},
	{"red envelope", false, func(s *Service, ctx context.Context) { s.GetRedEnvelope(ctx, 11, nil, 1) }},
	{"stone to gold", true, func(s *Service, ctx context.Context) { s.GetStoneToGoldAward(ctx, 11) }},
	{"ppches", true, func(s *Service, ctx context.Context) { s.GetPPCHESItem(ctx, 11, 1) }},
	{"dragon balls", true, func(s *Service, ctx context.Context) { s.AddDragonBallNum(ctx, 11, 3, 0) }},
	{"dragon ball", true, func(s *Service, ctx context.Context) { s.OnAddNeedDragonBall(ctx, 11, 0) }},
	{"bowl fresh", false, func(s *Service, ctx context.Context) { s.FreshCharTreasureBowl(ctx, 11, 0) }},
	{"bowl buy", true, func(s *Service, ctx context.Context) { s.BuyTreasureBowl(ctx, 11, 0) }},
	{"card draw", false, func(s *Service, ctx context.Context) { s.ExtractCardActivityExtract(ctx, 11, 0) }},
	{"card award", true, func(s *Service, ctx context.Context) { s.ExtractCardActivityGetAward(ctx, 11, 1, 1) }},
	{"claw coin", false, func(s *Service, ctx context.Context) { s.BuyWaWaGameCoin(ctx, 11, false, 2) }},
	{"claw play", false, func(s *Service, ctx context.Context) { s.PlayWaWaGame(ctx, 11, 1, 1) }},
	{"claw exchange", true, func(s *Service, ctx context.Context) { s.ExchangeWaWaItem(ctx, 11, 4724, 0) }},
	{"claw award", true, func(s *Service, ctx context.Context) { s.GetWaWaAward(ctx, 11, 1, true) }},
	{"claw reset", false, func(s *Service, ctx context.Context) { s.ResetWaWaGameItem(ctx, 11) }},
	{"wheel spin", false, func(s *Service, ctx context.Context) { s.PlayAnniTurnTable(ctx, 11) }},
	{"wheel award", true, func(s *Service, ctx context.Context) { s.GetAnniTurnTableAward(ctx, 11, 0) }},
	{"login award", false, func(s *Service, ctx context.Context) { s.GetLoginAward(ctx, 11) }},
	{"cup free", false, func(s *Service, ctx context.Context) { s.GetWorldCupFreePoint(ctx, 11) }},
	{"cup bet", false, func(s *Service, ctx context.Context) { s.UpdateCharWorldCupData(ctx, 11, 1, 10) }},
	{"cup gold bet", false, func(s *Service, ctx context.Context) { s.UpdateCharWorldCupDataByGold(ctx, 11, 1, 10) }},
	{"cup points", false, func(s *Service, ctx context.Context) { s.AddWorldCupPointByGold(ctx, 11, 10) }},
}

func TestFailedActionsChangeNothing(t *testing.T) {
	failures := map[string]func(w *world, a action) bool{
		"progress not saved": func(w *world, _ action) bool { w.features.FailSave = true; return true },
		"progress not read":  func(w *world, _ action) bool { w.features.FailLoad = true; return true },
		"bag broken":         func(w *world, a action) bool { w.bag.Broken = true; return a.items },
		"bag full, no mail":  func(w *world, a action) bool { w.bag.Full, w.mails.Fail = true, true; return a.items },
	}
	for _, a := range actions {
		for name, fail := range failures {
			t.Run(a.name+"/"+name, func(t *testing.T) {
				w := newWorld(t)
				before := w.snapshot()
				if !fail(w, a) {
					t.Skip("action gives no items")
				}
				a.run(w.svc, context.Background())
				if after := w.snapshot(); after != before {
					t.Fatalf("changed\nbefore %v\nafter  %v", before, after)
				}
			})
		}
	}
}

func TestCharacterNotSavedChangesNothing(t *testing.T) {
	for _, a := range actions {
		t.Run(a.name, func(t *testing.T) {
			probe := newWorld(t)
			start := probe.snapshot()
			a.run(probe.svc, context.Background())
			done := probe.snapshot()
			if done == start {
				t.Fatal("the action did nothing, the setup of this test is wrong")
			}
			if start[0] == done[0] && start[1] == done[1] && start[2] == done[2] && start[3] == done[3] {
				t.Skip("action does not touch the character")
			}
			w := newWorld(t)
			before := w.snapshot()
			w.chars.FailSave = true
			a.run(w.svc, context.Background())
			if after := w.snapshot(); after != before || w.notes == 0 {
				t.Fatalf("notes=%d\nbefore %v\nafter  %v", w.notes, before, after)
			}
		})
	}
}

func TestFullBagMailsEventItems(t *testing.T) {
	for _, a := range actions {
		if !a.items {
			continue
		}
		t.Run(a.name, func(t *testing.T) {
			w := newWorld(t)
			w.bag.Full = true
			a.run(w.svc, context.Background())
			if len(w.mails.Sent) == 0 || w.notes != 0 {
				t.Fatalf("mail=%v notes=%d", w.mails.Sent, w.notes)
			}
		})
	}
}

func TestSpendingIsKeptInTheEventTotals(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.svc.BuyMonthWelfareItem(ctx, 11, 4724)
	w.svc.GetStoneToGoldAward(ctx, 11)
	if total, _ := w.svc.GetConsumeTotals(ctx, 11); total != 20130 {
		t.Fatalf("consume total=%d, want 20130", total)
	}
}

func TestSpendingFirstInAMonthKeepsTheMonthlyWelfare(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.svc.GainMonthlyWelfare(ctx, 11)
	w.svc.SetNowFunc(func() time.Time { return time.Date(2026, 10, 1, 9, 0, 0, 0, gametime.ICT) })
	w.svc.BuyTreasureBowl(ctx, 11, 0)
	if _, code := w.svc.GainMonthlyWelfare(ctx, 11); code != 0 {
		t.Fatalf("code=%d, the new month was not opened", code)
	}
}

func TestGameGiftOnceAndOnlyWhatIsOffered(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	ask := map[string]interface{}{"0": 1, "7": 1, "x": 1}
	if _, got := w.svc.GetGameGift(ctx, 11, ask); len(got) != 1 {
		t.Fatalf("first=%v", got)
	}
	before := w.snapshot()
	if _, got := w.svc.GetGameGift(ctx, 11, ask); len(got) != 0 || w.snapshot() != before {
		t.Fatalf("second=%v", got)
	}
}

func TestArenaWithoutTurnsPaysNothing(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	for i := 0; i < 5; i++ {
		if _, ack, _ := w.svc.StartFightMCZD(ctx, 11); ack["r"] != mczdStarted {
			t.Fatalf("fight %d: %v", i, ack)
		}
	}
	before := w.snapshot()
	if _, ack, res := w.svc.StartFightMCZD(ctx, 11); ack["r"] != mczdNoTimesLeft || res != nil || w.snapshot() != before {
		t.Fatalf("sixth fight: %v %v", ack, res)
	}
}

type paintShelf struct{ w *world }

func (p paintShelf) HasPermanentEquip(context.Context, int64, int) bool { return true }
func (p paintShelf) ConsumeItemByTemplate(ctx context.Context, id int64, tid, qty int) bool {
	return p.w.bag.ConsumeBagTemplate(ctx, id, tid, qty)
}

func TestCostumePaintComesBack(t *testing.T) {
	ctx := context.Background()
	w := newWorld(t)
	w.svc.gameData = &paintCosts{}
	w.svc.SetItemConsumer(paintShelf{w})
	w.bag.Items[mytcPaintItem] = 30
	w.svc.ActiveMYTCItem(ctx, 11, 101)
	w.features.FailSave = true
	if _, ok := w.svc.UpdateMYTCItem(ctx, 11, 101); ok || w.bag.Items[mytcPaintItem] != 30 {
		t.Fatalf("ok=%v paint=%d", ok, w.bag.Items[mytcPaintItem])
	}
	w.features.FailSave = false
	if _, ok := w.svc.UpdateMYTCItem(ctx, 11, 101); !ok || w.bag.Items[mytcPaintItem] != 20 {
		t.Fatalf("ok=%v paint=%d", ok, w.bag.Items[mytcPaintItem])
	}
}

type paintCosts struct{ fakeGD }

func (paintCosts) ListMytcDetails() []*models.MytcDetailTemplate {
	return []*models.MytcDetailTemplate{{Tid: 101, Lev: 2, Cost: 10}}
}
