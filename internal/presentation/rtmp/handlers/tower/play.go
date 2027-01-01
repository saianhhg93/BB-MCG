// Climbing: fighting the guardian, saving the floor, paying floor EXP, and going up. News of a battle waits until it is played.
package tower

import (
	"context"
	"errors"
	"fmt"

	appcombat "mcgame-server/internal/application/combat"
	"mcgame-server/internal/application/dungeonrun"
	apptower "mcgame-server/internal/application/tower"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type parcel struct {
	say       []string
	exp       int64
	leveledUp bool
}

func (h *Handler) climb(ctx *rtmp.RPCContext, charID int64) (*dungeonrun.Run, *apptower.Climb, string) {
	run, c, ok := h.Tower.ClimbFor(charID)
	mapID, _ := ctx.Connection.GetSceneInfo()
	if !ok || mapID != apptower.MapID || ctx.Connection.GetInstanceRunID() != run.ID {
		return nil, nil, noteOutside
	}
	if ctx.Connection.IsInBattle() || h.Battles.IsCharacterInBattle(charID) {
		return nil, nil, noteBusy
	}
	return run, c, ""
}

func (h *Handler) fight(ctx *rtmp.RPCContext, charID int64, spawnID int) {
	run, c, refused := h.climb(ctx, charID)
	if refused == "" {
		if _, ok := h.Runs.FindSpawn(charID, apptower.MapID, spawnID); !ok {
			refused = "Ma Ảnh này không còn ở đây."
		} else if char, err := h.Chars.GetByID(ctx.Context, charID); err != nil || char == nil || char.CurrentHP <= 0 {
			refused = "Bạn đã hết máu, hãy hồi phục trước."
		}
	}
	if refused != "" {
		say(ctx, spawnID, refused)
		return
	}
	enemies, err := h.Tower.Enemies(c)
	if err == nil {
		_, err = h.Battles.StartStageBattle(ctx.Context, []int64{charID}, apptower.MapID, ctx.Connection.GetChannelID(), enemies,
			ctx.Connection.IsPlayerInFront(), h.Tower.BattleContext(run.ID, c))
	}
	if err != nil {
		h.Logger.Error("tower battle not started", zap.Int64("run_id", run.ID), zap.Int("floor", c.Floor), zap.Error(err))
		say(ctx, spawnID, "Không thể bắt đầu trận đấu, vui lòng thử lại.")
	}
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	if len(ev.PlayerIDs) == 0 {
		return
	}
	charID := ev.PlayerIDs[0]
	if !ev.Won {
		h.deliver(charID, parcel{say: []string{fmt.Sprintf("Khiêu chiến tầng %d thất bại. Hãy hồi phục rồi thử lại.", ev.StageFloor)}})
		return
	}
	c, err := h.Tower.BattleWon(ctx, ev.InstanceRunID, ev.StageFloor)
	if err != nil {
		if !errors.Is(err, apptower.ErrGone) && !errors.Is(err, dungeonrun.ErrRunNotFound) {
			h.Logger.Error("tower win not saved", zap.Int64("run_id", ev.InstanceRunID), zap.Int("floor", ev.StageFloor), zap.Error(err))
		}
		return
	}
	news := fmt.Sprintf("Đã vượt tầng %d. Gặp Dịch Chuyển Ảo Ma Tháp để lên tầng tiếp theo.", c.Floor)
	if run, ok := h.Runs.GetRun(ev.InstanceRunID); ok {
		if err := h.Tower.SaveFloor(ctx, run); err != nil {
			h.Logger.Error("tower floor not saved, will retry", zap.Int64("char_id", charID), zap.Int("floor", c.Floor), zap.Error(err))
		}
	}
	if c.Goal > 0 && c.Wins < c.Goal {
		news = fmt.Sprintf("%s Thử thách: %d/%d.", news, c.Wins, c.Goal)
	}
	if c.Goal > 0 && c.Wins == c.Goal {
		news += " Hoàn thành thử thách!"
	}
	h.deliver(charID, parcel{say: []string{news}})
	h.pay(ctx, ev.InstanceRunID, charID)
}

func (h *Handler) pay(ctx context.Context, runID, charID int64) {
	exp, err := h.Tower.TakeExp(ctx, runID)
	if err != nil || exp <= 0 {
		if err != nil {
			h.Logger.Error("tower exp not taken", zap.Int64("run_id", runID), zap.Error(err))
		}
		return
	}
	leveledUp, err := h.addExp(ctx, charID, exp)
	if err != nil {
		h.Logger.Error("tower exp not paid", zap.Int64("char_id", charID), zap.Int64("exp", exp), zap.Error(errors.Join(err, h.Tower.ReturnExp(ctx, runID, exp))))
		return
	}
	h.deliver(charID, parcel{exp: exp, leveledUp: leveledUp})
}

func (h *Handler) addExp(ctx context.Context, charID, exp int64) (bool, error) {
	defer h.Items.LockCharacter(charID)()
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return false, errors.Join(errors.New("character not loaded"), err)
	}
	char = char.Clone()
	leveledUp := char.GainExperience(exp)
	return leveledUp, h.Chars.Update(ctx, char)
}

