// Sends a stored duel to the battle screen. The Flash client looks up the owner (cid) of every pet on the viewer's map, for the pet's
// outfit, and stops with an error when that player is not there, so the owner is only sent for the viewer's own pets. It also opens its
// first round two seconds after the start, which wipes a sequence that is already playing, so the rounds follow a little later.
package petarena

import (
	"fmt"
	"maps"
	"sync"
	"time"

	"mcgame-server/internal/infrastructure/rtmp"
)

const replayRoundsDelay = 2500 * time.Millisecond

type replayQueue struct {
	mu      sync.Mutex
	delay   time.Duration
	pending map[int64]*time.Timer
}

func (q *replayQueue) schedule(viewer int64, send func()) {
	q.mu.Lock()
	defer q.mu.Unlock()
	if old := q.pending[viewer]; old != nil {
		old.Stop()
	}
	if q.pending == nil {
		q.pending = make(map[int64]*time.Timer)
	}
	var timer *time.Timer
	timer = time.AfterFunc(q.delay, func() {
		q.mu.Lock()
		current := q.pending[viewer] == timer
		if current {
			delete(q.pending, viewer)
		}
		q.mu.Unlock()
		if current {
			send()
		}
	})
	q.pending[viewer] = timer
}

func (h *Handler) sendReplay(ctx *rtmp.RPCContext, start map[string]interface{}, rounds []interface{}) (interface{}, error) {
	viewer, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	h.push(ctx, "onBattleReplay", replayStart(start, viewer))
	h.replays.schedule(viewer, func() { h.push(ctx, "onBattlePlayList", rounds) })
	return true, nil
}

func replayStart(start map[string]interface{}, viewer int64) map[string]interface{} {
	units, ok := start["cList"].(map[string]interface{})
	if !ok {
		return start
	}
	shown := make(map[string]interface{}, len(units))
	for seat, unit := range units {
		if row, ok := unit.(map[string]interface{}); ok && fmt.Sprint(row["cid"]) != fmt.Sprint(viewer) {
			row = maps.Clone(row)
			delete(row, "cid")
			unit = row
		}
		shown[seat] = unit
	}
	out := maps.Clone(start)
	out["cList"] = shown
	return out
}
