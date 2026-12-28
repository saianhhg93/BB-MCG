// The day of a player and the visit itself: chest colour, entry, the end with or without the chest, and the way out.
package maze

import (
	"context"
	"errors"
	"fmt"

	"mcgame-server/internal/application/dungeonrun"
	appmaze "mcgame-server/internal/application/maze"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) today(v *visit) (appmaze.Day, bool) {
	day, err := h.Maze.Today(v.Context, v.charID)
	if err != nil {
		h.failed(v, "day not read", err)
		return appmaze.Day{Colour: 1}, false
	}
	return day, true
}

func (h *Handler) preData(v *visit, _ []interface{}) interface{} {
	day, _ := h.today(v)
	return day.Wire()
}

func (h *Handler) refresh(v *visit, _ []interface{}) interface{} {
	day, ok := h.today(v)
	if !ok {
		return day.Wire()
	}
	if day.Colour >= appmaze.MaxColour {
		note(v.Connection, "Rương đã ở phẩm chất cao nhất.")
		return day.Wire()
	}
	better, gold := h.Maze.Refreshed(day)
	if !h.trade(v, gold, nil, func() error { return h.Maze.SaveDay(v.Context, v.charID, better) }) {
		return day.Wire()
	}
	return better.Wire()
}

func (h *Handler) refusal(v *visit) string {
	if v.Connection.IsInBattle() || h.Battles.IsCharacterInBattle(v.charID) {
		return noteBusy
	}
	mapID, _ := v.Connection.GetSceneInfo()
	if _, busy := h.Runs.ActiveRunForChar(v.charID); busy || dungeonrun.IsDungeonMap(mapID) {
		return "Bạn đang ở trong một phiên phó bản khác."
	}
	if h.Groups == nil {
		return ""
	}
	group, err := h.Groups.GetGroupByMember(v.Context, v.charID)
	if err != nil {
		return "Không thể kiểm tra trạng thái nhóm."
	}
	if group != nil && len(group.Members) > 1 {
		return "Mê Trận chỉ đi một mình, hãy rời nhóm trước."
	}
	return ""
}

func (h *Handler) enter(v *visit, _ []interface{}) interface{} {
	refused := h.refusal(v)
	if refused != "" {
		note(v.Connection, refused)
		return false
	}
	char, err := h.Chars.GetByID(v.Context, v.charID)
	if err != nil || char == nil {
		h.failed(v, "character not read", err)
		return false
	}
	if char.Level < appmaze.MinLevel {
		note(v.Connection, fmt.Sprintf("Cần đạt cấp %d trở lên để vào %s.", appmaze.MinLevel, appmaze.Name))
		return false
	}
	day, ok := h.today(v)
	if !ok {
		return false
	}
	if day.Entries <= 0 {
		note(v.Connection, "Bạn đã hết lượt vào Mê Trận hôm nay.")
		return false
	}
	if !h.Runs.TryBeginEntry([]int64{v.charID}) {
		return false
	}
	defer h.Runs.EndEntry([]int64{v.charID})
	used := day
	used.Entries--
	if err := h.Maze.SaveDay(v.Context, v.charID, used); err != nil {
		h.failed(v, "entry not taken", err)
		return false
	}
	run, err := h.Maze.Start(v.Context, v.charID, v.Connection.GetChannelID(), char.Level, day.Colour)
	if err == nil && !h.goIn(v, run) {
		err = errors.New("not moved to the maze")
	}
	if err != nil {
		h.failed(v, "not opened, entry given back", errors.Join(err, h.Maze.SaveDay(v.Context, v.charID, day)))
		return false
	}
	note(v.Connection, fmt.Sprintf("Đã vào %s với rương phẩm chất %d. Thời gian: %d phút.", appmaze.Name, day.Colour, appmaze.RunMinutes))
	return true
}

func (h *Handler) goIn(v *visit, run *dungeonrun.Run) bool {
	x, y := h.Places.GetSafePoint(appmaze.MapID)
	v.Connection.SetInstanceRunID(run.ID)
	if h.Scenes.TransportPlayer(v.charID, appmaze.MapID, x, y) {
		return true
	}
	v.Connection.SetInstanceRunID(0)
	if _, err := h.Runs.EndRun(v.Context, run.ID); err != nil {
		h.Logger.Error("maze visit not closed", zap.Int64("run_id", run.ID), zap.Error(err))
	}
	return false
}

