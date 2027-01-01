// Công Viên Trên Không handlers: who may enter, opening a run, the menu of the gatekeepers, and where every member stands.
package skypark

import (
	"context"
	"fmt"
	"slices"
	"strconv"
	"sync"
	"time"

	appchar "mcgame-server/internal/application/character"
	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appgroup "mcgame-server/internal/application/group"
	appitem "mcgame-server/internal/application/item"
	app "mcgame-server/internal/application/skypark"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/skypark"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	noteClosed  = "Lễ hội Công Viên Trên Không hiện chưa mở, hãy quay lại sau nhé!"
	noteLeader  = "Chỉ đội trưởng mới làm được việc này."
	noteBusy    = "Có thành viên đang trong trận đấu, hãy chờ trận kết thúc."
	noteOutside = "Bạn không ở trong lượt Công Viên Trên Không."
	noteFailed  = "Chưa lưu được, vui lòng thử lại."
	noteGone    = "Lúc này không làm được việc đó."
)

type Transporter interface {
	TransportPlayer(charID int64, mapID, x, y int) bool
}

type SafePoints interface {
	GetSafePoint(mapID int) (int, int)
}

type BattleStarter interface {
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
	IsCharacterInBattle(charID int64) bool
}

type AchievementDesk interface {
	AdvanceOne(ctx context.Context, charID, achievementID int64, by int) error
}

type Deps struct {
	Park         *app.Service
	Runs         *dungeonrun.Service
	Groups       *appgroup.Service
	Chars        *appchar.Service
	Items        *appitem.Service
	Achievements AchievementDesk
	Battles      BattleStarter
	Scenes       Transporter
	Places       SafePoints
	Server       *rtmp.Server
	Logger       *zap.Logger
}

type Handler struct {
	Deps
	mu      sync.Mutex
	busy    map[int64]bool
	parcels map[int64]parcel
	cleared time.Time
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, busy: make(map[int64]bool), parcels: make(map[int64]parcel)}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("answerMQDT", h.AnswerMQDT)
	dispatcher.Register("completeMQDT", h.CompleteMQDT)
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	if h.Server == nil || charID <= 0 {
		return nil
	}
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) inBattle(charID int64, conn *rtmp.Connection) bool {
	return (conn != nil && conn.IsInBattle()) || (h.Battles != nil && h.Battles.IsCharacterInBattle(charID))
}

func say(conn *rtmp.Connection, text string) {
	if conn != nil && text != "" {
		_ = conn.SendCallback("onSystemMidMsg", text)
	}
}

func (h *Handler) hold(runID int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if runID <= 0 || h.busy[runID] {
		return false
	}
	h.busy[runID] = true
	return true
}

func (h *Handler) release(runID int64) {
	h.mu.Lock()
	delete(h.busy, runID)
	h.mu.Unlock()
}

type teamMate struct {
	ID  int64
	AFK bool
}

func (h *Handler) group(ctx context.Context, charID int64) (team []teamMate, leader int64) {
	if h.Groups != nil {
		if g, err := h.Groups.GetGroupByMember(ctx, charID); err == nil && g != nil {
			for _, m := range g.Members {
				team = append(team, teamMate{ID: m.CharID, AFK: m.AFK})
			}
			return team, g.LeaderID
		}
	}
	return []teamMate{{ID: charID}}, charID
}

