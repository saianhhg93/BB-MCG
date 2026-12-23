// Open-sourced by BaoLT

// Challenges and replays. The defender, when online, gets the same report with guest:true. A replay is pushed as
// onBattleReplay + onBattlePlayList; its last frame carries the end marker, so no onWatchEnd follows (it would close
// the H5 battle view at once).
package petarena

import (
	"errors"
	"fmt"
	"strconv"

	apppetarena "mcgame-server/internal/application/petarena"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

const diaryPetArena = "26"

func (h *Handler) PetArenaFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handlePetArenaFight(ctx, args, false)
}

func (h *Handler) PetArenaFightActivity(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handlePetArenaFight(ctx, args, true)
}

func (h *Handler) handlePetArenaFight(ctx *rtmp.RPCContext, args []interface{}, activity bool) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	characterID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	opponentID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}

	outcome, err := h.arenaService.Fight(requestContext(ctx), characterID, opponentID, activity)
	if err != nil {
		return h.refuse(ctx, "petArenaFight", err)
	}
	h.logger.Info("Pet arena fight completed",
		zap.Int64("character_id", characterID),
		zap.Int64("opponent_id", opponentID),
		zap.Bool("won", outcome.Won),
		zap.Bool("activity", activity))

	h.pushFightReward(ctx, characterID, outcome.Reward)
	payload := fightReport(outcome, activity)
	payload["guest"] = false
	payload["today"] = outcome.Entry.UsedFights
	payload["maxCombo"] = outcome.MaxCombo
	payload["cd"] = float64(outcome.Entry.CooldownEndsAtMS)
	if enemies, err := h.arenaService.Enemies(requestContext(ctx), characterID, activity); err == nil {
		payload["enemy"] = enemies
	}
	callback := arenaCallback("onPetArenaFight", activity)
	h.push(ctx, callback, payload)
	h.notifyDefender(outcome, callback, activity)

	if h.dailyActRecorder != nil {
		_ = h.dailyActRecorder.RecordTask(requestContext(ctx), characterID, diaryPetArena, 1)
	}
	return payload, nil
}

func fightReport(outcome *apppetarena.FightOutcome, activity bool) map[string]interface{} {
	result := 2
	if outcome.Won {
		result = 1
	}
	points := 0
	if reward := outcome.Reward; reward != nil {
		points = reward.ArenaPointsGain
		if activity {
			points = reward.ActPointsGain
		}
	}
	return map[string]interface{}{
		"h_cid":  float64(outcome.AttackerID),
		"h_name": outcome.AttackerName,
		"g_cid":  float64(outcome.DefenderID),
		"g_name": outcome.DefenderName,
		"result": result,
		"pnt":    points,
		"bid":    strconv.FormatInt(outcome.BattleID, 10),
	}
}

func (h *Handler) notifyDefender(outcome *apppetarena.FightOutcome, callback string, activity bool) {
	if h.connections == nil {
		return
	}
	conn := h.connections.GetConnectionByCharacterID(strconv.FormatInt(outcome.DefenderID, 10))
	if conn == nil {
		return
	}
	report := fightReport(outcome, activity)
	report["guest"] = true
	report["rank"] = outcome.DefenderRank
	h.pushTo(conn, callback, report)
}

func (h *Handler) ReplayPetFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	battleID, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	battle, err := h.arenaService.GetBattle(requestContext(ctx), battleID)
	if err != nil && !errors.Is(err, pkgerrors.ErrNotFound) {
		return h.refuse(ctx, "replayPetFight", err)
	}
	if battle == nil || len(battle.Replay.Rounds) == 0 {
		h.push(ctx, "onSystemMidMsg", "Không tìm thấy chiến báo!")
		return false, nil
	}
	return h.sendReplay(ctx, battle.Replay.Start, battle.Replay.Rounds)
}

func (h *Handler) ReplayPetPVEFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	if h.ppveReplay != nil {
		if start, rounds, ok := h.ppveReplay.GetReplay(fmt.Sprintf("%v", args[0])); ok {
			return h.sendReplay(ctx, start, rounds)
		}
	}
	h.push(ctx, "onSystemMidMsg", "Không tìm thấy chiến báo!")
	return false, nil
}

func (h *Handler) sendReplay(ctx *rtmp.RPCContext, start map[string]interface{}, rounds []interface{}) (interface{}, error) {
	h.push(ctx, "onBattleReplay", start)
	h.push(ctx, "onBattlePlayList", rounds)
	return true, nil
}
