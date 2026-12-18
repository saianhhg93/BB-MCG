// Open-sourced by BaoLT

// Activity onboarding handlers cover starter login rewards and intro panel state.
package activity

import (
	"sort"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func (h *Handler) GetTodayAward(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	response := map[string]interface{}{
		"dailyAward":    0,
		"dailyDisc":     0,
		"contiLoginDay": []interface{}{1, 0},
	}

	h.logger.Info("GetTodayAward: returning starter login award payload",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	return response, nil
}

func (h *Handler) GetCurrentFeast(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	response := map[string]interface{}{
		"id":     0,
		"enable": 0,
	}

	if h.gameData != nil {
		feasts := append([]*models.FeastTemplate(nil), h.gameData.ListFeasts()...)
		sort.SliceStable(feasts, func(i, j int) bool {
			if feasts[i] == nil || feasts[j] == nil {
				return feasts[i] != nil
			}
			return feasts[i].ID < feasts[j].ID
		})
		now := gametime.Now()
		for _, f := range feasts {
			if models.IsFeastActiveAt(f, now) {
				response["id"] = f.ID
				response["enable"] = 1
				break
			}
		}
	}

	h.logger.Info("GetCurrentFeast: resolved current feast state",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID),
		zap.Any("response", response))

	return response, nil
}

func (h *Handler) GetDailyPanelAwardState(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	response := map[string]interface{}{
		"gameintro": true,
		"txkcBtn":   false,
		"txkcBtn2":  false,
		"fback":     false,
		"autot":     false,
		"vip":       false,
	}

	h.logger.Info("GetDailyPanelAwardState: returning default button state",
		zap.Uint32("conn_id", ctx.ConnID),
		zap.String("character_id", ctx.CharacterID))

	return response, nil
}
