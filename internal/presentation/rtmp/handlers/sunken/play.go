// Playing a floor: clicks on its objects, the chest and the portal, battles and their results, and the clock of every run.
package sunken

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	appsunken "mcgame-server/internal/application/sunken"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/guard"

	"go.uber.org/zap"
)

const (
	quizPrefix   = "sunken_quiz_"
	tickInterval = 2 * time.Second

	noteGone    = "Mục tiêu này không còn ở đây."
	noteLeader  = "Chỉ trưởng nhóm mới làm được việc này."
	noteBusy    = "Đội đang trong trận đấu, hãy chờ trận kết thúc."
	noteOutside = "Bạn không ở trong lượt Thành Phố Chìm."
	noteFailed  = "Không thể lưu tiến độ, vui lòng thử lại."
)

type crew struct {
	present  []int64
	fighters []int64
	fighting bool
	leader   int64
}

func (h *Handler) crewOf(ctx context.Context, run *dungeonrun.Run, city *appsunken.City) crew {
	var out crew
	ids := run.ActiveMemberIDs()
	slices.SortFunc(ids, func(a, b int64) int { return run.Members[a].JoinOrder - run.Members[b].JoinOrder })
	afk := h.afk(ctx, run.LeaderID)
	for _, id := range ids {
		conn := h.conn(id)
		out.fighting = out.fighting || h.inBattle(id, conn)
		if conn == nil || conn.GetInstanceRunID() != run.ID || afk[id] {
			continue
		}
		if mapID, _ := conn.GetSceneInfo(); mapID != city.MapID() {
			continue
		}
		out.present = append(out.present, id)
		if out.leader == 0 || id == run.LeaderID {
			out.leader = id
		}
		if ch, err := h.Chars.GetByID(ctx, id); err == nil && ch != nil && ch.CurrentHP > 0 {
			out.fighters = append(out.fighters, id)
		}
	}
	return out
}

