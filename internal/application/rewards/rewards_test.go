// Tests of the reward rules: bag first, mail when full, and nothing kept from a payment or claim that failed.
package rewards_test

import (
	"context"
	"errors"
	"testing"

	"mcgame-server/internal/application/rewards"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/testsupport/rewardfake"
)

func TestDeliveryUsesBagThenMail(t *testing.T) {
	ctx := context.Background()
	d, bag, mails := rewardfake.Delivery()
	gifts := []rewards.Gift{{TemplateID: 1, Qty: 2}, {TemplateID: 2, Qty: 3}, {TemplateID: 0, Qty: 1}}
	if err := rewards.Give(ctx, d, 7, gifts...); err != nil || bag.Items[1] != 2 || bag.Items[2] != 3 || len(mails.Sent) != 0 {
		t.Fatalf("bag delivery: err=%v bag=%v mail=%v", err, bag.Items, mails.Sent)
	}
	bag.Full = true
	if err := rewards.Give(ctx, d, 7, gifts...); err != nil || mails.Count(1) != 2 || mails.Count(2) != 3 || bag.Items[1] != 2 {
		t.Fatalf("mail delivery: err=%v bag=%v mail=%v", err, bag.Items, mails.Sent)
	}
	mails.Fail = true
	if err := rewards.Give(ctx, d, 7, gifts...); !errors.Is(err, rewardfake.ErrDown) {
		t.Fatalf("both ways closed must be reported, got %v", err)
	}
	bag.Full, bag.Broken, mails.Fail = false, true, false
	sent := len(mails.Sent)
	if err := rewards.Give(ctx, d, 7, gifts...); err == nil || len(mails.Sent) != sent {
		t.Fatalf("only a full bag may be answered with a mail: err=%v", err)
	}
}

func TestSettleRestoresCharacter(t *testing.T) {
	ctx := context.Background()
	store := rewardfake.NewChars(7, func(c *domainchar.Character) { c.Gold = 100 })
	pay := func(cost int64) func(*domainchar.Character) error {
		return func(c *domainchar.Character) error {
			_, err := c.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost)
			return err
		}
	}
	down := func() error { return rewardfake.ErrDown }
	c := store.Now()
	if err := rewards.Settle(ctx, store, c, pay(30), down); !errors.Is(err, rewardfake.ErrDown) || c.Gold != 100 || store.Now().Gold != 100 {
		t.Fatalf("failed delivery kept the gold: err=%v gold=%d saved=%d", err, c.Gold, store.Now().Gold)
	}
	if err := rewards.Settle(ctx, store, c, pay(101), nil); !errors.Is(err, rewards.ErrCannotPay) || c.Gold != 100 {
		t.Fatalf("too expensive: err=%v gold=%d", err, c.Gold)
	}
	store.FailSave = true
	if err := rewards.Settle(ctx, store, c, pay(30), func() error { t.Fatal("delivered without payment"); return nil }); err == nil || c.Gold != 100 {
		t.Fatalf("unsaved payment: err=%v gold=%d", err, c.Gold)
	}
	store.FailSave = false
	if err := rewards.Settle(ctx, store, c, pay(30), nil); err != nil || store.Now().Gold != 70 {
		t.Fatalf("payment: err=%v gold=%d", err, store.Now().Gold)
	}
}

func TestClaimIsGivenBack(t *testing.T) {
	marked, paid := false, 0
	mark := func() error { marked = true; return nil }
	unmark := func() error { marked = false; return nil }
	if err := rewards.Claim(mark, func() error { return rewardfake.ErrDown }, unmark); err == nil || marked {
		t.Fatalf("claim lost: err=%v marked=%v", err, marked)
	}
	down := func() error { return rewardfake.ErrDown }
	if err := rewards.Claim(down, func() error { paid++; return nil }, unmark); err == nil || paid != 0 {
		t.Fatal("paid without a saved mark")
	}
	if err := rewards.Claim(mark, func() error { paid++; return nil }, unmark); err != nil || !marked || paid != 1 {
		t.Fatalf("claim: err=%v marked=%v paid=%d", err, marked, paid)
	}
}

func TestUnreadStateIsNeverSaved(t *testing.T) {
	st := map[string]interface{}{"a": map[string]interface{}{"b": 1}}
	copied := rewards.CloneState(st)
	copied["a"].(map[string]interface{})["b"] = 2
	if st["a"].(map[string]interface{})["b"] != 1 {
		t.Fatal("clone shares its nested maps")
	}
	if rewards.Savable(st) != nil || rewards.Savable(rewards.Unread(st)) == nil || rewards.Savable(rewards.Unread(nil)) == nil {
		t.Fatal("unread state must be refused, a read one accepted")
	}
}
