// Open-sourced by BaoLT

package petarena

import (
	"context"
	"fmt"
	"strconv"

	apppetarena "mcgame-server/internal/application/petarena"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func currentCharacterID(ctx *rtmp.RPCContext) (int64, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, pkgerrors.ErrUnauthorized
	}
	return characterID, nil
}

func requestContext(ctx *rtmp.RPCContext) context.Context {
	if ctx.Context != nil {
		return ctx.Context
	}
	return context.Background()
}

func ensureArgs(args []interface{}, size int) error {
	if len(args) < size {
		return pkgerrors.ErrInvalidArgs
	}
	return nil
}

func parseInt64Arg(arg interface{}) (int64, error) {
	switch v := arg.(type) {
	case float64:
		return int64(v), nil
	case int:
		return int64(v), nil
	case int64:
		return v, nil
	case string:
		value, err := strconv.ParseInt(v, 10, 64)
		if err != nil {
			return 0, pkgerrors.ErrInvalidArgs
		}
		return value, nil
	default:
		return 0, pkgerrors.ErrInvalidArgs
	}
}

func parseConfArg(arg interface{}) (map[string]interface{}, error) {
	switch conf := arg.(type) {
	case map[string]interface{}:
		return conf, nil
	case map[interface{}]interface{}:
		out := make(map[string]interface{}, len(conf))
		for key, value := range conf {
			out[fmt.Sprintf("%v", key)] = value
		}
		return out, nil
	}
	return nil, pkgerrors.ErrInvalidArgs
}

func arenaCallback(name string, activity bool) string {
	if activity {
		return name + "Activity"
	}
	return name
}

func (h *Handler) push(ctx *rtmp.RPCContext, method string, args ...interface{}) {
	if ctx == nil {
		return
	}
	h.pushTo(ctx.Connection, method, args...)
}

func (h *Handler) pushTo(conn *rtmp.Connection, method string, args ...interface{}) {
	if conn == nil {
		return
	}
	if err := conn.SendCallback(method, args...); err != nil {
		h.logger.Warn("Pet arena callback failed", zap.String("method", method), zap.Error(err))
	}
}

func (h *Handler) refuse(ctx *rtmp.RPCContext, method string, err error) (interface{}, error) {
	if text, known := apppetarena.PlayerMessage(err); known {
		h.push(ctx, "onSystemMidMsg", text)
		return false, nil
	}
	h.logger.Error("Pet arena request failed", zap.String("method", method), zap.String("character_id", ctx.CharacterID), zap.Error(err))
	return rtmp.ErrorToResponse(err), nil
}
