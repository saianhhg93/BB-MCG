// FIX_78 Part B tests (#4, #5, #7, #8): verifies 2796 & 3251-3253 rewards, 5903 group_weight
// 60/25/12/3% distribution over 20,000 draws, unchanged items deterministic equivalence, and daily use limits.
package item

import (
	"context"
	"math"
	"math/rand"
	"sync"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func TestFIX78B_Items4_2796And3251To3253(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":2795,"name":"KT 3","type":550,"use_type":1,"stack_max":99}`,
			`{"id":2796,"name":"KT 5","type":550,"use_type":1,"stack_max":99}`,
			`{"id":3251,"name":"KT*20","type":550,"use_type":1,"stack_max":99}`,
			`{"id":3252,"name":"KT*35","type":550,"use_type":1,"stack_max":99}`,
			`{"id":3253,"name":"KT*50","type":550,"use_type":1,"stack_max":99}`,
		},
		"TBL_ITEM_AWARD": {
			`{"id":160865,"item_id":2796,"award_id":241,"type":35,"count":20000,"rate":10000,"payload":{"guaranteed":true}}`,
			`{"id":160956,"item_id":3251,"award_id":2795,"type":29,"count":20,"rate":10000,"payload":{"guaranteed":true}}`,
			`{"id":160958,"item_id":3252,"award_id":2795,"type":29,"count":35,"rate":10000,"payload":{"guaranteed":true}}`,
			`{"id":160960,"item_id":3253,"award_id":2795,"type":29,"count":50,"rate":10000,"payload":{"guaranteed":true}}`,
		},
	})
	ctx := context.Background()

	ch := &domainchar.Character{ID: 1, Level: 100, BagSlotNum: 2, Spirituality: "0"}
	box2796 := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 2796, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
	svc := NewService(memrepo.NewItems(box2796), zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(memrepo.NewCharacters(ch))
	if _, _, err := svc.UseItem(ctx, ch, box2796.ID, &UseContext{}); err != nil {
		t.Fatalf("UseItem(2796) failed: %v", err)
	}
	if ch.Spirituality != "20000" {
		t.Fatalf("2796 Spirituality = %q, want 20000", ch.Spirituality)
	}

	for _, tc := range []struct {
		tid  int
		want int
	}{{3251, 20}, {3252, 35}, {3253, 50}} {
		b := &domainitem.Item{ID: int64(tc.tid), CharacterID: 1, TemplateID: tc.tid, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 1}
		repo := memrepo.NewItems(b)
		s := NewService(repo, zap.NewNop())
		s.SetGameDataManager(gd)
		s.SetCharacterRepository(memrepo.NewCharacters(ch))
		_, res, err := s.UseItem(ctx, ch, b.ID, &UseContext{})
		if err != nil {
			t.Fatalf("UseItem(%d) failed: %v", tc.tid, err)
		}
		got := 0
		if items, ok := res["granted_items"].([]*GrantedItemResult); ok {
			for _, g := range items {
				if g.TemplateID == 2795 {
					got += g.Count
				}
			}
		}
		if got != tc.want {
			t.Fatalf("box %d granted %d of 2795, want %d", tc.tid, got, tc.want)
		}
	}
}

func TestFIX78B_Item5_5903GroupWeightsDistribution(t *testing.T) {
	rows := []*models.ItemAwardTemplate{
		{ID: 329029, ItemID: 5903, AwardID: 241, Type: 35, Count: 30000000, Rate: 10000, Payload: map[string]interface{}{"group": "g1", "group_weight": float64(60)}},
		{ID: 329030, ItemID: 5903, AwardID: 241, Type: 35, Count: 50000000, Rate: 10000, Payload: map[string]interface{}{"group": "g2", "group_weight": float64(25)}},
		{ID: 329031, ItemID: 5903, AwardID: 241, Type: 35, Count: 100000000, Rate: 10000, Payload: map[string]interface{}{"group": "g3", "group_weight": float64(12)}},
		{ID: 329032, ItemID: 5903, AwardID: 241, Type: 35, Count: 200000000, Rate: 10000, Payload: map[string]interface{}{"group": "g4", "group_weight": float64(3)}},
	}
	rng := rand.New(rand.NewSource(785903))
	picker := newAwardPicker(func(minV, maxV int) int {
		if maxV <= minV {
			return minV
		}
		return minV + rng.Intn(maxV-minV+1)
	}, zap.NewNop())

	const trials = 20000
	counts := map[int]int{}
	for i := 0; i < trials; i++ {
		picked := picker.Pick(5903, rows)
		if len(picked) != 1 {
			t.Fatalf("5903 expected 1 pick, got %d", len(picked))
		}
		counts[int(picked[0].Count)]++
	}
	want := map[int]float64{
		30000000:  60.0,
		50000000:  25.0,
		100000000: 12.0,
		200000000: 3.0,
	}
	for amount, pct := range want {
		gotPct := float64(counts[amount]) * 100 / float64(trials)
		if math.Abs(gotPct-pct) > 1.0 {
			t.Fatalf("5903 amount=%d got %.2f%%, want %.2f%% (±1%%)", amount, gotPct, pct)
		}
	}
}

