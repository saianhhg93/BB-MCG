// Open-sourced by BaoLT

// Activity onboarding handlers cover starter login rewards, active feasts, and daily intro badge state.
package activity

import (
	"sort"
	"time"

	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

func (h *Handler) GetTodayAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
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

func (h *Handler) GetCurrentFeast(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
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
				if h.isFeastClaimedToday(ctx, now) {
					response["enable"] = 0
				} else {
					response["enable"] = 1
				}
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

func (h *Handler) GetDailyPanelAwardState(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	now := gametime.Now()
	gameIntro := true
	txkcBtn := false
	txkcBtn2 := false
	fback := false
	autot := false
	vip := false

	if h.startedActSvc != nil {
		if rows, err := h.startedActSvc.BuildStartedActList(ctx.Context); err == nil {
			for _, raw := range rows {
				m, ok := raw.(map[string]interface{})
				if !ok {
					continue
				}
				if id, hasID := parseIntArg(m["id"]); hasID && id == 80 {
					if b, ok := m["flag"].(bool); ok {
						txkcBtn = b
					} else if n, ok := parseIntArg(m["flag"]); ok && n > 0 {
						txkcBtn = true
					}
					break
				}
			}
		}
	}

	if _, charID, err := h.characterID(ctx, "GetDailyPanelAwardState"); err == nil {
		if h.gameData != nil {
			hasActiveFeast := false
			for _, f := range h.gameData.ListFeasts() {
				if models.IsFeastActiveAt(f, now) {
					hasActiveFeast = true
					break
				}
			}
			if hasActiveFeast {
				gameIntro = !h.isFeastClaimedToday(ctx, now)
			}
		}
		if h.statFeatureRepo != nil {
			if states, err := h.statFeatureRepo.ListCharacterFeatureStates(ctx.Context, charID); err == nil {
				today := gametime.DayKey(now)
				for _, st := range states {
					if st == nil || st.State == nil {
						continue
					}
					switch st.FeatureKey {
					case "events_phase6c":
						if txkc, ok := st.State["txkc"].(map[string]interface{}); ok {
							if flag, ok := txkc["flag"].(map[string]interface{}); ok {
								if lev, ok := parseIntArg(flag["lev"]); ok && lev > 1 {
									txkcBtn2 = true
								}
							}
						}
					case "findback":
						if day, _ := st.State["dayKey"].(string); day != today {
							fback = true
						}
					case "auto_task":
						if status, ok := parseIntArg(st.State["status"]); ok && status == 2 {
							autot = true
						}
					}
				}
			}
		}
		if h.premiumService != nil {
			if pmState, err := h.premiumService.GetPMState(ctx.Context, charID); err == nil && pmState != nil {
				if pmState.PMLevel > 0 {
					vip = true
				}
			}
		}
	}

	return map[string]interface{}{
		"gameintro": gameIntro,
		"txkcBtn":   txkcBtn,
		"txkcBtn2":  txkcBtn2,
		"fback":     fback,
		"autot":     autot,
		"vip":       vip,
	}, nil
}

func (h *Handler) isFeastClaimedToday(ctx *rtmp.RPCContext, now time.Time) bool {
	if h == nil || h.statFeatureRepo == nil || ctx == nil {
		return false
	}
	_, charID, err := h.characterID(ctx, "GetCurrentFeast")
	if err != nil {
		return false
	}
	states, err := h.statFeatureRepo.ListCharacterFeatureStates(ctx.Context, charID)
	if err != nil {
		return false
	}
	today := gametime.DayKey(now)
	for _, st := range states {
		if st != nil && st.FeatureKey == "events_phase6c" && st.State != nil {
			if day, _ := st.State["feastGiftDay"].(string); day == today {
				return true
			}
		}
	}
	return false
}
