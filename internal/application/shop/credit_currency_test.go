// Unit tests for FIX_38 credit shop currency helpers (Shop Dũng Khí / Trí Thạch).
package shop

import (
	"testing"

	"mcgame-server/internal/domain/character"
)

func TestCreditCurrencyHelpers(t *testing.T) {
	if key, ok := creditCurrencyKey(34); !ok || key != "couragePoint" {
		t.Fatalf("token 34 = (%q, %v), want (couragePoint, true)", key, ok)
	}
	if key, ok := creditCurrencyKey(32); !ok || key != "wisdonCrystal" {
		t.Fatalf("token 32 = (%q, %v), want (wisdonCrystal, true)", key, ok)
	}
	if _, ok := creditCurrencyKey(999); ok {
		t.Fatal("expected unknown token 999 to return false")
	}

	ch := &character.Character{CouragePoint: 100, WisdomCrystal: 50}
	if readCreditCurrency(ch, 34) != 100 || readCreditCurrency(ch, 32) != 50 {
		t.Fatal("unexpected initial currency values")
	}
	addCreditCurrency(ch, 34, -25)
	addCreditCurrency(ch, 32, -10)
	if ch.CouragePoint != 75 || ch.WisdomCrystal != 40 {
		t.Fatalf("after deduct: courage=%d wisdom=%d, want 75/40", ch.CouragePoint, ch.WisdomCrystal)
	}
}