func TestFIX78B_Item7_UnchangedItemsSameSeedIdentical(t *testing.T) {
	rows := []*models.ItemAwardTemplate{
		{ID: 1, ItemID: 9001, AwardID: 10, Type: 29, Count: 2, Rate: 10000, Payload: map[string]interface{}{"guaranteed": true}},
		{ID: 2, ItemID: 9001, AwardID: 11, Type: 29, Count: 1, Rate: 5000, Payload: map[string]interface{}{"group": "a", "group_weight": float64(2)}},
		{ID: 3, ItemID: 9001, AwardID: 12, Type: 29, Count: 1, Rate: 10000, Payload: map[string]interface{}{"group": "b", "group_weight": float64(1)}},
	}
	run := func(seed int64) []int64 {
		r := rand.New(rand.NewSource(seed))
		picker := newAwardPicker(func(minV, maxV int) int {
			if maxV <= minV {
				return minV
			}
			return minV + r.Intn(maxV-minV+1)
		}, zap.NewNop())
		var out []int64
		for i := 0; i < 50; i++ {
			for _, a := range picker.Pick(9001, rows) {
				out = append(out, a.ID, int64(picker.rollCountForLevel(a, 100)))
			}
		}
		return out
	}
	a, b := run(42), run(42)
	if len(a) != len(b) {
		t.Fatalf("length mismatch %d vs %d", len(a), len(b))
	}
	for i := range a {
		if a[i] != b[i] {
			t.Fatalf("index %d mismatch: %d vs %d", i, a[i], b[i])
		}
	}
}

type memDailyUseLimiter struct {
	mu   sync.Mutex
	used map[string]int
}

func (m *memDailyUseLimiter) key(charID int64, itemID int, day time.Time) string {
	return itoa(int(charID)) + ":" + itoa(itemID) + ":" + day.Format("2006-01-02")
}

func (m *memDailyUseLimiter) ConsumeDailyUse(_ context.Context, charID int64, itemID int, day time.Time, limit int) (bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.used == nil {
		m.used = map[string]int{}
	}
	k := m.key(charID, itemID, day)
	if m.used[k] >= limit {
		return false, nil
	}
	m.used[k]++
	return true, nil
}

func (m *memDailyUseLimiter) RefundDailyUse(_ context.Context, charID int64, itemID int, day time.Time, amount int) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	k := m.key(charID, itemID, day)
	m.used[k] -= amount
	if m.used[k] < 0 {
		m.used[k] = 0
	}
	return nil
}

func TestFIX78B_Item8_DailyUseLimitsIndependentResetAndRefund(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{
		"TBL_ITEM_TEMPLATE": {
			`{"id":2795,"name":"KT 3","type":550,"use_type":1,"stack_max":99}`,
			`{"id":2796,"name":"KT 5","type":550,"use_type":1,"stack_max":99}`,
		},
		"TBL_ITEM_AWARD": {
			`{"id":1,"item_id":2795,"award_id":241,"type":35,"count":20000,"rate":10000,"payload":{"guaranteed":true}}`,
			`{"id":2,"item_id":2796,"award_id":241,"type":35,"count":20000,"rate":10000,"payload":{"guaranteed":true}}`,
		},
	})
	ctx := context.Background()
	i2795 := &domainitem.Item{ID: 1, CharacterID: 1, TemplateID: 2795, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 0, StackCount: 10}
	i2796 := &domainitem.Item{ID: 2, CharacterID: 1, TemplateID: 2796, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: 10}
	itemRepo := memrepo.NewItems(i2795, i2796)
	ch := &domainchar.Character{ID: 1, Level: 100, BagSlotNum: 1, Spirituality: "0"}
	limiter := &memDailyUseLimiter{}
	now := time.Date(2026, 12, 27, 23, 59, 0, 0, gametime.ICT)

	svc := NewService(itemRepo, zap.NewNop())
	svc.SetGameDataManager(gd)
	svc.SetCharacterRepository(memrepo.NewCharacters(ch))
	svc.SetDailyUseLimiter(limiter)
	svc.SetNowFunc(func() time.Time { return now })

	for i := 0; i < 3; i++ {
		if _, _, err := svc.UseItem(ctx, ch, i2795.ID, &UseContext{}); err != nil {
			t.Fatalf("2795 #%d failed: %v", i+1, err)
		}
	}
	if _, _, err := svc.UseItem(ctx, ch, i2795.ID, &UseContext{}); err == nil {
		t.Fatal("4th 2795 must be rejected")
	} else if msg, ok := DailyUseLimitMessage(err); !ok || msg != "Hôm nay bạn đã dùng đủ 3 viên, hãy quay lại vào ngày mai!" {
		t.Fatalf("unexpected 2795 limit msg: %v", err)
	}
	if left, _ := itemRepo.FindByID(ctx, i2795.ID); left == nil || left.StackCount != 7 {
		t.Fatalf("rejected 4th 2795 must keep stack=7, got %#v", left)
	}

	for i := 0; i < 5; i++ {
		if _, _, err := svc.UseItem(ctx, ch, i2796.ID, &UseContext{}); err != nil {
			t.Fatalf("2796 #%d failed: %v", i+1, err)
		}
	}
	if _, _, err := svc.UseItem(ctx, ch, i2796.ID, &UseContext{}); err == nil {
		t.Fatal("6th 2796 must be rejected")
	} else if msg, ok := DailyUseLimitMessage(err); !ok || msg != "Hôm nay bạn đã dùng đủ 5 viên, hãy quay lại vào ngày mai!" {
		t.Fatalf("unexpected 2796 limit msg: %v", err)
	}

	now = time.Date(2026, 12, 28, 0, 0, 5, 0, gametime.ICT)
	if _, _, err := svc.UseItem(ctx, ch, i2795.ID, &UseContext{}); err != nil {
		t.Fatalf("next day 2795 must succeed: %v", err)
	}
	if _, _, err := svc.UseItem(ctx, ch, i2796.ID, &UseContext{}); err != nil {
		t.Fatalf("next day 2796 must succeed: %v", err)
	}
}
