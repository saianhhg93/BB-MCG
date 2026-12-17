// Guild invitations (inviteToMyGuild, inviteReturned) and SQLi-safe guild info/search handlers.
package guild

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"unicode"

	domainsocial "mcgame-server/internal/domain/social"
	"mcgame-server/internal/infrastructure/rtmp"
)

type GuildSearchStore interface {
	SearchGuildsSafe(ctx context.Context, keyword string, limit int) ([]*domainsocial.GuildSearchRow, error)
}

type pendingGuildInvite struct {
	GuildID     int64
	GuildName   string
	InviterID   int64
	InviterName string
}

var (
	pendingGuildInvitesMu sync.Mutex
	pendingGuildInvites   = make(map[int64]*pendingGuildInvite)
)

func (h *Handler) SetPhase4Repository(r GuildSearchStore) {
	h.phase4Repo = r
}

func validateSearchKeyword(keyword string) bool {
	if len([]rune(keyword)) > 30 {
		return false
	}
	for _, r := range keyword {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func (h *Handler) InviteToMyGuild(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	inviterID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	targetID, err := parseInt64Arg(args[0])
	if err != nil || targetID <= 0 || targetID == inviterID {
		return nil, nil
	}
	if h.guildService == nil || h.charService == nil {
		return nil, nil
	}
	myGuild, _, err := h.guildService.GetGuildByMemberForClient(ctx.Context, inviterID)
	if err != nil || myGuild == nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onInviteToMyGuildFailed", "Bạn chưa gia nhập bang hội.")
		}
		return nil, nil
	}
	targetChar, err := h.charService.GetByID(ctx.Context, targetID)
	if err != nil || targetChar == nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onInviteToMyGuildFailed", "Không tìm thấy người chơi.")
		}
		return nil, nil
	}
	if targetChar.Level < 30 {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onInviteToMyGuildFailed", "Người chơi chưa đạt cấp 30.")
		}
		return nil, nil
	}
	if targetGuild, _ := h.guildService.GetGuildByMember(ctx.Context, targetID); targetGuild != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onInviteToMyGuildFailed", "Người chơi đã có bang hội.")
		}
		return nil, nil
	}
	inviterChar, _ := h.charService.GetByID(ctx.Context, inviterID)
	inviterName := strconv.FormatInt(inviterID, 10)
	if inviterChar != nil && inviterChar.Name != "" {
		inviterName = inviterChar.Name
	}

	pendingGuildInvitesMu.Lock()
	pendingGuildInvites[targetID] = &pendingGuildInvite{
		GuildID:     myGuild.ID,
		GuildName:   myGuild.Name,
		InviterID:   inviterID,
		InviterName: inviterName,
	}
	pendingGuildInvitesMu.Unlock()

	if h.rtmpServer != nil {
		_ = h.rtmpServer.BroadcastToCharacter(targetID, "onInviteToGuild", map[string]interface{}{
			"guildId":     myGuild.ID,
			"guildName":   myGuild.Name,
			"inviterId":   inviterID,
			"inviterName": inviterName,
			"inviteInfo":  fmt.Sprintf("%s mời bạn gia nhập bang hội [%s]", inviterName, myGuild.Name),
		})
	}
	return nil, nil
}

func (h *Handler) InviteReturned(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	targetID, err := currentCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	req, ok := args[0].(map[string]interface{})
	if !ok || req == nil {
		return nil, nil
	}
	agree, _ := parseIntArg(req["agree"])
	pendingGuildInvitesMu.Lock()
	pending := pendingGuildInvites[targetID]
	delete(pendingGuildInvites, targetID)
	pendingGuildInvitesMu.Unlock()

	if agree != 1 || pending == nil || h.guildService == nil {
		return nil, nil
	}
	if err := h.guildService.InviteMember(ctx.Context, pending.GuildID, pending.InviterID, targetID); err != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Gia nhập bang hội thất bại.")
		}
		return nil, nil
	}
	h.syncCharacterGuildMembership(ctx.Context, targetID, int64Ptr(pending.GuildID))
	if panelResp, _, _, buildErr := h.buildGuildPanelResponse(ctx.Context, targetID); buildErr == nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onInitViewGuildP", panelResp)
	}
	return nil, nil
}

func (h *Handler) GetGuildInfo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	charID, err := currentCharacterID(ctx)
	if err != nil || h.guildService == nil {
		return map[string]interface{}{}, nil
	}
	var guildID int64
	if len(args) >= 1 {
		guildID, _ = parseInt64Arg(args[0])
	}
	if guildID > 0 {
		if g, err := h.guildService.GetGuildForClient(ctx.Context, guildID); err == nil && g != nil {
			return h.guildDTO(g), nil
		}
		return map[string]interface{}{}, nil
	}
	if g, _, err := h.guildService.GetGuildByMemberForClient(ctx.Context, charID); err == nil && g != nil {
		return h.guildDTO(g), nil
	}
	return map[string]interface{}{}, nil
}

func (h *Handler) GetGuildList(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	args = trimResponderArg(args)
	keyword := ""
	if len(args) >= 1 {
		if raw, ok := args[0].(string); ok {
			keyword = strings.TrimSpace(raw)
		}
	}
	if !validateSearchKeyword(keyword) {
		return map[string]interface{}{}, nil
	}
	result := make(map[string]interface{})
	if h.phase4Repo != nil {
		rows, err := h.phase4Repo.SearchGuildsSafe(ctx.Context, keyword, 50)
		if err != nil {
			return result, nil
		}
		for _, row := range rows {
			if row == nil {
				continue
			}
			result[strconv.FormatInt(row.ID, 10)] = map[string]interface{}{
				"id":          row.ID,
				"name":        row.Name,
				"leaderId":    row.LeaderID,
				"level":       row.Level,
				"num":         row.Population,
				"maxNum":      row.MaxPopulation,
				"notice":      row.Announcement,
				"description": row.Description,
			}
		}
		return result, nil
	}
	if h.guildService == nil {
		return result, nil
	}
	guilds, err := h.guildService.ListGuilds(ctx.Context)
	if err != nil {
		return result, nil
	}
	lowerKW := strings.ToLower(keyword)
	for _, g := range guilds {
		if g == nil {
			continue
		}
		if lowerKW == "" || strings.Contains(strings.ToLower(g.Name), lowerKW) {
			result[strconv.FormatInt(g.ID, 10)] = h.guildDTO(g)
		}
	}
	return result, nil
}
