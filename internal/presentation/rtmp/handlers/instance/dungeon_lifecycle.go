// Dungeon run lifecycle coordinator: leave/evict, ChangeLine exit, reconnect/pre-login, 30s timeout/warnings, and leadership notices.
package instance

import (
	"context"
	"fmt"
	"math"
	"strconv"
	"sync"
	"time"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type DungeonRewardFlusher interface {
	FlushPendingForChar(ctx context.Context, conn *rtmp.Connection, char *domainchar.Character, sendCallbacks bool) (bagFull bool, notice string)
}

type NPCListPusher interface {
	PushNPCList(ctx context.Context, conn *rtmp.Connection, charID int64, mapID int, revealed map[int]struct{})
}

type npcListUpdate struct {
	mapID    int
	revealed map[int]struct{}
}

type DungeonLifecycle struct {
	runs         *dungeonrun.Service
	charSvc      *appchar.Service
	sceneSvc     *appscene.Service
	sceneMgr     *rtmp.SceneManager
	rtmpServer   *rtmp.Server
	rewards      DungeonRewardFlusher
	logger       *zap.Logger
	warnMinutes  []int
	noticeMu     sync.Mutex
	loginNotices map[int64]string
	npcPusher    NPCListPusher
	npcMu        sync.Mutex
	npcQueue     map[int64]npcListUpdate
	spawnQueue   map[int64]spawnUpdate

	spawnPayloader  SpawnPayloader
	onStepOut       func(charID int64)
	onLeave         func(run *dungeonrun.Run, charID int64)
	onPreLoginClose func(ctx context.Context, run *dungeonrun.Run, charID int64)
}

func NewDungeonLifecycle(
	runs *dungeonrun.Service,
	charSvc *appchar.Service,
	sceneSvc *appscene.Service,
	sceneMgr *rtmp.SceneManager,
	rtmpServer *rtmp.Server,
	logger *zap.Logger,
) *DungeonLifecycle {
	if logger == nil {
		logger = zap.NewNop()
	}
	d := &DungeonLifecycle{
		runs:         runs,
		charSvc:      charSvc,
		sceneSvc:     sceneSvc,
		sceneMgr:     sceneMgr,
		rtmpServer:   rtmpServer,
		logger:       logger,
		warnMinutes:  []int{10, 5, 1},
		loginNotices: make(map[int64]string),
		npcQueue:     make(map[int64]npcListUpdate),
		spawnQueue:   make(map[int64]spawnUpdate),
	}
	if runs != nil {
		runs.SetLeaderChangeCallback(d.NotifyLeaderChange)
		runs.SetVisibilityCallback(d.NotifyVisibility)
		runs.SetSpawnCallback(d.NotifySpawns)
	}
	return d
}

func (d *DungeonLifecycle) SetRewardFlusher(flusher DungeonRewardFlusher) {
	d.rewards = flusher
}

func (d *DungeonLifecycle) lookupConn(charID int64) *rtmp.Connection {
	if d.rtmpServer == nil || charID <= 0 {
		return nil
	}
	return d.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (d *DungeonLifecycle) safePoint(mapID int) (int, int) {
	if d.sceneSvc != nil {
		return d.sceneSvc.GetSafePoint(mapID)
	}
	return 2057, 1309
}

func (d *DungeonLifecycle) NotifyLeaderChange(run *dungeonrun.Run, _, newLeaderID int64) {
	if d == nil || run == nil || newLeaderID <= 0 {
		return
	}
	if run.Progress.Abandoned {
		d.expireRun(context.Background(), run)
		return
	}
	leaderName := fmt.Sprintf("#%d", newLeaderID)
	if d.charSvc != nil {
		if ch, err := d.charSvc.GetByID(context.Background(), newLeaderID); err == nil && ch != nil && ch.Name != "" {
			leaderName = ch.Name
		}
	}
	msg := fmt.Sprintf("%s đã trở thành trưởng nhóm mới của phiên phó bản.", leaderName)
	for _, mid := range run.ActiveMemberIDs() {
		if conn := d.lookupConn(mid); conn != nil {
			_ = conn.SendCallback("onSystemMidMsg", msg)
		}
	}
}

func (d *DungeonLifecycle) OnSceneLeaveRun(runID, charID int64, _, _ int) {
	if d == nil || d.runs == nil || runID <= 0 || charID <= 0 || d.steppedOut(runID, charID) {
		return
	}
	d.tellLeave(runID, charID)
	if _, err := d.runs.MarkLeft(context.Background(), runID, charID); err != nil {
		d.logger.Error("dungeon OnSceneLeaveRun failed", zap.Int64("run_id", runID), zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (d *DungeonLifecycle) OnGroupMemberRemoved(ctx context.Context, charID int64, reason string) {
	if d == nil || d.runs == nil || charID <= 0 {
		return
	}
	run, ok := d.runs.ActiveRunForChar(charID)
	if !ok || run == nil || run.FixedLeader() {
		return
	}
	conn := d.lookupConn(charID)
	if conn != nil && conn.IsInBattle() {
		d.runs.MarkPendingEvict(charID)
		_ = conn.SendCallback("onSystemMidMsg", "Bạn đã rời nhóm, sẽ được đưa ra khỏi phó bản sau khi kết thúc trận đấu.")
		return
	}
	if d.dropAbsent(ctx, run, charID, conn) {
		return
	}
	d.evictPlayer(ctx, run.ID, charID, conn, reason, true)
}

func (d *DungeonLifecycle) OnGroupLeaderChanged(ctx context.Context, oldLeaderID, newLeaderID int64) {
	if d == nil || d.runs == nil || oldLeaderID <= 0 || newLeaderID <= 0 {
		return
	}
	run, ok := d.runs.ActiveRunForChar(oldLeaderID)
	if !ok || run == nil || run.LeaderID != oldLeaderID {
		return
	}
	m, exists := run.Members[newLeaderID]
	if !exists || m == nil || m.Status != dungeonrun.MemberStatusIn {
		return
	}
	if _, err := d.runs.TransferLeader(ctx, run.ID, newLeaderID); err != nil {
		d.logger.Error("dungeon OnGroupLeaderChanged failed", zap.Int64("run_id", run.ID), zap.Int64("new_leader_id", newLeaderID), zap.Error(err))
	}
}

func (d *DungeonLifecycle) EvictForChannelChange(ctx context.Context, conn *rtmp.Connection, charID int64) (bool, int, int, int) {
	if d == nil || d.runs == nil || conn == nil || charID <= 0 {
		return false, 0, 0, 0
	}
	run, ok := d.runs.ActiveRunForChar(charID)
	oldMap, _ := conn.GetSceneInfo()
	if run.Rejoinable() && !dungeonrun.IsDungeonMap(oldMap) {
		return false, 0, 0, 0
	}
	if !ok && conn.GetInstanceRunID() <= 0 && !dungeonrun.IsDungeonMap(oldMap) {
		return false, 0, 0, 0
	}
	runID := conn.GetInstanceRunID()
	if run != nil {
		runID = run.ID
	}
	safeMap := dungeonrun.ExitMapOf(oldMap, run)
	safeX, safeY := d.safePoint(safeMap)
	channelID := conn.GetChannelID()

	if oldMap > 0 && d.sceneMgr != nil {
		d.sceneMgr.BroadcastToScene(channelID, oldMap, conn.ID, "onCharLeaveScene", charID)
	}
	conn.SetInstanceRunID(0)
	conn.SetSceneInfo(safeMap, charID)
	if d.sceneMgr != nil {
		if oldMap > 0 {
			d.sceneMgr.MoveToScene(channelID, oldMap, safeMap, conn)
		} else {
			d.sceneMgr.AddToScene(channelID, safeMap, conn)
		}
	}
	if d.charSvc != nil {
		_ = d.charSvc.UpdatePosition(ctx, charID, domainchar.Position{MapID: safeMap, X: safeX, Y: safeY})
	}
	if runID > 0 && !d.steppedOut(runID, charID) {
		d.tellLeave(runID, charID)
		if _, err := d.runs.MarkLeft(ctx, runID, charID); err != nil {
			d.logger.Error("dungeon EvictForChannelChange MarkLeft failed", zap.Int64("run_id", runID), zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	_ = conn.SendCallback("onCreateNpcs", map[string]interface{}{})
	_ = conn.SendCallback("onCreateBoss", map[string]interface{}{})
	_ = conn.SendCallback("onSceneEnter", safeMap, safeX, safeY, -1)
	_ = conn.SendCallback("onSystemMidMsg", "Đổi kênh sẽ rời khỏi phiên phó bản hiện tại.")
	return true, safeMap, safeX, safeY
}

func (d *DungeonLifecycle) evictPlayer(ctx context.Context, runID, charID int64, conn *rtmp.Connection, reason string, notifyLeader bool) {
	safeMap := d.exitMap(runID)
	leaving, _ := d.runs.GetRun(runID)
	safeX, safeY := d.safePoint(safeMap)
	if runID > 0 {
		d.tellLeave(runID, charID)
		var err error
		if notifyLeader {
			_, err = d.runs.MarkLeft(ctx, runID, charID)
		} else {
			_, err = d.runs.MarkLeftSilent(ctx, runID, charID)
		}
		if err != nil {
			d.logger.Error("dungeon evict MarkLeft failed", zap.Int64("run_id", runID), zap.Int64("char_id", charID), zap.Error(err))
		}
	}
	d.runs.ConsumePendingEvict(charID)
	if d.charSvc != nil {
		_ = d.charSvc.UpdatePosition(ctx, charID, domainchar.Position{MapID: safeMap, X: safeX, Y: safeY})
	}
	if conn == nil {
		return
	}
	oldMap, _ := conn.GetSceneInfo()
	chID := conn.GetChannelID()
	if oldMap > 0 && d.sceneMgr != nil {
		d.sceneMgr.BroadcastToScene(chID, oldMap, conn.ID, "onCharLeaveScene", charID)
	}
	conn.SetInstanceRunID(0)
	conn.SetSceneInfo(safeMap, charID)
	if d.sceneMgr != nil {
		if oldMap > 0 {
			d.sceneMgr.MoveToScene(chID, oldMap, safeMap, conn)
		} else {
			d.sceneMgr.AddToScene(chID, safeMap, conn)
		}
	}
	_ = conn.SendCallback("onCreateNpcs", map[string]interface{}{})
	_ = conn.SendCallback("onCreateBoss", map[string]interface{}{})
	_ = conn.SendCallback("onSceneEnter", safeMap, safeX, safeY, -1)
	if reason != "" {
		_ = conn.SendCallback("onSystemMidMsg", reason)
	}
	d.tellStepOut(leaving, charID)
}

func (d *DungeonLifecycle) HandlePreLogin(ctx *rtmp.RPCContext, char *domainchar.Character) {
	if d == nil || d.runs == nil || ctx == nil || ctx.Connection == nil || char == nil {
		return
	}
	d.takeNPCList(char.ID)
	d.takeSpawns(char.ID)
	if d.rewards != nil {
		if bagFull, notice := d.rewards.FlushPendingForChar(ctx.Context, ctx.Connection, char, false); bagFull && notice != "" {
			d.setLoginNotice(char.ID, notice)
		}
	}

	now := d.runs.Now()
	run, hasRun := d.runs.ActiveRunForChar(char.ID)
	pendingEvict := d.runs.HasPendingEvict(char.ID)
	canResume := hasRun &&
		!pendingEvict &&
		!run.Progress.Abandoned &&
		now.Before(run.EndAt) &&
		run.ChannelID == ctx.Connection.GetChannelID() &&
		d.runs.IsRunMap(run.ID, char.MapID) &&
		d.runs.StandsAtHome(run, char.MapID)

	if canResume {
		ctx.Connection.SetInstanceRunID(run.ID)
		remainMin := int(math.Ceil(run.EndAt.Sub(now).Minutes()))
		if remainMin < 1 {
			remainMin = 1
		}
		d.setLoginNotice(char.ID, fmt.Sprintf("Bạn đã quay lại phiên phó bản. Thời gian còn lại: %d phút.", remainMin))
		return
	}

	if !pendingEvict && run.Rejoinable() && !dungeonrun.IsDungeonMap(char.MapID) {
		return
	}
	if hasRun || dungeonrun.IsDungeonMap(char.MapID) {
		if hasRun && (pendingEvict || !run.Rejoinable()) {
			d.tellPreLoginClose(ctx.Context, run, char.ID)
			_, _ = d.runs.MarkLeft(ctx.Context, run.ID, char.ID)
		}
		d.runs.ConsumePendingEvict(char.ID)
		ctx.Connection.SetInstanceRunID(0)
		safeMap := dungeonrun.ExitMapOf(char.MapID, run)
		safeX, safeY := d.safePoint(safeMap)
		char.MapID = safeMap
		char.PosX = safeX
		char.PosY = safeY
		if d.charSvc != nil {
			_ = d.charSvc.UpdatePosition(ctx.Context, char.ID, domainchar.Position{MapID: safeMap, X: safeX, Y: safeY})
		}
	}
}

func (d *DungeonLifecycle) FlushPendingEvictAfterBattle(ctx context.Context, charID int64) {
	if d == nil || d.runs == nil || charID <= 0 {
		return
	}
	conn := d.lookupConn(charID)
	if conn != nil && conn.IsInBattle() {
		return
	}
	if d.runs.HasPendingEvict(charID) {
		var runID int64
		if r, ok := d.runs.ActiveRunForChar(charID); ok && r != nil {
			runID = r.ID
		}
		d.evictPlayer(ctx, runID, charID, conn, "Bạn đã rời nhóm nên được đưa ra khỏi phó bản.", true)
		return
	}
	if r, ok := d.runs.ActiveRunForChar(charID); ok && r != nil && !r.Rejoinable() && (r.Progress.Abandoned || !d.runs.Now().Before(r.EndAt)) {
		d.evictPlayer(ctx, r.ID, charID, conn, endReason(r), false)
		return
	}
	d.FlushNPCList(ctx, charID)
}

func (d *DungeonLifecycle) Tick(ctx context.Context, now time.Time) {
	if d == nil || d.runs == nil {
		return
	}
	for _, cid := range d.runs.PendingEvictCharIDs() {
		d.FlushPendingEvictAfterBattle(ctx, cid)
	}
	runs := d.runs.ListCachedActiveRuns()
	for _, run := range runs {
		if run == nil || run.Status != dungeonrun.RunStatusActive {
			continue
		}
		if (run.Progress.Abandoned || !now.Before(run.EndAt)) && !run.Rejoinable() {
			d.expireRun(ctx, run)
			continue
		}
		d.runs.SettleTimed(ctx, run.ID)
		remain := run.EndAt.Sub(now)
		for _, mark := range d.warnMinutes {
			if remain > time.Duration(mark)*time.Minute || run.Progress.WarnedMinutes[mark] {
				continue
			}
			_, err := d.runs.MutateProgress(ctx, run.ID, func(p *dungeonrun.Progress) bool {
				if p.WarnedMinutes == nil {
					p.WarnedMinutes = make(map[int]bool)
				}
				if p.WarnedMinutes[mark] {
					return false
				}
				p.WarnedMinutes[mark] = true
				return true
			})
			if err != nil {
				d.logger.Error("dungeon warn MutateProgress failed", zap.Int64("run_id", run.ID), zap.Int("mark", mark), zap.Error(err))
				continue
			}
			msg := fmt.Sprintf("Phiên phó bản sẽ kết thúc sau %d phút.", mark)
			for _, mid := range run.ActiveMemberIDs() {
				if conn := d.lookupConn(mid); conn != nil {
					_ = conn.SendCallback("onSystemMidMsg", msg)
				}
			}
		}
	}
}

func (d *DungeonLifecycle) expireRun(ctx context.Context, run *dungeonrun.Run) {
	activeIDs := run.ActiveMemberIDs()
	for _, mid := range activeIDs {
		conn := d.lookupConn(mid)
		if conn != nil && conn.IsInBattle() {
			continue
		}
		d.evictPlayer(ctx, run.ID, mid, conn, endReason(run), false)
	}
}
