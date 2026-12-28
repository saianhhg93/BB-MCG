// FIX_86 Part C unit tests for schedule boundaries, lucky money batch independence, and level matrix.
package festival

import (
	"context"
	"testing"
	"time"

	"mcgame-server/pkg/gametime"
)

func TestFIX86C_ScheduleBoundaries(t *testing.T) {
	cases := []struct {
		name      string
		at        time.Time
		wantLucky bool
		wantExch  bool
	}{
		{"before_start", time.Date(2027, 1, 29, 23, 59, 59, 0, gametime.ICT), false, false},
		{"at_start", time.Date(2027, 1, 30, 0, 0, 0, 0, gametime.ICT), true, true},
		{"before_drop_end", time.Date(2027, 2, 20, 23, 59, 59, 0, gametime.ICT), true, true},
		{"at_drop_end", time.Date(2027, 2, 21, 0, 0, 0, 0, gametime.ICT), false, true},
		{"before_exch_end", time.Date(2027, 2, 23, 23, 59, 59, 0, gametime.ICT), false, true},
		{"at_exch_end", time.Date(2027, 2, 24, 0, 0, 0, 0, gametime.ICT), false, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			svc, _, itemRepo, _, _ := newTetServiceEnv(t, 40, tc.at)
			_, luckyErr := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID)
			if (luckyErr == nil) != tc.wantLucky {
				t.Fatalf("lucky got err=%v wantOk=%v", luckyErr, tc.wantLucky)
			}
			seedQuestItem(t, itemRepo, 1, TetItemMoi, 1, 0)
			seedQuestItem(t, itemRepo, 1, TetItemNam, 1, 1)
			_, exchErr := svc.ExchangeWords(context.Background(), 1, TetEnvoyMapID, 2)
			if (exchErr == nil) != tc.wantExch {
				t.Fatalf("exchange got err=%v wantOk=%v", exchErr, tc.wantExch)
			}
		})
	}
}

func TestFIX86C_LuckyMoneySingleClaimAcrossLevelsAndStartAtShift(t *testing.T) {
	now := time.Date(2027, 2, 1, 12, 0, 0, 0, gametime.ICT)
	svc, charRepo, _, _, _ := newTetServiceEnv(t, 34, now)

	res, err := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID)
	if err != nil || res.CurrencyKey != "moneyBind" || res.CurrencyDelta != 500 {
		t.Fatalf("lv34 claim failed: res=%+v err=%v", res, err)
	}
	for _, lv := range []int{35, 45, 55} {
		charRepo.chars[1].Level = lv
		if _, err := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID); err == nil {
			t.Fatalf("expected lv%d second claim rejected", lv)
		}
	}
	shifted := svc.Config()
	shifted.StartAt = time.Date(2027, 2, 1, 0, 0, 0, 0, gametime.ICT)
	svc.SetConfig(shifted)
	if _, err := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID); err == nil {
		t.Fatal("shifting StartAt must NOT reset lucky money claim")
	}
}

func TestFIX86C_LevelMatrix(t *testing.T) {
	now := time.Date(2027, 2, 2, 12, 0, 0, 0, gametime.ICT)
	for _, tc := range []struct {
		lv      int
		wantKey string
		wantVal int64
		wantExp int64
		wantOK  bool
	}{
		{24, "", 0, 0, false},
		{25, "moneyBind", 500, 30000, true},
		{34, "moneyBind", 500, 30000, true},
		{35, "goldBind", 700, 50000, true},
		{44, "goldBind", 700, 50000, true},
		{45, "goldBind", 1000, 80000, true},
		{54, "goldBind", 1000, 80000, true},
		{55, "goldBind", 1500, 100000, true},
		{160, "goldBind", 1500, 100000, true},
		{161, "", 0, 0, false},
	} {
		svc, _, itemRepo, _, _ := newTetServiceEnv(t, tc.lv, now)
		res, err := svc.ClaimLuckyMoney(context.Background(), 1, TetEnvoyMapID)
		if (err == nil) != tc.wantOK {
			t.Fatalf("lv%d lucky got err=%v wantOK=%v", tc.lv, err, tc.wantOK)
		}
		if tc.wantOK && (res.CurrencyKey != tc.wantKey || res.CurrencyDelta != tc.wantVal) {
			t.Fatalf("lv%d lucky got %s=%d want %s=%d", tc.lv, res.CurrencyKey, res.CurrencyDelta, tc.wantKey, tc.wantVal)
		}
		seedQuestItem(t, itemRepo, 1, TetItemCandy, 100, 0)
		cres, cerr := svc.SubmitCandy(context.Background(), 1, TetEnvoyMapID)
		if (cerr == nil) != tc.wantOK {
			t.Fatalf("lv%d candy got err=%v wantOK=%v", tc.lv, cerr, tc.wantOK)
		}
		if tc.wantOK && cres.ExpGained != tc.wantExp {
			t.Fatalf("lv%d candy exp got %d want %d", tc.lv, cres.ExpGained, tc.wantExp)
		}
	}
}
