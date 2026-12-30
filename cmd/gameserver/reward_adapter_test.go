// The reward adapter on the real item service: a call gives every gift or none, so a mailed reward is never doubled.
package main

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/rewards"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/internal/testsupport/rewardfake"

	"go.uber.org/zap"
)

func newRewardBag(t *testing.T) (*rewards.Delivery, *memrepo.Items, *rewardfake.Mailbox) {
	data := memrepo.GameData(t, map[string][]string{"TBL_ITEM_TEMPLATE": {
		`{"id":4724,"stackMax":99}`, `{"id":4725,"stackMax":99}`, `{"id":9,"stackMax":1}`}})
	store := memrepo.NewItems()
	svc := appitem.NewService(store, zap.NewNop())
	svc.SetGameDataManager(data)
	mails := &rewardfake.Mailbox{}
	d := rewards.NewDelivery(phase5ItemAdapter{itemSvc: svc, gameData: data}, nil)
	d.SetMailer(mails, nil)
	return d, store, mails
}

func TestRewardsGoToBagOrMailNeverBoth(t *testing.T) {
	ctx := context.Background()
	d, store, mails := newRewardBag(t)
	if err := d.GrantItem(ctx, 7, 4724, 95); err != nil || store.Total(4724) != 95 {
		t.Fatalf("empty bag: err=%v total=%d", err, store.Total(4724))
	}
	store.FillBag(7, 9, domainitem.DefaultBagSlots)
	if err := d.GrantItem(ctx, 7, 4724, 4); err != nil || store.Total(4724) != 99 || len(mails.Sent) != 0 {
		t.Fatalf("room on the stack: err=%v total=%d mail=%v", err, store.Total(4724), mails.Sent)
	}
	if err := d.GrantItem(ctx, 7, 4724, 5); err != nil || store.Total(4724) != 99 || mails.Count(4724) != 5 {
		t.Fatalf("full bag: err=%v total=%d mail=%v", err, store.Total(4724), mails.Sent)
	}
}

func TestPartlyFittingRewardIsMailedWhole(t *testing.T) {
	ctx := context.Background()
	d, store, mails := newRewardBag(t)
	if err := d.GrantItem(ctx, 7, 4724, 97); err != nil {
		t.Fatal(err)
	}
	store.FillBag(7, 9, domainitem.DefaultBagSlots)
	gifts := []rewards.Gift{{TemplateID: 4724, Qty: 2}, {TemplateID: 4725, Qty: 3, Bound: true}}
	if err := d.GrantItems(ctx, 7, gifts); err != nil || store.Total(4724) != 97 || store.Total(4725) != 0 {
		t.Fatalf("err=%v bag=%d/%d", err, store.Total(4724), store.Total(4725))
	}
	if mails.Count(4724) != 2 || mails.Count(4725) != 3 || !mails.Sent[1].IsBound {
		t.Fatalf("mail=%+v", mails.Sent)
	}
}

func TestStorageFailureTakesGiftsBack(t *testing.T) {
	ctx := context.Background()
	d, store, mails := newRewardBag(t)
	store.FailNext(2)
	err := d.GrantItems(ctx, 7, []rewards.Gift{{TemplateID: 4724, Qty: 2}, {TemplateID: 4725, Qty: 3}})
	if err == nil || store.Total(4724) != 0 || store.Total(4725) != 0 || len(mails.Sent) != 0 {
		t.Fatalf("err=%v bag=%d/%d mail=%v", err, store.Total(4724), store.Total(4725), mails.Sent)
	}
}
