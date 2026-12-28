// FIX_86 Part B.1 test locking the approved Tet 2027 default configuration values.
package festival

import (
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func TestFIX86B_DefaultTetConfigValues(t *testing.T) {
	cfg := DefaultTetConfig()

	wantStart := time.Date(2027, 1, 30, 0, 0, 0, 0, gametime.ICT)
	wantDropEnd := time.Date(2027, 2, 21, 0, 0, 0, 0, gametime.ICT)
	wantExchangeEnd := time.Date(2027, 2, 24, 0, 0, 0, 0, gametime.ICT)
	wantBatch := time.Date(2027, 1, 30, 0, 0, 0, 0, gametime.ICT)

	if !cfg.StartAt.Equal(wantStart) {
		t.Fatalf("StartAt=%v want %v", cfg.StartAt, wantStart)
	}
	if !cfg.DropEndAt.Equal(wantDropEnd) {
		t.Fatalf("DropEndAt=%v want %v", cfg.DropEndAt, wantDropEnd)
	}
	if !cfg.ExchangeEndAt.Equal(wantExchangeEnd) {
		t.Fatalf("ExchangeEndAt=%v want %v", cfg.ExchangeEndAt, wantExchangeEnd)
	}
	if !cfg.LuckyMoneyBatchDay.Equal(wantBatch) {
		t.Fatalf("LuckyMoneyBatchDay=%v want %v", cfg.LuckyMoneyBatchDay, wantBatch)
	}
	if cfg.LetterCommonRate != 300 || cfg.LetterRareRate != 100 || cfg.CandyRate != 5000 {
		t.Fatalf("unexpected drop rates: common=%d rare=%d candy=%d", cfg.LetterCommonRate, cfg.LetterRareRate, cfg.CandyRate)
	}
	if cfg.WordExchangeDailyLimit != 5 || cfg.CandySubmitDailyLimit != 1 || cfg.LuckyMoneyLimit != 1 {
		t.Fatalf("unexpected limits: word=%d candy=%d lucky=%d", cfg.WordExchangeDailyLimit, cfg.CandySubmitDailyLimit, cfg.LuckyMoneyLimit)
	}
	if cfg.CandySubmitCost != 100 {
		t.Fatalf("CandySubmitCost=%d want 100", cfg.CandySubmitCost)
	}
	if cfg.Word2BagCount != 1 || cfg.Word3BagCount != 2 || cfg.Word4BagCount != 4 {
		t.Fatalf("unexpected bag counts: %d/%d/%d", cfg.Word2BagCount, cfg.Word3BagCount, cfg.Word4BagCount)
	}
	if TetCounterLuckyMoney != -1686 || TetCounterWordExchange != -1691 || TetCounterCandySubmit != -1762 {
		t.Fatalf("unexpected negative counter keys: %d/%d/%d", TetCounterLuckyMoney, TetCounterWordExchange, TetCounterCandySubmit)
	}
}
