// FIX_103 Part A RED tests for Angel Blessing encounter rolling, brackets, tiers, rates, daily limit and active offer behavior.
package angel

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"testing"
	"time"

	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type fakeActiveQuests struct {
	mu     sync.Mutex
	byChar map[int64][]*domainquest.QuestProgress
}

func (f *fakeActiveQuests) FindActiveByCharacter(_ context.Context, charID int64) ([]*domainquest.QuestProgress, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]*domainquest.QuestProgress, 0, len(f.byChar[charID]))
	for _, qp := range f.byChar[charID] {
		cp := *qp
		out = append(out, &cp)
	}
	return out, nil
}

type fakeDailyLimiter struct {
	mu     sync.Mutex
	used   map[string]int
	reader bool
}

func newFakeDailyLimiter(withReader bool) *fakeDailyLimiter {
	return &fakeDailyLimiter{used: make(map[string]int), reader: withReader}
}

func (d *fakeDailyLimiter) key(charID int64, itemID int, day time.Time) string {
	return fmt.Sprintf("%d:%d:%s", charID, itemID, day.Format("2006-01-02"))
}

func (d *fakeDailyLimiter) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	if d.used[k] >= limit {
		return false, nil
	}
	d.used[k]++
	return true, nil
}

func (d *fakeDailyLimiter) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	k := d.key(charID, itemID, day)
	d.used[k] -= amount
	if d.used[k] < 0 {
		d.used[k] = 0
	}
	return nil
}

func (d *fakeDailyLimiter) GetDailyUse(_ context.Context, charID int64, itemID int, day time.Time) (int, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.used[d.key(charID, itemID, day)], nil
}

func loadTestAngelGameData(t *testing.T) *gamedata.Manager {
	t.Helper()
	gd := gamedata.NewManager(nil, zap.NewNop())
	var raw []json.RawMessage
	nextID := int64(9000)
	for _, minLv := range []float64{20, 30, 40, 50} {
		for _, spec := range []struct {
			sub   string
			count int
		}{
			{"12-3", 6},
			{"12-2", 6},
			{"12-1", 11},
		} {
			for i := 0; i < spec.count; i++ {
				b, err := json.Marshal(models.QuestTemplate{
					ID:         nextID,
					Name:       "Thiên Sứ Hạ Phàm",
					Type:       12,
					SubType:    spec.sub,
					MinLevel:   minLv,
					MaxLevel:   160,
					StartNPC:   -1,
					FinishNPC:  304,
					AwardExpRe: -1,
					MoneyNum:   0,
					MoneyType:  2,
					Gender:     2,
					ReqClass:   "all",
					StartText:  fmt.Sprintf("Lời chúc phúc #%d", nextID),
				})
				if err != nil {
					t.Fatal(err)
				}
				raw = append(raw, b)
				nextID++
			}
		}
	}
	if err := gd.GetCache().LoadTable(models.TableQuest, raw); err != nil {
		t.Fatalf("load quests: %v", err)
	}
	return gd
}

func TestFIX103A_LevelBracketsAndTierBoundaries(t *testing.T) {
	gd := loadTestAngelGameData(t)
	pool := NewPool(gd)

	if _, ok := pool.PickQuest(19, func(int) int { return 0 }); ok {
		t.Fatal("level 19 must not receive an angel quest")
	}

	bracketCases := []struct {
		level     int
		wantMinLv float64
	}{
		{20, 20},
		{29, 20},
		{30, 30},
		{49, 40},
		{50, 50},
		{160, 50},
	}
	for _, tc := range bracketCases {
		qid, ok := pool.PickQuest(tc.level, func(int) int { return 0 })
		if !ok {
			t.Fatalf("level %d: expected quest, got none", tc.level)
		}
		tpl := gd.GetQuest(qid)
		if tpl == nil || tpl.MinLevel != tc.wantMinLv {
			t.Fatalf("level %d: got qid=%d minLevel=%v, want minLevel=%v", tc.level, qid, tpl.MinLevel, tc.wantMinLv)
		}
	}

	tierCases := []struct {
		roll int
		want string
	}{
		{0, SubTypeNormal},
		{69, SubTypeNormal},
		{70, SubTypeMedium},
		{91, SubTypeMedium},
		{92, SubTypeHigh},
		{99, SubTypeHigh},
	}
	for _, tc := range tierCases {
		got := PickTier(func(int) int { return tc.roll })
		if got != tc.want {
			t.Fatalf("roll %d: got tier %s, want %s", tc.roll, got, tc.want)
		}
	}
}

