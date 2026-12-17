// Chat moderation (banChatByPlayer, releaseChat, checkPlayerIsBaned) and system notice/GM report RPCs.
package chat

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	domainauth "mcgame-server/internal/domain/auth"
	domainchar "mcgame-server/internal/domain/character"
	domainsocial "mcgame-server/internal/domain/social"
	"mcgame-server/internal/infrastructure/rtmp"
)

const (
	banChatNormalGold = int64(10)
	banChatLongGold   = int64(100)
)

type ModerationStore interface {
	UpsertChatMute(ctx context.Context, mute *domainsocial.ChatMute) error
	GetActiveChatMute(ctx context.Context, charID int64) (*domainsocial.ChatMute, error)
	DeleteChatMute(ctx context.Context, charID int64) error
	InsertGMReport(ctx context.Context, charID int64, kind string, payload json.RawMessage) (int64, error)
}

type AnnouncementProvider interface {
	RepeatSysMsgs() []map[string]interface{}
	Headline() string
}

func (h *Handler) SetAccountRepository(r domainauth.AccountRepository) {
	h.accountRepo = r
}

func (h *Handler) SetModerationStore(s ModerationStore) {
	h.moderationStore = s
}

func (h *Handler) SetAnnouncementProvider(p AnnouncementProvider) {
	h.announceStore = p
}

func (h *Handler) verifySecondaryPassword(ctx context.Context, char *domainchar.Character, rawOrMD5 string, allowRaw bool) bool {
	if h.accountRepo == nil || char == nil || rawOrMD5 == "" {
		return false
	}
	acc, err := h.accountRepo.FindByID(ctx, char.AccountID)
	if err != nil || acc == nil {
		return false
	}
	if acc.CheckSecondaryPassword(rawOrMD5) {
		return true
	}
	if allowRaw {
		sum := md5.Sum([]byte(rawOrMD5))
		return acc.CheckSecondaryPassword(hex.EncodeToString(sum[:]))
	}
	return false
}

func (h *Handler) CheckPlayerIsBaned(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.moderationStore == nil || len(args) < 1 {
		return false, nil
	}
	targetID, ok := parseInt64Arg(args[0])
	if !ok || targetID <= 0 {
		return false, nil
	}
	mute, err := h.moderationStore.GetActiveChatMute(ctx.Context, targetID)
	if err != nil || mute == nil {
		return false, nil
	}
	return true, nil
}

func (h *Handler) BanChatByPlayer(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	actorID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 3 || h.charService == nil || h.moderationStore == nil {
		return nil, nil
	}
	targetID, ok := parseInt64Arg(args[0])
	if !ok || targetID <= 0 || targetID == actorID {
		return nil, nil
	}
	delPassMD5, _ := args[2].(string)
	hours := 0
	if len(args) >= 4 {
		if hVal, okH := parseInt64Arg(args[3]); okH {
			hours = int(hVal)
		}
	}

	actor, err := h.charService.GetByID(ctx.Context, actorID)
	if err != nil || actor == nil {
		return nil, nil
	}
	if !h.verifySecondaryPassword(ctx.Context, actor, delPassMD5, false) {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Mật khẩu cấp 2 không chính xác.")
		}
		return nil, nil
	}

	cost := banChatNormalGold
	dur := 20 * time.Minute
	ban12Flag := int16(0)
	if hours >= 12 {
		cost = banChatLongGold
		dur = 12 * time.Hour
		ban12Flag = 1
	}
	if _, err := actor.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Vàng không đủ để thực hiện cấm chat.")
		}
		return nil, nil
	}
	if err := h.charService.Update(ctx.Context, actor); err != nil {
		return nil, nil
	}
	expiresAt := time.Now().Add(dur)
	_ = h.moderationStore.UpsertChatMute(ctx.Context, &domainsocial.ChatMute{
		CharacterID: targetID,
		MutedByCID:  actor.ID,
		MutedByName: actor.Name,
		Ban12Flag:   ban12Flag,
		ExpiresAt:   expiresAt,
	})
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": actor.Gold})
	}
	if h.rtmpServer != nil {
		remainMs := float64(time.Until(expiresAt).Milliseconds())
		if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(targetID, 10)); conn != nil {
			_ = conn.SendCallback("banChatAlert", actor.Name, remainMs, int(ban12Flag))
		}
	}
	return nil, nil
}