func (h *Handler) deliver(charID int64, p parcel) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	if conn.IsInBattle() {
		h.mu.Lock()
		old := h.parcels[charID]
		h.parcels[charID] = parcel{say: append(old.say, p.say...), exp: old.exp + p.exp, leveledUp: old.leveledUp || p.leveledUp}
		h.mu.Unlock()
		return
	}
	h.hand(charID, conn, p)
}

func (h *Handler) hand(charID int64, conn *rtmp.Connection, p parcel) {
	for _, text := range p.say {
		_ = conn.SendCallback("onSystemMidMsg", text)
	}
	if p.exp <= 0 {
		return
	}
	var char *domainchar.Character
	char, err := h.Chars.GetByID(context.Background(), charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendExpAndLevelUpWithRefresh(context.Background(), conn, h.Items, char, p.exp, p.leveledUp)
	_ = conn.SendCallback("onSystemMidMsg", fmt.Sprintf("Nhận %d EXP vượt tháp.", p.exp))
}

func (h *Handler) AfterBattle(_ context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	p, ok := h.parcels[charID]
	delete(h.parcels, charID)
	h.mu.Unlock()
	if ok {
		h.hand(charID, conn, p)
	}
}

func (h *Handler) OnLogin(charID int64) {
	h.mu.Lock()
	delete(h.parcels, charID)
	h.mu.Unlock()
}

func (h *Handler) ascend(ctx *rtmp.RPCContext, charID int64, npcID int) {
	run, _, refused := h.climb(ctx, charID)
	if refused != "" {
		say(ctx, npcID, refused)
		return
	}
	c, err := h.Tower.Ascend(ctx.Context, run)
	h.arrive(ctx, charID, npcID, c, err)
}

func (h *Handler) jump(ctx *rtmp.RPCContext, charID int64, npcID int) {
	run, _, refused := h.climb(ctx, charID)
	if refused != "" {
		say(ctx, npcID, refused)
		return
	}
	c, err := h.Tower.JumpToMilestone(ctx.Context, run)
	if errors.Is(err, apptower.ErrGone) {
		say(ctx, npcID, "Bạn đã ở tầng 252 trở lên.")
		return
	}
	h.arrive(ctx, charID, npcID, c, err)
}

func (h *Handler) arrive(ctx *rtmp.RPCContext, charID int64, npcID int, c *apptower.Climb, err error) {
	switch {
	case err == nil:
		x, y := h.Places.GetSafePoint(apptower.MapID)
		h.Scenes.TransportPlayer(charID, apptower.MapID, x, y)
		_ = ctx.Connection.SendCallback("onSystemMidMsg", fmt.Sprintf("%s tầng %d.", apptower.Name, c.Floor))
	case errors.Is(err, apptower.ErrNotBeaten):
		say(ctx, npcID, "Phải đánh bại Ma Ảnh ở tầng này mới có thể lên tầng cao hơn.")
	case errors.Is(err, apptower.ErrTop):
		say(ctx, npcID, noteTop)
	case errors.Is(err, apptower.ErrLocked):
		say(ctx, npcID, "Khiêu chiến cần có trình tự, bạn chưa khiêu chiến ở tầng 252, không thể chuyển")
	case errors.Is(err, apptower.ErrGone):
	default:
		h.Logger.Error("tower floor not changed", zap.Int64("char_id", charID), zap.Error(err))
		say(ctx, npcID, noteFailed)
	}
}
