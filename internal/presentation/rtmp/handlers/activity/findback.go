// FindBack daily activity recovery handlers with statfeature persistence and atomic currency/claim checks.
package activity

import (
	"context"
	"strconv"
	"sync"

	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
	"mcgame-server/pkg/gametime"
)

type findBackState struct {
	mu               sync.Mutex
	date             string
	xiuxing          int
	xueyuan          int
	chongwu          int
	panjun           int
	feimo            int
	xuanshangNum     int
	xuanshangRefresh int
	xuanshangColor   int
}

func (h *Handler) persistFindBackState(ctx context.Context, charID int64, snapshot map[string]interface{}) {
	if h.statFeatureRepo == nil || charID <= 0 {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}
	_ = h.statFeatureRepo.UpsertCharacterFeatureState(ctx, &domainfeature.CharacterFeatureState{
		CharacterID: charID,
		FeatureKey:  domainfeature.FeatureFindBack,
		State:       snapshot,
	})
}

func findBackSnapshotLocked(st *findBackState) map[string]interface{} {
	return map[string]interface{}{
		"date":             st.date,
		"xiuxing":          st.xiuxing,
		"xueyuan":          st.xueyuan,
		"chongwu":          st.chongwu,
		"panjun":           st.panjun,
		"feimo":            st.feimo,
		"xuanshangNum":     st.xuanshangNum,
		"xuanshangRefresh": st.xuanshangRefresh,
		"xuanshangColor":   st.xuanshangColor,
	}
}

func (h *Handler) getOrResetFindBackState(ctx context.Context, charID int64) *findBackState {
	today := gametime.DayKey(gametime.Now())
	val, loaded := h.findBackStates.Load(charID)
	if !loaded {
		initial := &findBackState{date: today}
		if h.statFeatureRepo != nil && charID > 0 {
			loadCtx := ctx
			if loadCtx == nil {
				loadCtx = context.Background()
			}
			if states, err := h.statFeatureRepo.ListCharacterFeatureStates(loadCtx, charID); err == nil {
				for _, fs := range states {
					if fs == nil || fs.FeatureKey != domainfeature.FeatureFindBack || fs.State == nil {
						continue
					}
					if d, _ := fs.State["date"].(string); d == today {
						initial.xiuxing, _ = parseIntArg(fs.State["xiuxing"])
						initial.xueyuan, _ = parseIntArg(fs.State["xueyuan"])
						initial.chongwu, _ = parseIntArg(fs.State["chongwu"])
						initial.panjun, _ = parseIntArg(fs.State["panjun"])
						initial.feimo, _ = parseIntArg(fs.State["feimo"])
						initial.xuanshangNum, _ = parseIntArg(fs.State["xuanshangNum"])
						initial.xuanshangRefresh, _ = parseIntArg(fs.State["xuanshangRefresh"])
						initial.xuanshangColor, _ = parseIntArg(fs.State["xuanshangColor"])
					}
					break
				}
			}
		}
		val, _ = h.findBackStates.LoadOrStore(charID, initial)
	}

	st := val.(*findBackState)
	st.mu.Lock()
	reset := false
	if st.date != today {
		st.date = today
		st.xiuxing = 0
		st.xueyuan = 0
		st.chongwu = 0
		st.panjun = 0
		st.feimo = 0
		st.xuanshangNum = 0
		st.xuanshangRefresh = 0
		st.xuanshangColor = 0
		reset = true
	}
	var snap map[string]interface{}
	if reset {
		snap = findBackSnapshotLocked(st)
	}
	st.mu.Unlock()

	if reset {
		h.persistFindBackState(ctx, charID, snap)
	}
	return st
}

func findBackCurrentClaimed(st *findBackState, findType int) int {
	switch findType {
	case 1:
		return st.xiuxing
	case 2:
		return st.xueyuan
	case 3:
		return st.chongwu
	case 4:
		return st.panjun
	case 5:
		return st.feimo
	case 6:
		return st.xuanshangNum
	default:
		return 0
	}
}

func applyFindBackClaimed(st *findBackState, findType, maxCount int) {
	switch findType {
	case 1:
		st.xiuxing = maxCount
	case 2:
		st.xueyuan = maxCount
	case 3:
		st.chongwu = maxCount
	case 4:
		st.panjun = maxCount
	case 5:
		st.feimo = maxCount
	case 6:
		st.xuanshangNum = maxCount
		st.xuanshangRefresh = 4
	}
}

func findBackBaseExp(level int) int64 {
	if level < 1 {
		level = 1
	}
	return int64(level) * 50000
}

