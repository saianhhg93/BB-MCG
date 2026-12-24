// FIX_46: gift boxes add mount time, expired skins disappear, and the client receives the real expiry.
package mount

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
)

const fix46Month = 30 * 24 * time.Hour

func (s *Service) loginInfo(t *testing.T, charID int64) (map[string]int64, int) {
	t.Helper()
	var info struct {
		DressData map[string]int64 `json:"dressData"`
		UseDress  int              `json:"useDress"`
	}
	if err := json.Unmarshal([]byte(s.MountInfoForLogin(context.Background(), charID)), &info); err != nil {
		t.Fatal(err)
	}
	return info.DressData, info.UseDress
}

func TestFix46_AddDressTimeAccumulatesAndExpires(t *testing.T) {
	svc, _ := newDressTestService(t)
	ctx, start := context.Background(), time.UnixMilli(1_800_000_000_000)
	now := start
	svc.SetNowFunc(func() time.Time { return now })

	for i := 1; i <= 2; i++ {
		got, err := svc.AddDressTime(ctx, 7, 20, 43200)
		if err != nil || got != start.Add(time.Duration(i)*fix46Month).UnixMilli() {
			t.Fatalf("box %d: %d, %v", i, got, err)
		}
	}
	if _, ok, err := svc.BeginMountDress(ctx, 7, 20); err != nil || !ok {
		t.Fatalf("ride: %v %v", ok, err)
	}
	dresses, worn := svc.loginInfo(t, 7)
	if dresses["20"] != start.Add(2*fix46Month).UnixMilli() || dresses["1"] != permanentExpiry || worn != 20 {
		t.Fatalf("login %v worn %d", dresses, worn)
	}

	now = start.Add(2 * fix46Month)
	if owned, _ := svc.IsOwnedDress(ctx, 7, 20); owned {
		t.Fatal("the mount is still owned after its time ran out")
	}
	if dresses, worn = svc.loginInfo(t, 7); dresses["20"] != 0 || worn != noDress {
		t.Fatalf("login after expiry %v worn %d", dresses, worn)
	}
	if wasRiding, err := svc.StopMountDress(ctx, 7); err != nil || !wasRiding {
		t.Fatalf("the dismount of an expired mount must still be broadcast: %v %v", wasRiding, err)
	}
	if got, err := svc.AddDressTime(ctx, 7, 20, 43200); err != nil || got != now.Add(fix46Month).UnixMilli() {
		t.Fatalf("box after expiry: %d, %v", got, err)
	}
}

func TestFix46_AddDressTimeRefusals(t *testing.T) {
	svc, _ := newDressTestService(t)
	ctx := context.Background()
	if _, err := svc.AddDressTime(ctx, 7, 1, 43200); !errors.Is(err, appitem.ErrMountPermanent) {
		t.Fatalf("permanent mount: %v", err)
	}
	if owned, _ := svc.IsOwnedDress(ctx, 7, 1); !owned {
		t.Fatal("the permanent mount was lost")
	}
	for _, id := range []int{0, 6, 21} {
		if _, err := svc.AddDressTime(ctx, 7, id, 43200); err == nil {
			t.Fatalf("dress %d has no template and must be refused", id)
		}
	}
}

func TestFix46_ParallelBoxesAllCount(t *testing.T) {
	svc, _ := newDressTestService(t)
	start := time.UnixMilli(1_800_000_000_000)
	svc.SetNowFunc(func() time.Time { return start })
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _ = svc.AddDressTime(context.Background(), 7, 20, 43200)
		}()
	}
	wg.Wait()
	if dresses, _ := svc.loginInfo(t, 7); dresses["20"] != start.Add(16*fix46Month).UnixMilli() {
		t.Fatalf("sixteen boxes gave %v", dresses["20"])
	}
}
