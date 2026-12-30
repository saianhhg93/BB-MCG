// Open-sourced by BaoLT

package ranking

import (
	pkgerrors "mcgame-server/pkg/errors"

	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const climbCategory = "treasureHunt"

var allowedCategories = map[string]bool{
	"expBattle": true,
	"exp":       true,
	"money":     true,
	"pop":       true,
	"totalBp":   true,
	"achPoint":  true,
}

func emptyRankDescEntry() map[string]interface{} {
	return map[string]interface{}{
		"guild": "Không có bang",
		"id":    nil,
		"name":  nil,
		"value": nil,
	}
}

func emptyRankData() map[string]interface{} {
	return map[string]interface{}{
		"desc": emptyRankDescEntry(),
		"key":  emptyRankDescEntry(),
	}
}

func (h *Handler) RankGet(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx.CharacterID == "" {
		h.logger.Warn("RankGet: no character in session",
			zap.Uint32("conn_id", ctx.ConnID))
		return nil, pkgerrors.ErrUnauthorized
	}

	if len(args) == 0 {
		h.logger.Warn("RankGet: missing category argument",
			zap.Uint32("conn_id", ctx.ConnID))
		return nil, pkgerrors.ErrInvalidArgs
	}

	category, ok := args[0].(string)
	if !ok || category == "" {
		h.logger.Warn("RankGet: category argument is not a string",
			zap.Uint32("conn_id", ctx.ConnID))
		return nil, pkgerrors.ErrInvalidArgs
	}

	if category == climbCategory && h.climb != nil {
		return map[string]interface{}{"data": h.climb(ctx.Context), "name": category}, nil
	}
	if !allowedCategories[category] {
		h.logger.Warn("RankGet: unknown category rejected",
			zap.Uint32("conn_id", ctx.ConnID),
			zap.String("category", category))
		return nil, pkgerrors.ErrInvalidArgs
	}

	if h.store == nil {
		return map[string]interface{}{
			"data": emptyRankData(),
			"name": category,
		}, nil
	}

	rows, err := h.store.ListCharacterRankings(ctx.Context, category, 50)
	if err != nil {
		h.logger.Warn("RankGet: query failed",
			zap.String("category", category),
			zap.Error(err))
		return map[string]interface{}{
			"data": emptyRankData(),
			"name": category,
		}, nil
	}

	list := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		guildName := r.GuildName
		if guildName == "" {
			guildName = "Không có bang"
		}
		list = append(list, map[string]interface{}{
			"rank":  r.Rank,
			"id":    r.CharacterID,
			"name":  r.Name,
			"guild": guildName,
			"value": r.Score,
		})
	}
	return map[string]interface{}{
		"data": list,
		"name": category,
	}, nil
}

func (h *Handler) GetRankList(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.store == nil {
		return []map[string]interface{}{}, nil
	}
	category := "exp"
	if len(args) > 0 {
		if c, ok := args[0].(string); ok && allowedCategories[c] {
			category = c
		}
	}
	rows, err := h.store.ListCharacterRankings(ctx.Context, category, 50)
	if err != nil {
		return []map[string]interface{}{}, nil
	}
	list := make([]map[string]interface{}, 0, len(rows))
	for _, r := range rows {
		list = append(list, map[string]interface{}{
			"rank":  r.Rank,
			"id":    r.CharacterID,
			"name":  r.Name,
			"guild": r.GuildName,
			"value": r.Score,
		})
	}
	return list, nil
}
