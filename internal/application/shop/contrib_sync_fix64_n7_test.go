// FIX_64 N7 tests: shop purchases using currency 20/21 sync negative contribution deltas.
package shop

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type spyContribSync struct {
	calls int
	lastN int64
	lastD int64
	total bool
}

func (s *spyContribSync) SyncMemberContributionDelta(_ context.Context, _ int64, normalDelta, donateDelta int64, countInTotal bool) error {
	s.calls++
	s.lastN = normalDelta
	s.lastD = donateDelta
	s.total = countInTotal
	return nil
}

func TestFIX64N7_ShopCurrency20And21SyncsContrib(t *testing.T) {
	ctx := context.Background()
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_SHOP_SLOT": {
			`{"id":3449,"sid":83,"item_id":2036,"type":29,"p_type1":20,"p_num1":300,"p_type2":21,"p_num2":5000,"amount":1,"is_enabled":true}`,
			`{"id":9001,"sid":83,"item_id":2036,"type":29,"money":100,"amount":1,"is_enabled":true}`,
		},
		"TBL_ITEM_TEMPLATE": {
			`{"id":2036,"name":"Vật Phẩm Bang","kind":1,"type":1,"stack_max":99}`,
		},
	})
	ch := &domainchar.Character{ID: 1, Name: "TieuBao", GuildContrib: 1000, DonateContrib: 8000, MoneyBind: 500}
	chars := memrepo.NewCharacters(ch)
	items := memrepo.NewItems()
	itemSvc := appitem.NewService(items, zap.NewNop())
	itemSvc.SetGameDataManager(gd)
	spy := &spyContribSync{}

	svc := NewService()
	svc.SetCharacterRepository(chars)
	svc.SetGameDataManager(gd)
	svc.SetItemService(itemSvc)
	svc.SetGuildContributionSync(spy)

	if _, err := svc.BuyItem(ctx, 1, 3449, 1); err != nil {
		t.Fatalf("BuyItem 3449 err=%v", err)
	}
	if spy.calls != 1 || spy.lastN != -300 || spy.lastD != -5000 || spy.total {
		t.Fatalf("spy = %+v, want 1 call (-300, -5000, false)", spy)
	}

	if _, err := svc.BuyItem(ctx, 1, 9001, 1); err != nil {
		t.Fatalf("BuyItem 9001 err=%v", err)
	}
	if spy.calls != 1 {
		t.Fatalf("silver purchase must not call contrib sync, calls=%d", spy.calls)
	}

	if _, err := svc.BuyItem(ctx, 1, 3449, 2); err == nil {
		t.Fatal("expected insufficient funds on 2x 3449")
	}
	if spy.calls != 1 {
		t.Fatalf("failed purchase must not call contrib sync, calls=%d", spy.calls)
	}
}
