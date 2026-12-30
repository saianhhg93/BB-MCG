// Floor countdown ticker for Sào Huyệt Cương Thi: despawns zombies at 10 minutes and sends 5m/1m warnings.
package zombielair

import (
	"context"
	"errors"
	"fmt"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	appzombielair "mcgame-server/internal/application/zombielair"

	"go.uber.org/zap"
)

const tickInterval = 2 * time.Second

func (h *Handler) Run(ctx context.Context) {
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			h.Tick(ctx)
		}
	}
}

func (h *Handler) Tick(ctx context.Context) {
	if h.Runs == nil || h.Lair == nil {
		return
	}
	now := h.Lair.Now()
	for _, run := range h.Runs.ListCachedActiveRuns() {
		if run == nil || run.Dungeon != appzombielair.DungeonKey {
			continue
		}
		l := appzombielair.LairOf(&run.Progress)
		if l == nil || l.Phase != appzombielair.PhaseHunt {
			continue
		}
		_, expired, err := h.Lair.ExpireFloor(ctx, run.ID)
		if err != nil {
			if !errors.Is(err, dungeonrun.ErrRunNotFound) {
				h.Logger.Error("zombie lair ExpireFloor failed", zap.Int64("run_id", run.ID), zap.Error(err))
			}
			continue
		}
		if expired {
			midMsg(h.conn(run.LeaderID), "Đã hết 10 phút! Cương thi đã biến mất, hãy gặp Tiểu Cương Thi để bắt đầu lại.")
			continue
		}
		rem := time.Unix(l.FloorEndUnix, 0).Sub(now)
		for _, mark := range appzombielair.FloorWarnMarks {
			if rem > time.Duration(mark)*time.Minute || l.Warned[mark] {
				continue
			}
			_, warned, wErr := h.Lair.WarnFloor(ctx, run.ID, mark)
			if wErr != nil {
				if !errors.Is(wErr, dungeonrun.ErrRunNotFound) {
					h.Logger.Error("zombie lair WarnFloor failed", zap.Int64("run_id", run.ID), zap.Int("mark", mark), zap.Error(wErr))
				}
				continue
			}
			if warned {
				midMsg(h.conn(run.LeaderID), fmt.Sprintf("Thời gian tầng %d còn khoảng %d phút!", l.Floor, mark))
			}
		}
	}
}