func (h *Handler) GetFindBackData(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.CharacterID == "" {
		return nil, pkgerrors.ErrUnauthorized
	}
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	level := 1
	if h.characterRepo != nil {
		if char, err := h.characterRepo.FindByID(ctx.Context, charID); err == nil && char != nil {
			level = char.Level
		}
	}
	st := h.getOrResetFindBackState(ctx.Context, charID)
	st.mu.Lock()
	defer st.mu.Unlock()

	baseExp := findBackBaseExp(level)
	return map[string]interface{}{
		"num": map[string]interface{}{
			"xiuxing":           st.xiuxing,
			"xueyuan":           st.xueyuan,
			"chongwu":           st.chongwu,
			"panjun":            st.panjun,
			"feimo":             st.feimo,
			"xuanshang_num":     st.xuanshangNum,
			"xuanshang_refresh": st.xuanshangRefresh,
			"xuanshang_color":   st.xuanshangColor,
		},
		"exp": map[string]interface{}{
			"xiuxing":   baseExp,
			"xueyuan":   baseExp,
			"chongwu":   baseExp,
			"panjun":    baseExp,
			"feimo":     baseExp,
			"xuanshang": baseExp / 2,
		},
	}, nil
}

func (h *Handler) FindBackXiuXing(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleFindBackClaim(ctx, args, 1, 1)
}

func (h *Handler) FindBackXueYuan(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleFindBackClaim(ctx, args, 2, 2)
}

func (h *Handler) FindBackChongWu(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleFindBackClaim(ctx, args, 3, 1)
}

func (h *Handler) FindBackPanJun(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleFindBackClaim(ctx, args, 4, 1)
}

func (h *Handler) FindBackFeiMo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleFindBackClaim(ctx, args, 5, 1)
}

func (h *Handler) FindBackXuanShangFree(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleFindBackClaim(ctx, args, 6, 10)
}

func (h *Handler) FindBackXuanShangByBanner(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	return h.handleFindBackClaim(ctx, args, 6, 10)
}

func (h *Handler) handleFindBackClaim(ctx *rtmp.RPCContext, args []interface{}, findType, maxCount int) (interface{}, error) {
	if ctx == nil || ctx.CharacterID == "" {
		return nil, pkgerrors.ErrUnauthorized
	}
	charID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return nil, pkgerrors.ErrUnauthorized
	}
	payType := 1
	if len(args) > 0 {
		switch v := args[0].(type) {
		case int:
			payType = v
		case int64:
			payType = int(v)
		case float64:
			payType = int(v)
		}
	}

	st := h.getOrResetFindBackState(ctx.Context, charID)
	st.mu.Lock()
	defer st.mu.Unlock()

	if findBackCurrentClaimed(st, findType) >= maxCount {
		return map[string]interface{}{
			"type":    findType,
			"num":     0,
			"exp":     int64(0),
			"refresh": st.xuanshangRefresh,
			"color":   st.xuanshangColor,
			"flag":    false,
		}, nil
	}

	level := 1
	var grantedExp int64
	if h.characterRepo != nil {
		char, err := h.characterRepo.FindByID(ctx.Context, charID)
		if err != nil || char == nil {
			return nil, pkgerrors.ErrNotFound
		}
		level = char.Level
		grantedExp = findBackBaseExp(level) * int64(maxCount)
		if payType != 2 {
			grantedExp = (grantedExp * 60) / 100
		}
		const silverCost = int64(10000)
		const goldCost = int64(20)
		if payType == 2 {
			if char.Gold < goldCost {
				return map[string]interface{}{
					"type":    findType,
					"num":     0,
					"exp":     int64(0),
					"refresh": st.xuanshangRefresh,
					"color":   st.xuanshangColor,
					"flag":    false,
				}, nil
			}
			char.Gold -= goldCost
		} else {
			if char.Money < silverCost {
				return map[string]interface{}{
					"type":    findType,
					"num":     0,
					"exp":     int64(0),
					"refresh": st.xuanshangRefresh,
					"color":   st.xuanshangColor,
					"flag":    false,
				}, nil
			}
			char.Money -= silverCost
		}
		char.GainExperience(grantedExp)
		if err := h.characterRepo.Update(ctx.Context, char); err != nil {
			return nil, err
		}
		if ctx.Connection != nil {
			if payType == 2 {
				_ = ctx.Connection.SendCallback("onMinusMoney", float64(char.ID), "gold", float64(goldCost), float64(char.Gold))
			} else {
				_ = ctx.Connection.SendCallback("onMinusMoney", float64(char.ID), "money", float64(silverCost), float64(char.Money))
			}
			_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
				"exp": char.CumulativeExpCapped(),
			})
		}
	}

	applyFindBackClaimed(st, findType, maxCount)
	h.persistFindBackState(ctx.Context, charID, findBackSnapshotLocked(st))
	if grantedExp == 0 {
		grantedExp = findBackBaseExp(level)
	}

	return map[string]interface{}{
		"type":    findType,
		"num":     maxCount,
		"exp":     grantedExp,
		"refresh": st.xuanshangRefresh,
		"color":   st.xuanshangColor,
		"flag":    true,
	}, nil
}