func (h *Handler) refusal(ctx context.Context, own *rtmp.Connection, mate teamMate) (string, int) {
	ch, err := h.Chars.GetByID(ctx, mate.ID)
	if err != nil || ch == nil {
		return noteFailed, 0
	}
	conn := h.conn(mate.ID)
	switch {
	case conn == nil || mate.AFK:
		return fmt.Sprintf("%s không có mặt trong đội.", ch.Name), 0
	case ch.Level < app.MinLevel:
		return fmt.Sprintf("%s chưa đủ cấp %d.", ch.Name, app.MinLevel), 0
	case h.inBattle(mate.ID, conn):
		return fmt.Sprintf("%s đang trong trận đấu.", ch.Name), 0
	case h.Runs.ActiveRunIDForChar(mate.ID) > 0:
		return fmt.Sprintf("%s đang ở trong một lượt phó bản khác.", ch.Name), 0
	}
	if mapID, _ := conn.GetSceneInfo(); mapID != app.TownMapID || conn.GetChannelID() != own.GetChannelID() {
		return fmt.Sprintf("%s không ở cùng kênh tại Tinh Linh Thành.", ch.Name), 0
	}
	return "", ch.Level
}

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) string {
	if !domain.IsOpen(h.Runs.Now()) {
		return noteClosed
	}
	team, leader := h.group(ctx.Context, charID)
	if leader != charID {
		return noteLeader
	}
	if len(team) > app.TeamMax {
		return fmt.Sprintf("Đội chỉ được tối đa %d người.", app.TeamMax)
	}
	ids, level := make([]int64, 0, len(team)), 0
	for _, mate := range team {
		ids = append(ids, mate.ID)
	}
	if !h.Runs.TryBeginEntry(ids) {
		return noteBusy
	}
	defer h.Runs.EndEntry(ids)
	for _, mate := range team {
		why, own := h.refusal(ctx.Context, ctx.Connection, mate)
		if why != "" {
			return why
		}
		level = max(level, own)
	}
	week, err := h.Park.Week(ctx.Context, ids)
	if err != nil {
		h.Logger.Error("sky park week not read", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	stage := app.NextStage(week)
	if stage > app.StageCount {
		return "Trong đội có người đã qua đủ sáu màn tuần này, tiến độ sẽ đặt lại vào 6 giờ sáng thứ Năm."
	}
	run, err := h.Park.Start(ctx.Context, charID, ctx.Connection.GetChannelID(), ids, level, stage)
	if err != nil {
		h.Logger.Error("sky park run not opened", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	for _, id := range ids {
		h.bringIn(run, id)
		if conn := h.conn(id); conn != nil {
			_ = conn.SendCallback("onOpenTKYYHInfoPanel", true)
		}
	}
	return ""
}

func (h *Handler) bringIn(run *dungeonrun.Run, charID int64) {
	conn, park := h.conn(charID), app.ParkOf(&run.Progress)
	if conn == nil || park == nil {
		return
	}
	conn.SetInstanceRunID(run.ID)
	x, y := h.Places.GetSafePoint(park.MapID())
	if !h.Scenes.TransportPlayer(charID, park.MapID(), x, y) {
		h.Logger.Error("sky park member not moved", zap.Int64("char_id", charID), zap.Int("map_id", park.MapID()))
	}
}

func (h *Handler) sendToTown(charID int64) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	conn.SetInstanceRunID(0)
	x, y := h.Places.GetSafePoint(app.TownMapID)
	h.Scenes.TransportPlayer(charID, app.TownMapID, x, y)
}

type crew struct {
	present  []int64
	fighting bool
}

func (c crew) has(charID int64) bool {
	return slices.Contains(c.present, charID)
}

func (h *Handler) crewOf(run *dungeonrun.Run, park *app.Park) crew {
	var out crew
	ids := run.ActiveMemberIDs()
	slices.SortFunc(ids, func(a, b int64) int { return run.Members[a].JoinOrder - run.Members[b].JoinOrder })
	for _, id := range ids {
		conn := h.conn(id)
		out.fighting = out.fighting || h.inBattle(id, conn)
		if conn == nil || conn.GetInstanceRunID() != run.ID {
			continue
		}
		if mapID, _ := conn.GetSceneInfo(); mapID == park.MapID() {
			out.present = append(out.present, id)
		}
	}
	return out
}

func (h *Handler) grouped(ctx context.Context, charID int64, among []int64) []int64 {
	team, _ := h.group(ctx, charID)
	var out []int64
	for _, id := range among {
		if slices.ContainsFunc(team, func(m teamMate) bool { return m.ID == id }) {
			out = append(out, id)
		}
	}
	return out
}
