// FIX_33 Bug 1 tests verifying timed item expiry timestamps (ICT ms) and reusable pass consumption.
package item

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func TestFIX33_ComputeAndParseItemExpiry(t *testing.T) {
	base := time.Date(2026, 12, 19, 10, 0, 0, 0, gametime.ICT)

	if got := ComputeTemplateExpiryValue(-1, base); got != "-1" {
		t.Fatalf("permanent item expected -1, got %q", got)
	}
	got7d := ComputeTemplateExpiryValue(10080, base)
	ms7d, err := strconv.ParseInt(got7d, 10, 64)
	if err != nil {
		t.Fatalf("invalid 7d expiry: %q", got7d)
	}
	want7d := base.Add(7 * 24 * time.Hour).UnixMilli()
	if ms7d != want7d {
		t.Fatalf("7d expiry mismatch: got %d want %d", ms7d, want7d)
	}

	gotAbs := ComputeTemplateExpiryValue(202612312359, base)
	msAbs, err := strconv.ParseInt(gotAbs, 10, 64)
	if err != nil || msAbs <= expiryAbsoluteThreshold {
		t.Fatalf("12-digit absolute expiry failed: %q err=%v", gotAbs, err)
	}

	if _, ok := ParseInstanceExpiryMs(map[string]interface{}{"t": 10080}); ok {
		t.Fatalf("corrupted minute duration 10080 must not parse as valid ms timestamp")
	}
	if ms, ok := ParseInstanceExpiryMs(map[string]interface{}{"t": got7d}); !ok || ms != want7d {
		t.Fatalf("valid ms timestamp failed parse: ok=%v ms=%d", ok, ms)
	}
}

func TestFIX33_TimedReusablePassNotConsumedBeforeExpiry(t *testing.T) {
	ctx := context.Background()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	b1, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1515, Name: "Tiêu Diêu Phù (7 ngày)", T: 10080, StackMax: 1})
	b2, _ := json.Marshal(models.ItemTemplateTemplate{ID: 1036, Name: "Tiêu Diêu Phù", T: -1, StackMax: 99999})
	_ = mgr.GetCache().LoadTable(models.TableItemTemplate, []json.RawMessage{b1, b2})

	pass := domainitem.NewItem(10, 1515, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 1)
	pass.ID = 101
	pass.StackCount = 1
	pass.Properties = map[string]interface{}{"t": strconv.FormatInt(gametime.Now().Add(7*24*time.Hour).UnixMilli(), 10)}

	expiredPass := domainitem.NewItem(10, 1515, domainitem.ItemTypeConsumable, domainitem.SlotTypeBag, 2)
	expiredPass.ID = 102
	expiredPass.StackCount = 1
	expiredPass.Properties = map[string]interface{}{"t": strconv.FormatInt(gametime.Now().Add(-1*time.Hour).UnixMilli(), 10)}

	repo := newItemServiceTestRepo()
	repo.items[pass.ID] = pass
	repo.items[expiredPass.ID] = expiredPass

	svc := NewService(repo, zap.NewNop())
	svc.SetGameDataManager(mgr)

	used, tid, consumed, expired, err := svc.UseOrConsumePreferredItem(ctx, 10, []int{1515, 1036})
	if err != nil {
		t.Fatalf("UseOrConsumePreferredItem err=%v", err)
	}
	if used == nil || used.ID != 101 || tid != 1515 || consumed {
		t.Fatalf("expected active pass reused without consumption: used=%v tid=%d consumed=%v", used, tid, consumed)
	}
	if _, stillExists := repo.items[101]; !stillExists {
		t.Fatalf("active 7d pass must remain in bag")
	}
	if len(expired) > 0 {
		t.Fatalf("expected expiredPass deleted only when encountered, got %v", expired)
	}
}
