// FIX_102 R2 proof: a run that closes during a quiet floor check must give an error, not a panic.
package npc_test

import (
	"context"
	"testing"
	"time"

	appzombielair "mcgame-server/internal/application/zombielair"
)

func TestFix102R2_RunClosedDuringQuietCheckDoesNotPanic(t *testing.T) {
	ft := newZLFullTrip(t, 1)
	run := ft.enter(1)
	ft.startFloor(1)
	closed := false
	svc := appzombielair.NewService(appzombielair.Deps{
		Runs: ft.runSvc, Chars: ft.charSvc, Items: ft.itemSvc, Data: ft.gd,
		NowFn: func() time.Time {
			if !closed {
				closed = true
				_, _ = ft.runSvc.EndRun(context.Background(), run.ID)
			}
			return ft.now
		},
	})
	if _, changed, err := svc.ExpireFloor(context.Background(), run.ID); err == nil || changed {
		t.Fatalf("closed run: changed=%v err=%v", changed, err)
	}
}
