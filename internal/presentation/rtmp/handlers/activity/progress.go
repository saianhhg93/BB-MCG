// Open-sourced by BaoLT

// Activity progress handlers cover diary state and ranking views.
package activity

import (
	"strconv"
	"time"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) GetCharDiaryData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetCharDiaryData")
	if err != nil {
		return nil, err
	}

	if h.dailyActService == nil {
		h.logger.Warn("GetCharDiaryData: daily act service not wired",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID))
		return map[string]interface{}{"ad": false, "act": int64(0)}, nil
	}

	state, err := h.dailyActService.GetState(ctx.Context, characterID)
	if err != nil {
		h.logger.Error("GetCharDiaryData: failed to load state",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.Int64("character_id", characterID),
			zap.Error(err))
		return nil, pkgerrors.ErrSystemError
	}

	return state, nil
}

func (h *Handler) GetNineBossRankByClient(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	_, characterID, err := h.characterID(ctx, "GetNineBossRankByClient")
	if err != nil {
		return nil, err
	}

	currentTime := int64(0)
	lastLocalTime := int64(0)
	lastCrossTime := int64(0)
	if len(args) >= 1 {
		if value, ok := parseIntArg(args[0]); ok {
			currentTime = int64(value)
		}
	}
	if len(args) >= 2 {
		if value, ok := parseIntArg(args[1]); ok {
			lastLocalTime = int64(value)
		}
	}
	if len(args) >= 3 {
		if value, ok := parseIntArg(args[2]); ok {
			lastCrossTime = int64(value)
		}
	}

	h.logger.Debug("GetNineBossRankByClient: fetching nine boss rankings",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID),
		zap.Int64("current_time", currentTime),
		zap.Int64("last_local_time", lastLocalTime),
		zap.Int64("last_cross_time", lastCrossTime))

	localObj := map[string]interface{}{}
	crossObj := map[string]interface{}{}
	if h.nineBossProvider != nil {
		if rows, rErr := h.nineBossProvider.ListNineBossRanks(ctx.Context, 20); rErr == nil {
			for i, r := range rows {
				idx := i + 1
				if r.Rank > 0 {
					idx = r.Rank
				}
				key := strconv.Itoa(idx)
				localObj[key] = map[string]interface{}{"rank": idx, "name": r.Name, "guild": r.Guild, "bossIndex": r.Score}
				crossObj[key] = map[string]interface{}{"rank": idx, "name": r.Name, "guild": r.Guild, "totalSec": r.Score}
			}
		}
	}
	now := time.Now().UnixMilli()
	response := []interface{}{
		nil,
		map[string]interface{}{
			"type":    1,
			"time":    now,
			"rankObj": localObj,
		},
		map[string]interface{}{
			"type":    2,
			"time":    now,
			"rankObj": crossObj,
		},
	}

	h.logger.Info("GetNineBossRankByClient: returning nine boss rankings",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.Int64("character_id", characterID))

	return response, nil
}

func (h *Handler) GetGuildWarRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	_, _, err := h.characterID(ctx, "GetGuildWarRank")
	if err != nil {
		return nil, err
	}
	if h.guildWarRankRepo == nil {
		return []map[string]interface{}{}, nil
	}
	entries, rankErr := h.guildWarRankRepo.ListRanks(ctx.Context, 50)
	if rankErr != nil || len(entries) == 0 {
		if rankErr != nil {
			h.logger.Warn("GetGuildWarRank: query failed", zap.Error(rankErr))
		}
		return []map[string]interface{}{}, nil
	}
	response := make([]map[string]interface{}, 0, len(entries))
	for _, entry := range entries {
		if entry == nil {
			continue
		}
		response = append(response, map[string]interface{}{
			"gid":       entry.GuildID,
			"guildName": entry.GuildName,
			"level":     entry.Level,
			"ln":        entry.LeaderName,
			"totalTime": entry.TotalTime,
			"winNum":    entry.WinNum,
		})
	}
	return response, nil
}