func (h *Handler) hold(runID int64) bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.busy[runID] {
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

func note(ctx *rtmp.RPCContext, text string) {
	if text != "" {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", text)
	}
}

func (h *Handler) ready(ctx *rtmp.RPCContext, charID int64) (*dungeonrun.Run, *appsunken.City, crew, string) {
	run, city, ok := h.City.RunOf(charID)
	if !ok {
		return nil, nil, crew{}, noteOutside
	}
	team := h.crewOf(ctx.Context, run, city)
	switch {
	case team.fighting:
		return nil, nil, crew{}, noteBusy
	case !slices.Contains(team.present, charID):
		return nil, nil, crew{}, noteOutside
	}
	return run, city, team, ""
}

func (h *Handler) ClickSpawn(ctx *rtmp.RPCContext, charID int64, spawn dungeonrun.Spawn) interface{} {
	runID := h.Runs.ActiveRunIDForChar(charID)
	if !h.hold(runID) {
		return nil
	}
	defer h.release(runID)
	run, city, team, refused := h.ready(ctx, charID)
	if refused == "" && appsunken.LeaderOnly(spawn.NPCID) && team.leader != charID {
		refused = noteLeader
	}
	if refused == "" && city.Cleared {
		if appsunken.IsPortal(spawn.NPCID) {
			h.usePortal(ctx.Context, run, city, team)
		} else {
			h.openChest(ctx, run, city, charID)
		}
		return nil
	}
	if refused == "" && len(team.fighters) == 0 {
		refused = "Cả đội đã hết máu, hãy hồi phục trước."
	}
	if refused != "" {
		note(ctx, refused)
		return nil
	}
	res, err := h.City.Touch(ctx.Context, run.ID, spawn, charID, team.present)
	return h.answerCaller(ctx, charID, spawn.Slot, team, res, err)
}

func (h *Handler) answerCaller(ctx *rtmp.RPCContext, charID int64, slot int, team crew, res appsunken.Result, err error) interface{} {
	if err != nil {
		if errors.Is(err, appsunken.ErrGone) {
			note(ctx, noteGone)
		} else {
			h.Logger.Error("sunken step not saved", zap.Int64("char_id", charID), zap.Error(err))
			note(ctx, noteFailed)
		}
		return nil
	}
	h.settle(ctx.Context, res)
	note(ctx, res.Note)
	if res.Ask {
		h.ask(ctx, res, charID, slot)
	}
	if res.Fight == nil {
		return nil
	}
	return h.fight(ctx, res, team)
}

func (h *Handler) fight(ctx *rtmp.RPCContext, res appsunken.Result, team crew) interface{} {
	enemies, err := h.City.Enemies(res.City, res.Fight, len(team.fighters))
	if err == nil {
		battle, startErr := h.Battles.StartStageBattle(ctx.Context, team.fighters, res.City.MapID(), ctx.Connection.GetChannelID(), enemies,
			ctx.Connection.IsPlayerInFront(), res.City.BattleContext(res.Run.ID, res.Fight))
		if startErr == nil && battle != nil {
			return map[string]interface{}{"success": true, "battleId": battle.ID, "battleData": battle.ToDTO()}
		}
		err = errors.Join(errors.New("battle not started"), startErr)
	}
	h.Logger.Error("sunken battle not started", zap.Int64("run_id", res.Run.ID), zap.Int("npc_id", res.Fight.NPC), zap.Error(err))
	note(ctx, "Không thể bắt đầu trận đấu, vui lòng thử lại.")
	return nil
}

func (h *Handler) ask(ctx *rtmp.RPCContext, res appsunken.Result, charID int64, slot int) {
	q, ok := h.City.Ask(res.Run, res.City, charID, slot)
	if !ok {
		note(ctx, "Hiện chưa có câu hỏi nào.")
		return
	}
	options := make([]map[string]interface{}, 0, len(q.Choices))
	for i, choice := range q.Choices {
		options = append(options, map[string]interface{}{"label": choice, "func": fmt.Sprintf("%s%d_%d", quizPrefix, q.Token, i)})
	}
	npcID, name := h.City.Speaker(res.City, slot)
	if err := ctx.Connection.SendCallbackSync("onList", npcID, name, q.Text, options); err != nil {
		h.Logger.Error("sunken question not sent", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (h *Handler) RunScript(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	rest, ok := strings.CutPrefix(funcID, quizPrefix)
	if !ok {
		return false
	}
	tokenPart, choicePart, _ := strings.Cut(rest, "_")
	token, errToken := strconv.ParseInt(tokenPart, 10, 64)
	choice, errChoice := strconv.Atoi(choicePart)
	runID := h.Runs.ActiveRunIDForChar(charID)
	if errToken != nil || errChoice != nil || !h.hold(runID) {
		return true
	}
	defer h.release(runID)
	run, _, team, refused := h.ready(ctx, charID)
	if refused == "" && len(team.fighters) == 0 {
		refused = "Cả đội đã hết máu, hãy hồi phục trước."
	}
	if refused != "" {
		note(ctx, refused)
		return true
	}
	res, err := h.City.Answer(ctx.Context, run.ID, charID, token, choice, team.present)
	h.answerCaller(ctx, charID, 0, team, res, err)
	return true
}

func (h *Handler) usePortal(ctx context.Context, run *dungeonrun.Run, city *appsunken.City, team crew) {
	h.payEveryone(ctx, run, city)
	if city.Finished() {
		h.endRun(ctx, run, city, appsunken.WhyBoss)
		return
	}
	res, err := h.City.NextStage(ctx, run.ID, city.Stage)
	if err != nil {
		h.Logger.Error("sunken stage not opened", zap.Int64("run_id", run.ID), zap.Error(err))
		return
	}
	for _, id := range team.present {
		h.bringIn(res.Run, res.City, id)
	}
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	res, err := h.City.BattleEnded(ctx, ev)
	switch {
	case err == nil:
		h.settle(ctx, res)
	case !errors.Is(err, appsunken.ErrGone) && !errors.Is(err, dungeonrun.ErrRunNotFound):
		h.Logger.Error("sunken battle result not saved", zap.Int64("run_id", ev.InstanceRunID), zap.Bool("won", ev.Won), zap.Error(err))
	}
}

func (h *Handler) Run(ctx context.Context) {
	guard.Every(ctx, h.Logger, "sunken city event", tickInterval, func() { h.Tick(ctx) })
}

func (h *Handler) Tick(ctx context.Context) {
	for _, run := range h.Runs.ListCachedActiveRuns() {
		if run.Dungeon == appsunken.DungeonKey && h.hold(run.ID) {
			guard.Do(h.Logger, "sunken city run", func() {
				defer h.release(run.ID)
				h.tickRun(ctx, run.ID)
			})
		}
	}
}

func (h *Handler) tickRun(ctx context.Context, runID int64) {
	run, ok := h.Runs.GetRun(runID)
	if !ok {
		return
	}
	city := appsunken.CityOf(&run.Progress)
	if city == nil || !h.Runs.Now().Before(run.EndAt) {
		h.endRun(ctx, run, city, appsunken.WhyTime)
		return
	}
	h.record(ctx, run)
	team := h.crewOf(ctx, run, city)
	if team.fighting || city.Cleared || len(team.present) == 0 {
		return
	}
	res, err := h.City.Tick(ctx, runID, team.present)
	if err != nil {
		h.Logger.Error("sunken floor clock not saved", zap.Int64("run_id", runID), zap.Error(err))
		return
	}
	if res.Changed {
		h.settle(ctx, res)
	}
}
