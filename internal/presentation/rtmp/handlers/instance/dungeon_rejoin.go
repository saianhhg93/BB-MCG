// Members of rejoinable dungeons: stepping out keeps their place in the run, and leaving the group drops them where they stand.
package instance

import (
	"context"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (d *DungeonLifecycle) SetStepOutHook(fn func(charID int64)) {
	d.onStepOut = fn
}

func (d *DungeonLifecycle) SetLeaveHook(fn func(run *dungeonrun.Run, charID int64)) {
	d.onLeave = fn
}

func (d *DungeonLifecycle) SetPreLoginCloseHook(fn func(ctx context.Context, run *dungeonrun.Run, charID int64)) {
	d.onPreLoginClose = fn
}

func (d *DungeonLifecycle) tellPreLoginClose(ctx context.Context, run *dungeonrun.Run, charID int64) {
	if run != nil && d.onPreLoginClose != nil {
		d.onPreLoginClose(ctx, run, charID)
	}
}

func (d *DungeonLifecycle) tellLeave(runID, charID int64) {
	if run, ok := d.runs.GetRun(runID); ok && d.onLeave != nil {
		d.onLeave(run, charID)
	}
}

func (d *DungeonLifecycle) steppedOut(runID, charID int64) bool {
	run, ok := d.runs.GetRun(runID)
	if !ok || !run.Rejoinable() {
		return false
	}
	if d.onStepOut != nil {
		d.onStepOut(charID)
	}
	return true
}

func (d *DungeonLifecycle) exitMap(runID int64) int {
	run, _ := d.runs.GetRun(runID)
	return dungeonrun.ExitMapOf(0, run)
}

func (d *DungeonLifecycle) tellStepOut(run *dungeonrun.Run, charID int64) {
	if d.onStepOut != nil && run.Rejoinable() {
		d.onStepOut(charID)
	}
}

func (d *DungeonLifecycle) dropAbsent(ctx context.Context, run *dungeonrun.Run, charID int64, conn *rtmp.Connection) bool {
	if !run.Rejoinable() || (conn != nil && conn.GetInstanceRunID() == run.ID) {
		return false
	}
	if _, err := d.runs.MarkLeft(ctx, run.ID, charID); err != nil {
		d.logger.Error("absent dungeon member not removed", zap.Int64("run_id", run.ID), zap.Int64("char_id", charID), zap.Error(err))
	}
	return true
}