func (h *Handler) mazeData(v *visit, _ []interface{}) interface{} {
	refused := h.enterable(v)
	if refused == noteOutside {
		return map[string]interface{}{}
	}
	if refused == "" {
		h.later(v.charID, settleDelay)
	}
	return v.walk.Wire()
}

func (h *Handler) leaveNow(v *visit, _ []interface{}) interface{} {
	switch h.enterable(v) {
	case noteOutside:
		return true
	case noteBusy:
		note(v.Connection, noteBusy)
		h.showWalk(v.Connection, v.walk)
		return false
	}
	if h.over(v) {
		return true
	}
	return h.exit(v, v.run)
}

func (h *Handler) exit(v *visit, run *dungeonrun.Run) bool {
	if !h.payExp(v.Context, run.ID, v.charID) {
		note(v.Connection, noteFailed)
		return false
	}
	if _, err := h.Runs.MarkLeft(v.Context, run.ID, v.charID); err != nil {
		h.failed(v, "visit not closed", err)
		return false
	}
	v.Connection.SetInstanceRunID(0)
	h.OnLeave(run, v.charID)
	x, y := h.Places.GetSafePoint(appmaze.ExitMapID)
	h.Scenes.TransportPlayer(v.charID, appmaze.ExitMapID, x, y)
	return true
}

func (h *Handler) OnLeave(run *dungeonrun.Run, charID int64) {
	if run == nil || run.Dungeon != appmaze.DungeonKey {
		return
	}
	h.mu.Lock()
	delete(h.parcels, charID)
	delete(h.questions, charID)
	h.mu.Unlock()
	if conn := h.conn(charID); conn != nil && conn.IsWebSocket() {
		_ = conn.SendCallback("leaveMaze")
	}
}

func (h *Handler) over(v *visit) bool {
	if v.walk.End == "" {
		return false
	}
	if !h.payExp(v.Context, v.run.ID, v.charID) {
		note(v.Connection, noteFailed)
		return true
	}
	if v.walk.End == appmaze.EndLost {
		note(v.Connection, "Đã hết Lực Hành Động, bạn phải rời Mê Trận và không nhận được rương.")
		h.exit(v, v.run)
		return true
	}
	if h.payChest(v) {
		h.exit(v, v.run)
	}
	return true
}

func (h *Handler) payChest(v *visit) bool {
	reward, medalPct := appmaze.FinalReward(v.walk.Level, v.walk.Colour)
	first, err := h.Runs.SetPendingReward(v.Context, v.run.ID, v.charID, reward)
	if err != nil {
		h.failed(v, "chest not saved", err)
		return false
	}
	note(v.Connection, "Chúc mừng bạn đã đến Điểm Cuối của Mê Trận!")
	if first {
		h.payExtras(v, medalPct)
	}
	char, err := h.Chars.GetByID(v.Context, v.charID)
	if err != nil || char == nil {
		h.Logger.Error("maze chest waits for the next login", zap.Int64("char_id", v.charID), zap.Error(err))
		return true
	}
	_, notice := h.Rewards.FlushPendingForChar(v.Context, v.Connection, char, true)
	note(v.Connection, notice)
	return true
}

func (h *Handler) payExtras(v *visit, medalPct int) {
	if h.Daily != nil {
		if err := h.Daily.RecordTask(v.Context, v.charID, appmaze.ActivityID, 1); err != nil {
			h.Logger.Error("maze daily task not counted", zap.Int64("char_id", v.charID), zap.Error(err))
		}
	}
	if h.Medals == nil || h.Maze.Roll(100) >= medalPct {
		return
	}
	if _, _, err := h.Medals.AddMedalToBag(v.Context, v.charID, appmaze.MedalID, 1); err != nil {
		h.Logger.Error("maze medal not given", zap.Int64("char_id", v.charID), zap.Error(err))
		note(v.Connection, "Không thể nhận huy chương, hãy kiểm tra chỗ trống trong túi huy chương.")
		return
	}
	note(v.Connection, "Nhận 1 huy chương từ rương Mê Trận.")
}

func (h *Handler) OnLogin(charID int64) {
	h.mu.Lock()
	delete(h.parcels, charID)
	delete(h.questions, charID)
	h.mu.Unlock()
	if _, _, ok := h.Maze.WalkFor(charID); ok {
		h.later(charID, loginDelay)
	}
}

func (h *Handler) visitOf(charID int64) *visit {
	conn := h.conn(charID)
	if conn == nil {
		return nil
	}
	return &visit{RPCContext: &rtmp.RPCContext{Context: context.Background(), ConnID: conn.ID, Connection: conn}, charID: charID}
}
