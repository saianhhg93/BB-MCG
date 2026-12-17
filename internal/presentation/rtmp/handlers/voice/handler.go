// RTMP handlers for team voice chat (voiceJoin, voiceLeave) and async voice uploads (voiceMsgUpload).
package voice

import (
	"fmt"

	appvoice "mcgame-server/internal/application/voice"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	service    *appvoice.Service
	rtmpServer *rtmp.Server
	log        *zap.Logger
}

func NewHandler(service *appvoice.Service, rtmpServer *rtmp.Server, log *zap.Logger) *Handler {
	if log == nil {
		log = zap.NewNop()
	}
	return &Handler{
		service:    service,
		rtmpServer: rtmpServer,
		log:        log,
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	if dispatcher == nil {
		return
	}
	dispatcher.Register("voiceJoin", h.VoiceJoin)
	dispatcher.Register("voiceLeave", h.VoiceLeave)
	dispatcher.Register("voiceMsgUpload", h.VoiceMsgUpload)
}

func (h *Handler) broadcastMembers(ctx *rtmp.RPCContext, charID int64, recipients, members []int64) {
	if members == nil {
		members = []int64{}
	}
	sentSelf := false
	if h.rtmpServer != nil {
		for _, rid := range recipients {
			if rid == charID {
				sentSelf = true
			}
			_ = h.rtmpServer.BroadcastToCharacter(rid, "onVoiceMembers", members)
		}
	}
	if !sentSelf && ctx != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onVoiceMembers", members)
	}
}

func (h *Handler) VoiceJoin(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 {
		return map[string]interface{}{"err": 1}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	resp, recipients, members := h.service.Join(ctx.Context, charID)
	if _, hasErr := resp["err"]; !hasErr {
		h.broadcastMembers(ctx, charID, recipients, members)
	}
	return resp, nil
}

func (h *Handler) VoiceLeave(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	recipients, members := h.service.Leave(ctx.Context, charID)
	if len(recipients) > 0 {
		h.broadcastMembers(ctx, charID, recipients, members)
	}
	return nil, nil
}

func (h *Handler) VoiceMsgUpload(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || ctx.Connection.GetCharacterID() <= 0 {
		return map[string]interface{}{"err": 1}, nil
	}
	if len(args) < 3 {
		return map[string]interface{}{"err": 2}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	b64, _ := args[0].(string)
	mime, _ := args[1].(string)
	durMs := parseDurMs(args[2])
	return h.service.UploadMessage(ctx.Context, charID, b64, mime, durMs), nil
}

func parseDurMs(raw interface{}) int {
	switch v := raw.(type) {
	case int:
		return v
	case int32:
		return int(v)
	case int64:
		return int(v)
	case float64:
		return int(v)
	default:
		var n int
		_, _ = fmt.Sscanf(fmt.Sprintf("%v", raw), "%d", &n)
		return n
	}
}
