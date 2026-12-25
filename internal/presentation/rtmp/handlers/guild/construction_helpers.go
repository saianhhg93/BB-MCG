// Open-sourced by BaoLT

package guild

import (
	domainguild "mcgame-server/internal/domain/guild"
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) guildConstructionGuildPayload(guildItem *domainguild.Guild) map[string]interface{} {
	payload := h.guildInfoUpdateDTO(guildItem, 0)
	delete(payload, "updateType")
	return payload
}

func (h *Handler) guildConstructionChatPayload(characterID int64, name string, guildPayload map[string]interface{}, message string, channelID int) map[string]interface{} {
	return map[string]interface{}{
		"id":        characterID,
		"name":      name,
		"guildName": guildPayload,
		"type":      constructionActorType,
		"channelId": channelID,
		"pmLevel":   0,
		"footle":    false,
		"msg":       message,
	}
}

func (h *Handler) broadcastGuildOrCaller(conn *rtmp.Connection, guildItem *domainguild.Guild, method string, args ...interface{}) {
	if h.rtmpServer != nil {
		h.broadcastGuild(guildItem, method, args...)
		return
	}
	if conn != nil {
		_ = conn.SendCallback(method, args...)
	}
}

func (h *Handler) getConstructionState(guildID int64, extID int) *constructionState {
	h.buildMu.RLock()
	defer h.buildMu.RUnlock()
	return h.buildStates[constructionKey{GuildID: guildID, ExtendID: extID}]
}

func (h *Handler) snapshotGuildConstructionStates(guildID int64) map[int]*constructionState {
	h.buildMu.RLock()
	defer h.buildMu.RUnlock()
	out := make(map[int]*constructionState)
	for k, v := range h.buildStates {
		if k.GuildID == guildID && v != nil {
			out[k.ExtendID] = v
		}
	}
	return out
}

func (h *Handler) listGuildActiveCreatesLocked(guildID int64) []*constructionState {
	out := make([]*constructionState, 0)
	for k, v := range h.buildStates {
		if k.GuildID == guildID && v != nil && v.Mode == constructionCreateMode {
			out = append(out, v)
		}
	}
	return out
}
