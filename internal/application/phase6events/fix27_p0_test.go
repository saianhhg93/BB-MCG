// FIX_27 regression tests for P0 fixes in Phase 6C: RebateEveryday, StoneToGold, TXKC, MYTC, and MCZD.
package phase6events

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
)

type spyItemConsumer struct {
	ownedPerm map[int]bool
	stock     map[int]int
}

func (s *spyItemConsumer) HasPermanentEquip(_ context.Context, _ int64, tid int) bool {
	return s.ownedPerm[tid]
}

func (s *spyItemConsumer) ConsumeItemByTemplate(_ context.Context, _ int64, tid, qty int) bool {
	if s.stock[tid] < qty {
		return false
	}
	s.stock[tid] -= qty
	return true
}

type mytcGD struct{}

func (g *mytcGD) ListFeasts() []*models.FeastTemplate { return nil }
func (g *mytcGD) ListMytcSuits() []*models.MytcSuitTemplate {
	return []*models.MytcSuitTemplate{
		{ID: 1, M1: 2352, M2: 2326, M3: 1964, Name: "Trang 1"},
	}
}
func (g *mytcGD) ListMytcDetails() []*models.MytcDetailTemplate {
	return []*models.MytcDetailTemplate{
		{ID: 1, Tid: 1, Lev: 1, Cost: 0, C1: "1:150"},
		{ID: 2, Tid: 1, Lev: 2, Cost: 10, C1: "1:300"},
	}
}

func TestRebateEverydayAndStoneToGoldFixes(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "EconomyTester", 1, 1)
	c.ID = 31
	c.Gold = 120
	_ = c.AddCurrency(domainchar.CurrencyRebatePoint, 500)
	items := &spyItemGranter{}
	svc := NewService(nil, &fakeCharRepo{char: c}, nil, &fakeGD{}, items, nil)

	_, _, forgedOK := svc.BuyRebateEverydayItem(ctx, 31, 999999)
	if forgedOK || len(items.granted) != 0 {
		t.Fatalf("forged rebate item 999999 should be rejected")
	}
	rebInit := svc.InitRebateEverydayPanelData(ctx, 31)
	if rebInit["conf"] == nil || rebInit["exp"] != 500 {
		t.Fatalf("InitRebateEverydayPanelData missing conf/exp: %#v", rebInit)
	}
	_, expLeft, ok2 := svc.BuyRebateEverydayItem(ctx, 31, 4753)
	if !ok2 || expLeft != 200 || items.granted[4753] != 1 {
		t.Fatalf("expected catalog rebate 4753 (cost 300), got ok=%v exp=%d items=%#v", ok2, expLeft, items.granted)
	}

	day1 := time.Date(2026, 12, 18, 10, 0, 0, 0, gametime.ICT)
	svc.SetNowFunc(func() time.Time { return day1 })
	stgInit := svc.InitStoneToGoldActData(ctx, 31)
	if stgInit["conf"] == nil || stgInit["btnFlag"] != 1 {
		t.Fatalf("InitStoneToGoldActData payload mismatch: %#v", stgInit)
	}
	_, stg1 := svc.GetStoneToGoldAward(ctx, 31)
	_, stg2 := svc.GetStoneToGoldAward(ctx, 31)
	_, stg3 := svc.GetStoneToGoldAward(ctx, 31)
	if c.Gold != 20 {
		t.Fatalf("StoneToGold should deduct 50 gold per spin (120->20), got %d", c.Gold)
	}
	left2 := stg2["conf"].(map[string]interface{})["leftNum"].(map[string]interface{})["num"]
	left3 := stg3["conf"].(map[string]interface{})["leftNum"].(map[string]interface{})["num"]
	if left2 != 3 || left3 != 3 || stg1["btnFlag"] != 1 {
		t.Fatalf("StoneToGold unpaid 3rd call must not decrement: left2=%v left3=%v", left2, left3)
	}
	svc.SetNowFunc(func() time.Time { return day1.Add(24 * time.Hour) })
	stgNext := svc.InitStoneToGoldActData(ctx, 31)
	if stgNext["conf"].(map[string]interface{})["leftNum"].(map[string]interface{})["num"] != 5 {
		t.Fatalf("expected StoneToGold daily ICT reset to 5, got %#v", stgNext)
	}
}

func TestMYTCTXKCMCZDPersistenceFixes(t *testing.T) {
	ctx := context.Background()
	c := domainchar.NewCharacter(uuid.New(), "MYTCTester", 1, 1)
	c.ID = 41
	c.Gold = 1000
	consumer := &spyItemConsumer{
		ownedPerm: map[int]bool{2352: true, 2326: true},
		stock:     map[int]int{6874: 5},
	}
	svc := NewService(nil, &fakeCharRepo{char: c}, nil, &mytcGD{}, nil, nil)
	svc.SetItemConsumer(consumer)

	_, _, actMissing := svc.ActiveMYTCItem(ctx, 41, 1)
	if actMissing || c.Gold != 1000 {
		t.Fatalf("ActiveMYTCItem must reject missing permanent fashion 1964 without deducting gold")
	}
	consumer.ownedPerm[1964] = true
	_, myData, actOK := svc.ActiveMYTCItem(ctx, 41, 1)
	if !actOK || c.Gold != 401 || mapFromState(myData, "tc")["1"] != 1 {
		t.Fatalf("ActiveMYTCItem expected ok=true gold=401 tc[1]=1, got ok=%v gold=%d data=%#v", actOK, c.Gold, myData)
	}
	_, upFail := svc.UpdateMYTCItem(ctx, 41, 1)
	if upFail {
		t.Fatalf("UpdateMYTCItem must fail with only 5 of item 6874 when cost=10")
	}
	consumer.stock[6874] = 15
	myUp, upOK := svc.UpdateMYTCItem(ctx, 41, 1)
	if !upOK || consumer.stock[6874] != 5 || mapFromState(myUp, "tc")["1"] != 2 {
		t.Fatalf("UpdateMYTCItem expected ok=true stock=5 lev=2, got ok=%v stock=%d data=%#v", upOK, consumer.stock[6874], myUp)
	}
	view := svc.GetMYTCDataView(ctx, 41)
	if mapFromState(view, "tc")["1"] != 2 {
		t.Fatalf("GetMYTCDataView expected persisted tc[1]=2, got %#v", view)
	}

	_, _ = svc.BuyTXKCEXP(ctx, 41, 500)
	tx := svc.GetTXKCData(ctx, 41)
	if mapFromState(tx, "flag")["lev"] != 2 {
		t.Fatalf("GetTXKCData expected persisted lev=2, got %#v", tx)
	}

	_, _, _ = svc.StartFightMCZD(ctx, 41)
	mz := svc.GetMCZDData(ctx, 41)
	flag := mapFromState(mz, "flag")
	if flag["todaypnt"].(int) <= 0 || flag["mytimes"] != 4 {
		t.Fatalf("GetMCZDData expected todaypnt>0 mytimes=4, got %#v", flag)
	}
}
