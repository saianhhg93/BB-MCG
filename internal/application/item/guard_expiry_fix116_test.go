// Red-first tests for FIX_116 Part A: guard toggle allows permanent equipment (t = -1 or missing) and rejects timed gear.
package item

import (
	"context"
	"errors"
	"testing"
	"time"

	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"
)

func TestFix116GuardAllowsPermanentAndRejectsTimed(t *testing.T) {
	now := gametime.Now()
	cases := []struct {
		name      string
		props     map[string]interface{}
		wantError bool
	}{
		{
			name:  "string minus one",
			props: map[string]interface{}{"t": "-1"},
		},
		{
			name:  "int minus one",
			props: map[string]interface{}{"t": -1},
		},
		{
			name:  "float64 minus one",
			props: map[string]interface{}{"t": float64(-1)},
		},
		{
			name:  "missing t",
			props: map[string]interface{}{},
		},
		{
			name:      "future expiry",
			props:     map[string]interface{}{"t": now.Add(time.Hour).UnixMilli()},
			wantError: true,
		},
		{
			name:      "past expiry",
			props:     map[string]interface{}{"t": now.Add(-time.Hour).UnixMilli()},
			wantError: true,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := memrepo.NewItems()
			svc := NewService(repo, nil)
			gear := domainitem.NewItem(1, 1001, domainitem.ItemTypeEquipment, domainitem.SlotTypeBag, 0)
			gear.Properties = tc.props
			if err := repo.Create(context.Background(), gear); err != nil {
				t.Fatalf("create gear: %v", err)
			}

			got, err := svc.ToggleGuard(context.Background(), 1, gear.ID)
			if tc.wantError {
				if !errors.Is(err, refuseGuardExpiry) {
					t.Fatalf("ToggleGuard on err = %v, want %v", err, refuseGuardExpiry)
				}
				return
			}
			if err != nil {
				t.Fatalf("ToggleGuard on unexpected err: %v", err)
			}
			if !got.Guarded() {
				t.Fatalf("expected item to be guarded after turning guard on")
			}

			off, err := svc.ToggleGuard(context.Background(), 1, gear.ID)
			if err != nil {
				t.Fatalf("ToggleGuard off unexpected err: %v", err)
			}
			if off.Guarded() {
				t.Fatalf("expected item to be unguarded after turning guard off")
			}
		})
	}
}
