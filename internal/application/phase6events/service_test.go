// Unit tests for Phase 6C events, welfare, MYTC, TXKC, MCZD, and stub replacement services.
package phase6events

import (
	"context"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"

	"github.com/google/uuid"
)

type fakeCharRepo struct {
	char *domainchar.Character
}

func (f *fakeCharRepo) FindByID(_ context.Context, _ int64) (*domainchar.Character, error) {
	return f.char, nil
}

func (f *fakeCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	f.char = c
	return nil
}

type fakeGD struct{}

func (f *fakeGD) ListFeasts() []*models.FeastTemplate {
	return []*models.FeastTemplate{{ID: 1, Aw: 4724, Na: "Feast"}}
}

func (f *fakeGD) ListMytcSuits() []*models.MytcSuitTemplate { return nil }
func (f *fakeGD) ListMytcDetails() []*models.MytcDetailTemplate { return nil }

func newTestPhase6EventsService() (*Service, *fakeCharRepo) {
	c := domainchar.NewCharacter(uuid.New(), "EventTester", 1, 1)
	c.ID = 11
	c.Gold = 5000
	c.MoneyBind = 1000
	_ = c.AddCurrency(domainchar.CurrencyRebatePoint, 300)
	repo := &fakeCharRepo{char: c}
	svc := NewService(nil, repo, nil, &fakeGD{}, nil, nil)
	return svc, repo
}

func TestCommercialAndWelfareFlows(t *testing.T) {
	ctx := context.Background()
	svc, repo := newTestPhase6EventsService()

	_, coins := svc.BuyWaWaGameCoin(ctx, 11, false, 2)
	if coins != 7 || repo.char.Gold != 4980 {
		t.Fatalf("unexpected wawa coins=%d gold=%d", coins, repo.char.Gold)
	}
	play := svc.PlayWaWaGame(ctx, 11, 1, 1)
	if play == nil {
		t.Fatalf("expected playWaWaGame result")
	}

	_, bt, ht, ok := svc.BuyJuHuaSuanOne(ctx, 11, 4724)
	if !ok || bt <= 0 || ht != "0" {
		t.Fatalf("unexpected jhs buy: ok=%v bt=%d ht=%s", ok, bt, ht)
	}
	_, _, claimed := svc.GetJuHuaSuanOne(ctx, 11, 4724)
	if !claimed {
		t.Fatalf("expected jhs get ok")
	}

	_, mp := svc.BuyManagePlan(ctx, 11, "gold", 1)
	if mp["isBuy"] != true {
		t.Fatalf("expected managePlan bought")
	}

	_, cp, _, ft, _ := svc.PlayManJiuJianTurnTable(ctx, 11, 1)
	if cp < 1 || ft != 9 {
		t.Fatalf("unexpected manjiujian spin cp=%d ft=%d", cp, ft)
	}

	_, gainCode := svc.GainMonthlyWelfare(ctx, 11)
	if gainCode != 0 {
		t.Fatalf("expected GainMonthlyWelfare code 0, got %d", gainCode)
	}
	hit, _, _, bag := svc.PlayMonthWelfareTurnTable(ctx, 11, 2)
	if hit == nil || len(bag) != 2 {
		t.Fatalf("expected month welfare bag size 2, got %d", len(bag))
	}
	_, expLeft, paidRebate := svc.BuyRebateEverydayItem(ctx, 11, 4724)
	if !paidRebate || expLeft != 200 {
		t.Fatalf("expected rebate expLeft=200, got %d paid=%v", expLeft, paidRebate)
	}
}

func TestMYTCTXKCMCZDAndSeasonalFlows(t *testing.T) {
	ctx := context.Background()
	svc, repo := newTestPhase6EventsService()

	_, my, activeOK := svc.ActiveMYTCItem(ctx, 11, 101)
	tc := mapFromState(my, "tc")
	if !activeOK || intFromMap(tc, "101", 0) != 1 {
		t.Fatalf("expected MYTC 101 active, got ok=%v %v", activeOK, my)
	}
	_, tx := svc.BuyTXKCEXP(ctx, 11, 500)
	flag := mapFromState(tx, "flag")
	if intFromMap(flag, "lev", 1) != 2 {
		t.Fatalf("expected TXKC lev=2, got %v", flag)
	}
	_, ack, fightRes := svc.StartFightMCZD(ctx, 11)
	if ack["r"] != mczdStarted || fightRes["iswin"] != 1 {
		t.Fatalf("unexpected MCZD fight result: %v %v", ack, fightRes)
	}
	_, feastOk := svc.TakeFeastGift(ctx, 11)
	if !feastOk {
		t.Fatalf("expected feast gift true")
	}
	_, ext := svc.ExtractCardActivityExtract(ctx, 11, 2)
	if ext["left"] != 9 {
		t.Fatalf("expected extract card left=9, got %v", ext)
	}
	if svc.GetDailyOnlineAct(ctx, 11) != 15 || svc.Product(ctx) {
		t.Fatalf("unexpected stub replacement results")
	}
	if repo.char.MoneyBind <= 1000 {
		t.Fatalf("expected seasonal rewards credited to MoneyBind, got %d", repo.char.MoneyBind)
	}
}
