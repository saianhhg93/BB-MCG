// A guarded wing cannot be used up by either fusion.
package wing

import (
	"context"
	"errors"
	"testing"

	pkgerrors "mcgame-server/pkg/errors"
)

func TestGuardedWingIsNotFused(t *testing.T) {
	svc, repo := newFusionWorld(t, 2, 4, 0)
	repo.items[4].SetGuarded(true)
	want := len(repo.items)
	if _, err := svc.WingJoin(context.Background(), 30, 1, []int64{2, 3, 4, 5}); !errors.Is(err, pkgerrors.ErrItemGuarded) || len(repo.items) != want {
		t.Fatalf("join: %v, %d wings", err, len(repo.items))
	}
	if _, err := svc.WingSeniorJoin(context.Background(), 30, 1, []int64{2, 3, 4}); !errors.Is(err, pkgerrors.ErrItemGuarded) || len(repo.items) != want {
		t.Fatalf("senior join: %v, %d wings", err, len(repo.items))
	}
}
