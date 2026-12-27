// Per-run NPCs on screen: tells members on the map which NPCs came or went, and shares hunt progress with the group.
//
// A member still watching a battle gets the difference afterwards, measured from what that member last saw.
package instance

import (
	"context"
	"strconv"

	"mcgame-server/internal/application/dungeonrun"
	"mcgame-server/internal/infrastructure/rtmp"
)

type SpawnPayloader interface {
	SpawnPayload(spawn dungeonrun.Spawn) map[string]interface{}
}

type spawnUpdate struct {
	runID  int64
	mapID  int
	before []dungeonrun.Spawn
}

func (d *DungeonLifecycle) SetSpawnPayloader(p SpawnPayloader) {
	d.spawnPayloader = p
}

func (d *DungeonLifecycle) sendSpawnDiff(conn *rtmp.Connection, before, now []dungeonrun.Spawn) {
	kept := make(map[int]bool, len(now))
	for _, sp := range now {
		kept[sp.ID] = true
	}
	known := make(map[int]bool, len(before))
	for _, sp := range before {
		known[sp.ID] = true
		if !kept[sp.ID] {
			_ = conn.SendCallback("onNpcOff", sp.ID)
		}
	}
	for _, sp := range now {
		if !known[sp.ID] {
			payload := d.spawnPayloader.SpawnPayload(sp)
			payload["id"] = sp.ID
			payload["map"] = strconv.Itoa(sp.MapID)
			_ = conn.SendCallback("onNpcOn", payload)
		}
	}
}

func (d *DungeonLifecycle) NotifySpawns(run *dungeonrun.Run, mapID int, before, now []dungeonrun.Spawn) {
	if d == nil || run == nil || d.spawnPayloader == nil {
		return
	}
	for _, charID := range run.ActiveMemberIDs() {
		conn := d.lookupConn(charID)
		if conn == nil {
			continue
		}
		if curMap, _ := conn.GetSceneInfo(); curMap != mapID {
			continue
		}
		if conn.IsInBattle() {
			d.npcMu.Lock()
			if pending, ok := d.spawnQueue[charID]; !ok || pending.mapID != mapID || pending.runID != run.ID {
				d.spawnQueue[charID] = spawnUpdate{runID: run.ID, mapID: mapID, before: before}
			}
			d.npcMu.Unlock()
			continue
		}
		d.sendSpawnDiff(conn, before, now)
	}
}

func (d *DungeonLifecycle) takeSpawns(charID int64) (spawnUpdate, bool) {
	d.npcMu.Lock()
	defer d.npcMu.Unlock()
	pending, ok := d.spawnQueue[charID]
	delete(d.spawnQueue, charID)
	return pending, ok
}

func (d *DungeonLifecycle) flushSpawns(charID int64) {
	pending, ok := d.takeSpawns(charID)
	if !ok || d.spawnPayloader == nil {
		return
	}
	conn := d.lookupConn(charID)
	if conn == nil || d.runs.ActiveRunIDForChar(charID) != pending.runID {
		return
	}
	if curMap, _ := conn.GetSceneInfo(); curMap != pending.mapID {
		return
	}
	d.sendSpawnDiff(conn, pending.before, d.runs.SpawnsFor(charID, pending.mapID))
}

func (d *DungeonLifecycle) OnMapBattleWon(ctx context.Context, mapID int, playerIDs []int64, creatureIDs []int) {
	if d == nil || d.runs == nil {
		return
	}
	run, notice := d.runs.RecordHunt(ctx, mapID, playerIDs, creatureIDs)
	if run == nil || notice == "" {
		return
	}
	for _, charID := range run.ActiveMemberIDs() {
		if conn := d.lookupConn(charID); conn != nil {
			_ = conn.SendCallback("onSystemMidMsg", notice)
		}
	}
}
