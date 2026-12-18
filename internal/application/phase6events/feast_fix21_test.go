// Regression tests for FIX_21.4 Feast.At date-range filtering in TakeFeastGift.
package phase6events

import (
	"context"
	"fmt"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

type feastTestItems struct {
	granted []string
}

func (f *feastTestItems) GrantItem(_ context.Context, _ int64, tid, qty int) error {
	f.granted = append(f.granted, fmt.Sprintf("%dx%d", tid, qty))
	return nil
}

type feastTestGD struct {
	feasts []*models.FeastTemplate
}

func (g *feastTestGD) ListFeasts() []*models.FeastTemplate           { return g.feasts }
func (g *feastTestGD) ListMytcSuits() []*models.MytcSuitTemplate     { return nil }
func (g *feastTestGD) ListMytcDetails() []*models.MytcDetailTemplate { return nil }

func TestTakeFeastGift_FiltersByFeastAtSchedule(t *testing.T) {
	ctx := context.Background()
	gd := &feastTestGD{
		feasts: []*models.FeastTemplate{
			{ID: 1, At: "new|2014/9/27/0/0/0-2014/10/3/23/59/0|anniversaryActive", Aw: 4724, Na: "Expired"},
			{ID: 2, At: "new|2026/12/1/0/0/0-2026/12/31/23/59/0", Aw: 4888, Na: "ActiveFeast"},
		},
	}

	c := &domainchar.Character{ID: 55, Name: "Feaster", BagSlotNum: 20}
	items := &feastTestItems{}
	svc := NewService(newSharedFeatureRepo(), &fakeCharRepo{char: c}, nil, gd, items, zap.NewNop())

	svc.nowFn = func() time.Time { return time.Date(2026, 11, 15, 12, 0, 0, 0, gametime.ICT) }
	if _, ok := svc.TakeFeastGift(ctx, 55); ok {
		t.Fatalf("expected TakeFeastGift to return false when only expired feast matches")
	}
	if len(items.granted) != 0 {
		t.Fatalf("expected 0 items granted when no active feast, got %+v", items.granted)
	}

	svc.nowFn = func() time.Time { return time.Date(2026, 12, 18, 12, 0, 0, 0, gametime.ICT) }
	if _, ok := svc.TakeFeastGift(ctx, 55); !ok {
		t.Fatalf("expected TakeFeastGift to succeed when active feast ID=2 matches")
	}
	if len(items.granted) != 1 || items.granted[0] != "4888x1" {
		t.Fatalf("expected active feast item 4888x1, got %+v", items.granted)
	}
}
