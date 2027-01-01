// Playing a stage: scripts chosen at a host, the easier mode, fights, boxes, the quiz and battle results.
package skypark

import (
	"context"
	"errors"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	app "mcgame-server/internal/application/skypark"
	domainitem "mcgame-server/internal/domain/item"
	domain "mcgame-server/internal/domain/skypark"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) act(ctx *rtmp.RPCContext, charID int64, name, tail string) {
	runID := h.Runs.ActiveRunIDForChar(charID)
	if !h.hold(runID) {
		return
	}
	defer h.release(runID)
	run, park, ok := h.Park.RunOf(charID)
	if !ok {
		say(ctx.Connection, noteOutside)
		return
	}
	team := h.crewOf(run, park)
	npcID, _ := strconv.Atoi(tail)
	leader := run.LeaderID == charID
	switch {
	case !team.has(charID):
		say(ctx.Connection, noteOutside)
	case h.inBattle(charID, ctx.Connection):
		say(ctx.Connection, noteBusy)
	case name == "exit":
		h.exit(ctx, run, park, team, charID, tail == "yes")
	case !leader:
		say(ctx.Connection, noteLeader)
	case team.fighting:
		say(ctx.Connection, noteBusy)
	case name == "next":
		h.next(ctx, run, park, team, tail == "yes")
	case name == "done":
		h.complete(ctx, run, team)
	case npcID != 0 && !park.HostOf(npcID):
		say(ctx.Connection, noteGone)
	case name == "easy":
		h.easier(ctx, run, park, charID, npcID)
	case name == "fight":
		h.challenge(ctx, run, park, team, npcID)
	case name == "pass":
		h.pass(ctx, run, team, charID)
	}
}

func (h *Handler) failed(conn *rtmp.Connection, runID int64, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, app.ErrGone) {
		say(conn, noteGone)
		return true
	}
	h.Logger.Error("sky park step not saved", zap.Int64("run_id", runID), zap.Error(err))
	say(conn, noteFailed)
	return true
}

func (h *Handler) easier(ctx *rtmp.RPCContext, run *dungeonrun.Run, park *app.Park, charID int64, npcID int) {
	if !park.CanEase() {
		say(ctx.Connection, noteGone)
		return
	}
	unlock := h.Items.LockCharacter(charID)
	defer unlock()
	ledger := h.Items.OpenLedger(charID)
	items, err := h.Items.GetInventory(ctx.Context, charID)
	if err != nil {
		h.failed(ctx.Connection, run.ID, err)
		return
	}
	found := false
	for _, it := range items {
		if it != nil && it.TemplateID == app.EasyItemID && it.StackCount > 0 && it.SlotType == domainitem.SlotTypeBag {
			found = true
			err = ledger.Take(ctx.Context, it.ID, 1)
			break
		}
	}
	if !found {
		say(ctx.Connection, "Cần 1 Ghi Chép Vượt Ải trong túi để giảm độ khó.")
		return
	}
	if err == nil {
		err = h.Park.SetEasy(ctx.Context, run.ID, true)
	}
	if err != nil {
		err = errors.Join(err, ledger.Undo(ctx.Context))
	}
	rtmputils.SendLedgerBagUpdates(ctx.Context, ctx.Connection, h.Items, charID, ledger.Drain())
	if h.failed(ctx.Connection, run.ID, err) {
		return
	}
	h.tell(run, "Đội trưởng đã dùng Ghi Chép Vượt Ải, đối thủ của màn này yếu đi.")
	if _, now, ok := h.Park.RunOf(charID); ok {
		h.hostMenu(ctx.Connection, npcID, now, true, charID)
	}
}

func (h *Handler) tell(run *dungeonrun.Run, text string) {
	for _, id := range run.ActiveMemberIDs() {
		if conn := h.conn(id); conn != nil && conn.GetInstanceRunID() == run.ID {
			h.deliver(id, parcel{runID: run.ID, say: []string{text}})
		}
	}
}

func (h *Handler) challenge(ctx *rtmp.RPCContext, run *dungeonrun.Run, park *app.Park, team crew, npcID int) {
	if park.Cleared {
		say(ctx.Connection, "Màn này đã qua, không thể thách đấu lại.")
		return
	}
	switch park.Stage {
	case app.StageQuiz:
		res, err := h.Park.OpenQuiz(ctx.Context, run.ID)
		if h.failed(ctx.Connection, run.ID, err) {
			return
		}
		if res.Fight != nil {
			h.fight(ctx, res.Run, res.Park, *res.Fight, team.present)
			return
		}
		for _, id := range team.present {
			if conn := h.conn(id); conn != nil && !res.Park.Quiz.Finished(id) {
				_ = conn.SendCallback("onOpenMQDT", quizView(run.LeaderID, res.Park.Quiz, team.present))
			}
		}
	case app.StageBoxes:
		res, err := h.Park.StartHunt(ctx.Context, run.ID)
		if !h.failed(ctx.Connection, run.ID, err) {
			h.tell(res.Run, res.Say)
		}
	default:
		h.fight(ctx, run, park, app.Fight{Host: npcID, Slot: -1}, team.present)
	}
}

