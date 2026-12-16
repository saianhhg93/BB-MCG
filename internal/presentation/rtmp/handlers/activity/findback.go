package activity

import (
	"strconv"
	"sync"
	"time"

	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"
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

func (h *Handler) getOrResetFindBackState(charID int64) *findBackState {
	today := time.Now().UTC().Format("2006-01-02")
	val, _ := h.findBackStates.LoadOrStore(charID, &findBackState{date: today})
	st := val.(*findBackState)
	st.mu.Lock()
	defer st.mu.Unlock()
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
	}
	return st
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
	st := h.getOrResetFindBackState(charID)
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

	st := h.getOrResetFindBackState(charID)
	st.mu.Lock()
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
	refresh := st.xuanshangRefresh
	color := st.xuanshangColor
	st.mu.Unlock()

	level := 1
	var grantedExp int64
	if h.characterRepo != nil {
		char, err := h.characterRepo.FindByID(ctx.Context, charID)
		if err == nil && char != nil {
			level = char.Level
			grantedExp = findBackBaseExp(level) * int64(maxCount)
			if payType != 2 {
				grantedExp = (grantedExp * 60) / 100
			}
			const silverCost = int64(10000)
			const goldCost = int64(20)
			if payType == 2 {
				if char.Gold >= goldCost {
					char.Gold -= goldCost
					if ctx.Connection != nil {
						_ = ctx.Connection.SendCallback("onMinusMoney", float64(char.ID), "gold", float64(goldCost), float64(char.Gold))
					}
				}
			} else if char.Money >= silverCost {
				char.Money -= silverCost
				if ctx.Connection != nil {
					_ = ctx.Connection.SendCallback("onMinusMoney", float64(char.ID), "money", float64(silverCost), float64(char.Money))
				}
			}
			char.Experience += grantedExp
			_ = h.characterRepo.Update(ctx.Context, char)
			if ctx.Connection != nil {
				_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
					"exp": char.Experience,
				})
			}
		}
	}
	if grantedExp == 0 {
		grantedExp = findBackBaseExp(level)
	}

	return map[string]interface{}{
		"type":    findType,
		"num":     maxCount,
		"exp":     grantedExp,
		"refresh": refresh,
		"color":   color,
	}, nil
}