func (h *Handler) ReleaseChat(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 1 || h.charService == nil || h.moderationStore == nil {
		return nil, nil
	}
	delPass, _ := args[0].(string)
	ban12Flag := 0
	if len(args) >= 2 {
		if v, ok := parseInt64Arg(args[1]); ok {
			ban12Flag = int(v)
		}
	}

	char, err := h.charService.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return nil, nil
	}
	if !h.verifySecondaryPassword(ctx.Context, char, delPass, true) {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Mật khẩu cấp 2 không chính xác.")
		}
		return nil, nil
	}
	mute, _ := h.moderationStore.GetActiveChatMute(ctx.Context, charID)
	cost := banChatNormalGold
	if ban12Flag == 1 || (mute != nil && mute.Ban12Flag == 1) {
		cost = banChatLongGold
	}
	if _, err := char.DeductBasicCurrency(domainchar.BasicCurrencyGold, cost); err != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Vàng không đủ để giải trừ cấm chat.")
		}
		return nil, nil
	}
	if err := h.charService.Update(ctx.Context, char); err != nil {
		return nil, nil
	}
	_ = h.moderationStore.DeleteChatMute(ctx.Context, charID)
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã giải trừ cấm chat thành công.")
	}
	return nil, nil
}

func (h *Handler) checkMuteBeforeSay(ctx *rtmp.RPCContext, charID int64) bool {
	if h.moderationStore == nil {
		return false
	}
	mute, err := h.moderationStore.GetActiveChatMute(ctx.Context, charID)
	if err != nil || mute == nil {
		return false
	}
	remainMs := float64(time.Until(mute.ExpiresAt).Milliseconds())
	if remainMs < 0 {
		remainMs = 0
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("banChatAlert", mute.MutedByName, remainMs, int(mute.Ban12Flag))
	}
	return true
}

func (h *Handler) GetRepeatSysMsg(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	msgs := []map[string]interface{}{}
	if h.announceStore != nil {
		if loaded := normalizeRepNoticePayload(h.announceStore.RepeatSysMsgs()); len(loaded) > 0 {
			msgs = loaded
		}
	}
	if ctx != nil && ctx.Connection != nil {
		_ = h.sendCallback(ctx.Connection, "onRepNotice", msgs)
	}
	return nil, nil
}

func normalizeRepNoticePayload(raw []map[string]interface{}) []map[string]interface{} {
	if len(raw) == 0 {
		return nil
	}
	out := make([]map[string]interface{}, 0, len(raw))
	for _, entry := range raw {
		if entry == nil {
			continue
		}
		info := ""
		if s, ok := entry["info"].(string); ok {
			info = strings.TrimSpace(s)
		}
		if info == "" {
			if s, ok := entry["msg"].(string); ok {
				info = strings.TrimSpace(s)
			}
		}
		if info == "" {
			continue
		}
		tSec := repNoticeInt(entry["t"])
		if tSec <= 0 {
			tSec = repNoticeInt(entry["interval"])
		}
		if tSec <= 0 {
			tSec = 300
		}
		endMs := repNoticeInt64(entry["end"])
		out = append(out, map[string]interface{}{
			"info":     info,
			"t":        tSec,
			"end":      endMs,
			"msg":      info,
			"interval": tSec,
		})
	}
	return out
}

func repNoticeInt(v interface{}) int {
	switch n := v.(type) {
	case int:
		return n
	case int64:
		return int(n)
	case float64:
		return int(n)
	default:
		return 0
	}
}

func repNoticeInt64(v interface{}) int64 {
	switch n := v.(type) {
	case int:
		if n > 0 {
			return int64(n)
		}
	case int64:
		if n > 0 {
			return n
		}
	case float64:
		if n > 0 {
			return int64(n)
		}
	}
	return 0
}

func (h *Handler) GetHeadline(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.announceStore != nil {
		if hl := strings.TrimSpace(h.announceStore.Headline()); hl != "" {
			return hl, nil
		}
	}
	return nil, nil
}

func (h *Handler) CallGM(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx != nil && h.moderationStore != nil {
		if charID, err := currentCharacterID(ctx); err == nil {
			msg := ""
			if len(args) >= 1 {
				msg = strings.TrimSpace(fmtArgs(args[0]))
			}
			raw, _ := json.Marshal(map[string]interface{}{"message": msg})
			_, _ = h.moderationStore.InsertGMReport(ctx.Context, charID, "call_gm", raw)
		}
	}
	return nil, nil
}

func fmtArgs(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