func TestFIX103A_EncounterRateAndTestEnvValidation(t *testing.T) {
	gd := loadTestAngelGameData(t)
	quests := &fakeActiveQuests{byChar: map[int64][]*domainquest.QuestProgress{}}
	daily := newFakeDailyLimiter(true)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	svc := NewService(Deps{
		Data:   gd,
		Quests: quests,
		Daily:  daily,
		NowFn:  func() time.Time { return now },
		Roll:   func(int) int { return 0 },
		Logger: zap.NewNop(),
	})

	for _, bad := range []string{"0", "-5", "101", "abc"} {
		if err := svc.SetTestRate(bad); err == nil {
			t.Fatalf("SetTestRate(%q) must return error", bad)
		}
	}
	if err := svc.SetTestRate("100"); err != nil {
		t.Fatalf("SetTestRate(100): %v", err)
	}

	svc.SetEncounterRate(0)
	for i := 0; i < 1000; i++ {
		svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{50})
		if _, ok := svc.PeekOffer(1); ok {
			t.Fatal("0% encounter rate must never create an offer")
		}
	}

	svc.SetEncounterRate(100)
	svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{50})
	if _, ok := svc.PeekOffer(1); !ok {
		t.Fatal("100% encounter rate must create an offer")
	}
}

func TestFIX103A_PartyRollsIndependentlyAndKeepsValidOffer(t *testing.T) {
	gd := loadTestAngelGameData(t)
	quests := &fakeActiveQuests{byChar: map[int64][]*domainquest.QuestProgress{}}
	daily := newFakeDailyLimiter(true)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)

	callIdx := 0
	rolls := []int{
		0, 0, 0,
		50,
		1, 95, 0,
	}
	svc := NewService(Deps{
		Data:   gd,
		Quests: quests,
		Daily:  daily,
		NowFn:  func() time.Time { return now },
		Roll: func(n int) int {
			if callIdx >= len(rolls) {
				return 0
			}
			v := rolls[callIdx]
			callIdx++
			if v >= n {
				return n - 1
			}
			return v
		},
		Logger: zap.NewNop(),
	})
	svc.SetEncounterRate(2)
	svc.OnWildBattleVictory(context.Background(), []int64{1, 2, 3}, []int{25, 35, 55})

	o1, ok1 := svc.PeekOffer(1)
	_, ok2 := svc.PeekOffer(2)
	o3, ok3 := svc.PeekOffer(3)
	if !ok1 || ok2 || !ok3 {
		t.Fatalf("expected party results (true, false, true), got (%v, %v, %v)", ok1, ok2, ok3)
	}
	if o1.QuestID == o3.QuestID {
		t.Fatalf("expected independent offers for char 1 and char 3, both got %d", o1.QuestID)
	}

	pending1, ok := svc.TakePendingOffer(context.Background(), 1)
	if !ok || pending1.QuestID != o1.QuestID {
		t.Fatalf("expected pending offer %d for char 1, got %+v (%v)", o1.QuestID, pending1, ok)
	}

	svc.OnWildBattleVictory(context.Background(), []int64{1}, []int{25})
	reShown, ok := svc.TakePendingOffer(context.Background(), 1)
	if !ok || reShown.QuestID != o1.QuestID {
		t.Fatalf("valid offer must not re-roll: want %d, got %+v (%v)", o1.QuestID, reShown, ok)
	}
}

func TestFIX103A_ActiveQuestAndDailyLimitSkipRoll(t *testing.T) {
	gd := loadTestAngelGameData(t)
	quests := &fakeActiveQuests{byChar: map[int64][]*domainquest.QuestProgress{
		1: {domainquest.NewQuestProgress(1, 9012, nil)},
	}}
	daily := newFakeDailyLimiter(true)
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, gametime.ICT)
	daily.used[daily.key(2, DailyCounterKey, gametime.StartOfDay(now))] = DailyLimit

	svc := NewService(Deps{
		Data:   gd,
		Quests: quests,
		Daily:  daily,
		NowFn:  func() time.Time { return now },
		Roll:   func(int) int { return 0 },
		Logger: zap.NewNop(),
	})
	svc.SetEncounterRate(100)
	svc.OnWildBattleVictory(context.Background(), []int64{1, 2}, []int{50, 50})
	if _, ok := svc.PeekOffer(1); ok {
		t.Fatal("player with active type-12 quest must not receive an offer")
	}
	if _, ok := svc.PeekOffer(2); ok {
		t.Fatal("player at daily limit (3) must not receive an offer")
	}
}
