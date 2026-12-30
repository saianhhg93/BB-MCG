// Getting in and out. The leader brings the whole active group, every member is checked before anyone is written down, and the gate
// is held until all have moved, so the sweep never mistakes a member still on the way for one who left.
package demonhall

import (
	"context"
	"fmt"
	"strings"

	"mcgame-server/internal/domain/activitytime"
	domain "mcgame-server/internal/domain/demonhall"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) {
	h.gate.Lock()
	defer h.gate.Unlock()
	roster, refusal := h.party(ctx, charID)
	if refusal != "" {
		say(ctx, domain.EnvoyNPC, refusal)
		return
	}
	team, err := h.Hall.Enter(ctx.Context, roster)
	if err != nil {
		say(ctx, domain.EnvoyNPC, reason(err))
		return
	}
	for _, id := range roster {
		if !h.move(id, domain.MapID) {
			h.Hall.Cancel(ctx.Context, id)
			continue
		}
		note(h.conn(id), fmt.Sprintf(activitytime.Text(activitytime.DemonHall, "Đã vào Chu Ma Điện (nhóm %d/%d). 13:07 yêu ma sẽ xuất hiện, hãy sẵn sàng chiến đấu!"), team, domain.MaxTeams))
	}
	h.Logger.Info("demon hall team entered", zap.Int("team", team), zap.Int64s("roster", roster))
}

func (h *Handler) move(charID int64, mapID int) bool {
	x, y := h.Places.GetSafePoint(mapID)
	return h.Scenes.TransportPlayer(charID, mapID, x, y)
}

func (h *Handler) party(ctx *rtmp.RPCContext, charID int64) ([]int64, string) {
	if refusal := h.Hall.RegistrationRefusal(); refusal != "" {
		return nil, refusal
	}
	if ctx.Connection.GetChannelID() != domain.ChannelID {
		return nil, "Chu Ma Điện chỉ mở ở " + domain.ChannelName + ", hãy chuyển sang " + domain.ChannelName + "."
	}
	group, err := h.Groups.GetGroupByMember(ctx.Context, charID)
	if err != nil {
		h.Logger.Error("demon hall group not read", zap.Int64("char_id", charID), zap.Error(err))
		return nil, noteFailed
	}
	if group == nil {
		return nil, "Cần lập nhóm ít nhất 3 người mới có thể vào Chu Ma Điện."
	}
	if group.LeaderID != charID {
		return nil, "Chỉ nhóm trưởng mới có thể đưa nhóm vào Chu Ma Điện."
	}
	var roster []int64
	var bad []string
	for _, m := range group.Members {
		if m.AFK {
			continue
		}
		roster = append(roster, m.CharID)
		if why := h.unfit(ctx.Context, m.CharID); why != "" {
			bad = append(bad, m.Name+" "+why)
		}
	}
	if len(roster) < domain.MinTeam {
		return nil, "Cần ít nhất 3 người đang theo nhóm mới có thể vào Chu Ma Điện."
	}
	if len(bad) > 0 {
		return nil, "Chưa thể vào Chu Ma Điện: " + strings.Join(bad, ", ") + "."
	}
	return roster, ""
}

func (h *Handler) unfit(ctx context.Context, charID int64) string {
	conn := h.conn(charID)
	if conn == nil {
		return "không trực tuyến"
	}
	if mapID, _ := conn.GetSceneInfo(); mapID != domain.HomeMapID || conn.GetChannelID() != domain.ChannelID || conn.GetInstanceRunID() > 0 {
		return "không ở Tử Tức Đảo " + domain.ChannelName
	}
	if h.fighting(charID, conn) {
		return "đang chiến đấu"
	}
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		return "chưa tải được dữ liệu"
	}
	if char.Level < domain.MinLevel {
		return "chưa đạt cấp 120"
	}
	return ""
}

func (h *Handler) leave(ctx *rtmp.RPCContext, charID int64) {
	if mapID, _ := ctx.Connection.GetSceneInfo(); mapID != domain.MapID {
		return
	}
	if h.fighting(charID, ctx.Connection) {
		say(ctx, domain.KeeperNPC, noteBusy)
		return
	}
	h.sendHome(ctx.Context, charID)
}

func (h *Handler) sendHome(ctx context.Context, charID int64) {
	if err := h.Hall.Leave(ctx, charID); err != nil {
		h.Logger.Error("demon hall leaving not saved", zap.Int64("char_id", charID), zap.Error(err))
	}
	h.move(charID, domain.HomeMapID)
}
