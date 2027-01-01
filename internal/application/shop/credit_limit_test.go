// FIX_111-4: the ticket shop trades only while its event is open, spends tickets, counts each purchase against the monthly limit, and gives
// the count back when a trade fails.
package shop

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"

	"github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

type memCreditUses map[int]CreditUse

func (m memCreditUses) Take(_ context.Context, _ int64, id int, period string, amount, limit int) (bool, error) {
	if m[id].Used+amount > limit {
		return false, nil
	}
	m[id] = CreditUse{CreditID: id, Period: period, Used: m[id].Used + amount}
	return true, nil
}

func (m memCreditUses) Return(_ context.Context, _ int64, id int, period string, amount int) error {
	m[id] = CreditUse{CreditID: id, Period: period, Used: m[id].Used - amount}
	return nil
}

func (m memCreditUses) Counts(context.Context, int64, []string) ([]CreditUse, error) {
	var out []CreditUse
	for _, use := range m {
		out = append(out, use)
	}
	return out, nil
}

func TestTicketShopGateAndLimit(t *testing.T) {
	ctx := context.Background()
	gd := gamedata.NewManager(nil, zap.NewNop())
	reward, _ := json.Marshal(models.ItemTemplateTemplate{ID: 7219, Name: "Reward", StackMax: 99})
	credit, _ := json.Marshal(models.CreditTemplate{ID: 370, ItemID: 7219, Type: 29, CType1: 72, CNum1: 89, IsSell: 1, ShopID: 9, LimitType: 3, LimitNum: 16})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{reward})
	_ = gd.GetCache().LoadTable(models.TableCredit, []json.RawMessage{credit})
	items := appitem.NewService(newPurchaseSyncItemRepo(), zap.NewNop())
	items.SetGameDataManager(gd)
	char := &character.Character{ID: 1, Name: "hero", SkyParkTickets: 89 * 15, BagSlotNum: 10}
	chars, uses, open := newVIPShopCharacterRepo(char), memCreditUses{}, false
	svc := NewService()
	svc.SetGameDataManager(gd)
	svc.SetItemService(items)
	svc.SetCharacterRepository(chars)
	svc.SetCreditUseStore(uses)
	svc.AddEventCreditShop(9, func() bool { return open })

	if _, err := svc.ExchangeItem(ctx, 1, "370", 1); err == nil || len(uses) != 0 {
		t.Fatalf("a closed event must refuse, got %v", err)
	}
	open = true
	res, err := svc.ExchangeItem(ctx, 1, "370", 10)
	if err != nil || res.CurrencyKey != "tkyyhpointV2" || res.NewPoints != 89*5 || res.Used["370"] != 10 {
		t.Fatalf("exchange: %+v %v", res, err)
	}
	if _, err := svc.ExchangeItem(ctx, 1, "370", 7); err == nil || uses[370].Used != 10 {
		t.Fatal("17 a month is over the limit of 16")
	}
	if _, err := svc.ExchangeItem(ctx, 1, "370", 6); err == nil || uses[370].Used != 10 {
		t.Fatalf("too few tickets must give the count back, used %d", uses[370].Used)
	}
	limits, _ := svc.GetUpdateLimit(ctx, 1)
	if limits.MonthDict["370"] != 10 || len(limits.DayDict)+len(limits.WeekDict)+len(limits.TotalDict) != 0 {
		t.Fatalf("limits %+v", limits)
	}
}

func TestEveryCreditShopCountsItsLimit(t *testing.T) {
	ctx := context.Background()
	gd := gamedata.NewManager(nil, zap.NewNop())
	reward, _ := json.Marshal(models.ItemTemplateTemplate{ID: 7219, Name: "Reward", StackMax: 99})
	limited, _ := json.Marshal(models.CreditTemplate{ID: 50, ItemID: 7219, Type: 29, CType1: 72, CNum1: 1, IsSell: 1, ShopID: 3, LimitType: 2, LimitNum: 2})
	free, _ := json.Marshal(models.CreditTemplate{ID: 51, ItemID: 7219, Type: 29, CType1: 72, CNum1: 1, IsSell: 1, ShopID: 1})
	_ = gd.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{reward})
	_ = gd.GetCache().LoadTable(models.TableCredit, []json.RawMessage{limited, free})
	items := appitem.NewService(newPurchaseSyncItemRepo(), zap.NewNop())
	items.SetGameDataManager(gd)
	uses := memCreditUses{}
	svc := NewService()
	svc.SetGameDataManager(gd)
	svc.SetItemService(items)
	svc.SetCharacterRepository(newVIPShopCharacterRepo(&character.Character{ID: 1, SkyParkTickets: 100, BagSlotNum: 10}))
	svc.SetCreditUseStore(uses)

	if res, err := svc.ExchangeItem(ctx, 1, "50", 2); err != nil || res.Used["50"] != 2 {
		t.Fatalf("exchange: %+v %v", res, err)
	}
	if _, err := svc.ExchangeItem(ctx, 1, "50", 1); err == nil {
		t.Fatal("a third purchase this week must be refused")
	}
	if _, err := svc.ExchangeItem(ctx, 1, "51", 9); err != nil || uses[51].Used != 0 {
		t.Fatalf("a row without limit trades freely: %v", err)
	}
}

func TestTheClientReadsTheMonthlyCount(t *testing.T) {
	var wire bytes.Buffer
	if err := amf0.NewEncoder(&wire).Encode(&UpdateLimitResult{MonthDict: map[string]int{"372": 2}}); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"dayDict", "weekDict", "monthDict", "totalDict"} {
		if !bytes.Contains(wire.Bytes(), []byte(key)) {
			t.Errorf("the client looks for %q", key)
		}
	}
}
