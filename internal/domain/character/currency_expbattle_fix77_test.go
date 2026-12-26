// FIX_77 Commit 1 tests: verifies CurrencyExpBattle (242) AlwaysPersist descriptor,
// KV accessor round-trip including spend-to-zero reload (#15), and AddCurrency/DeductCurrency for 241 & 242 (T4).
package character

import (
	"testing"

	"github.com/google/uuid"
)

func TestFIX77_ExpBattleAndSpiritualityCurrencies(t *testing.T) {
	desc, ok := GameCurrencyDescriptor(CurrencyExpBattle)
	if !ok {
		t.Fatalf("GameCurrencyDescriptor(CurrencyExpBattle) missing")
	}
	if desc.ClientKey != "expBattle" || desc.Label != "Chiến tích" || !desc.AlwaysPersist {
		t.Fatalf("unexpected CurrencyExpBattle descriptor: %+v", desc)
	}
	acc, ok := LookupGameKVAccessor(CurrencyExpBattle)
	if !ok {
		t.Fatalf("LookupGameKVAccessor(CurrencyExpBattle) missing")
	}

	c := NewCharacter(uuid.New(), "expBattleHero", 1, 0)
	if err := c.AddCurrency(CurrencyExpBattle, 100); err != nil {
		t.Fatalf("AddCurrency(242, 100): %v", err)
	}
	if c.ExpBattle != 100 || acc.Get(c) != 100 {
		t.Fatalf("ExpBattle = %d acc=%d, want 100", c.ExpBattle, acc.Get(c))
	}
	if err := c.DeductCurrency(CurrencyExpBattle, 101); err == nil {
		t.Fatalf("expected error deducting 101 from 100")
	}
	if err := c.DeductCurrency(CurrencyExpBattle, 100); err != nil {
		t.Fatalf("DeductCurrency(242, 100): %v", err)
	}
	if c.ExpBattle != 0 || acc.Get(c) != 0 {
		t.Fatalf("after spend-to-zero ExpBattle = %d acc=%d, want 0", c.ExpBattle, acc.Get(c))
	}
	reloaded := NewCharacter(uuid.New(), "reloaded", 1, 0)
	acc.Set(reloaded, acc.Get(c))
	if reloaded.ExpBattle != 0 {
		t.Fatalf("reloaded ExpBattle = %d, want 0", reloaded.ExpBattle)
	}

	if err := c.AddCurrency(CurrencySpirituality, 400000); err != nil {
		t.Fatalf("AddCurrency(241, 400000): %v", err)
	}
	if c.Spirituality != "400000" {
		t.Fatalf("Spirituality = %q, want 400000", c.Spirituality)
	}
	if err := c.DeductCurrency(CurrencySpirituality, 400001); err == nil {
		t.Fatalf("expected error deducting 400001 from 400000")
	}
	if err := c.DeductCurrency(CurrencySpirituality, 150000); err != nil {
		t.Fatalf("DeductCurrency(241, 150000): %v", err)
	}
	if c.Spirituality != "250000" {
		t.Fatalf("Spirituality = %q, want 250000", c.Spirituality)
	}
}