func (h *Handler) fight(ctx *rtmp.RPCContext, run *dungeonrun.Run, park *app.Park, f app.Fight, present []int64) interface{} {
	var fighters []int64
	for _, id := range present {
		if ch, err := h.Chars.GetByID(ctx.Context, id); err == nil && ch != nil && ch.CurrentHP > 0 {
			fighters = append(fighters, id)
		}
	}
	if len(fighters) == 0 {
		say(ctx.Connection, "Cả đội đã hết máu, hãy hồi phục trước.")
		return nil
	}
	power := domain.DefaultPowerPct
	if setting, open := domain.Open(h.Runs.Now()); open {
		power = setting.PowerPct
	}
	enemies, err := h.Park.Enemies(park, f, power, len(fighters))
	if err == nil {
		battle, startErr := h.Battles.StartStageBattle(ctx.Context, fighters, park.MapID(), ctx.Connection.GetChannelID(), enemies,
			ctx.Connection.IsPlayerInFront(), park.BattleContext(run.ID, f))
		if startErr == nil && battle != nil {
			return map[string]interface{}{"success": true, "battleId": battle.ID, "battleData": battle.ToDTO()}
		}
		err = errors.Join(errors.New("battle not started"), startErr)
	}
	h.Logger.Error("sky park battle not started", zap.Int64("run_id", run.ID), zap.Int("npc_id", f.Host), zap.Error(err))
	say(ctx.Connection, "Không thể bắt đầu trận đấu, vui lòng thử lại.")
	return nil
}

func (h *Handler) ClickSpawn(ctx *rtmp.RPCContext, charID int64, spawn dungeonrun.Spawn) interface{} {
	runID := h.Runs.ActiveRunIDForChar(charID)
	if !h.hold(runID) {
		return nil
	}
	defer h.release(runID)
	run, park, ok := h.Park.RunOf(charID)
	if !ok || park.MapID() != spawn.MapID {
		say(ctx.Connection, noteOutside)
		return nil
	}
	team := h.crewOf(run, park)
	if !team.has(charID) || h.inBattle(charID, ctx.Connection) {
		say(ctx.Connection, noteOutside)
		return nil
	}
	if spawn.NPCID != app.BoxNPC {
		h.openChest(ctx, run, park, spawn.Slot, charID)
		return nil
	}
	mates := h.grouped(ctx.Context, charID, team.present)
	for _, id := range mates {
		if h.inBattle(id, h.conn(id)) {
			say(ctx.Connection, noteBusy)
			return nil
		}
	}
	res, err := h.Park.OpenBox(ctx.Context, run.ID, spawn.Slot, charID)
	if h.failed(ctx.Connection, run.ID, err) {
		return nil
	}
	if res.Found {
		h.tell(res.Run, res.Say)
		h.rewardFinder(ctx.Context, charID, res.Tries)
		return nil
	}
	say(ctx.Connection, "Đây là hộp giả, Vận Xui xuất hiện!")
	return h.fight(ctx, res.Run, res.Park, *res.Fight, mates)
}

func (h *Handler) rewardFinder(ctx context.Context, charID int64, tries int) {
	achievement := int64(0)
	switch tries {
	case 0:
		achievement = app.AchievementFirstBox
	case app.BoxCount - 1:
		achievement = app.AchievementLastBox
	}
	if achievement == 0 || h.Achievements == nil {
		return
	}
	if err := h.Achievements.AdvanceOne(ctx, charID, achievement, 1); err != nil {
		h.Logger.Error("sky park achievement not saved", zap.Int64("char_id", charID), zap.Int64("achievement_id", achievement), zap.Error(err))
	}
}

func (h *Handler) pass(ctx *rtmp.RPCContext, run *dungeonrun.Run, team crew, charID int64) {
	if len(h.grouped(ctx.Context, charID, team.present)) != len(team.present) {
		say(ctx.Connection, "Vẫn còn người chưa vào lại nhóm của đội trưởng.")
		return
	}
	res, err := h.Park.PassHunt(ctx.Context, run.ID)
	if !h.failed(ctx.Connection, run.ID, err) {
		h.tell(res.Run, res.Say)
	}
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	res, err := h.Park.BattleEnded(ctx, ev)
	switch {
	case err == nil:
		h.tell(res.Run, res.Say)
	case !errors.Is(err, app.ErrGone) && !errors.Is(err, dungeonrun.ErrRunNotFound):
		h.Logger.Error("sky park battle result not saved", zap.Int64("run_id", ev.InstanceRunID), zap.Bool("won", ev.Won), zap.Error(err))
	}
}

func (h *Handler) RunScript(*rtmp.RPCContext, int64, string) bool {
	return false
}
