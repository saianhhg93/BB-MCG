// Dungeons that leave a buff on whoever enters and refuse anyone who still carries it, and doors that open a dungeon on their own terms.
package npc

import (
	"context"
	"fmt"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	"mcgame-server/internal/application/dungeonrun"
	domainbuff "mcgame-server/internal/domain/buff"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type WarSpace interface {
	Click(ctx *rtmp.RPCContext, charID int64, npcID int) bool
	Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool
}

func (h *Handler) SetWarSpace(space WarSpace) { h.warSpace = space }

func (h *Handler) SetEntryBuffs(buffs *appbuff.Service) { h.entryBuffs = buffs }

func (h *Handler) entryBuffRefusal(ctx context.Context, spec dungeonrun.DungeonSpec, charID int64) string {
	if spec.EntryBuffID <= 0 {
		return ""
	}
	if h.entryBuffs == nil {
		return "không kiểm tra được trạng thái cơ thể"
	}
	active, err := h.entryBuffs.ListActive(ctx, charID)
	if err != nil {
		return "không kiểm tra được trạng thái cơ thể"
	}
	for _, b := range active {
		if b.BuffID != spec.EntryBuffID {
			continue
		}
		if b.ExpiresAt == nil {
			return "đang Thiếu Dưỡng Khí"
		}
		return fmt.Sprintf("đang Thiếu Dưỡng Khí, còn khoảng %d phút", int(time.Until(*b.ExpiresAt).Minutes())+1)
	}
	return ""
}

func (h *Handler) giveEntryBuff(ctx context.Context, spec dungeonrun.DungeonSpec, members []entryMember) {
	if spec.EntryBuffID <= 0 {
		return
	}
	for _, m := range members {
		buff, err := h.entryBuffs.AddOrRefresh(ctx, m.id, appbuff.AddRequest{
			BuffID: spec.EntryBuffID, BuffType: domainbuff.TypeTimed, Source: "dungeon_entry", Duration: spec.EntryBuffFor,
		})
		if err != nil {
			h.logger.Error("dungeon entry buff not saved", zap.Int64("char_id", m.id), zap.Int("buff_id", spec.EntryBuffID), zap.Error(err))
			continue
		}
		rtmputils.SendLongBuff(m.conn, h.entryBuffs, buff)
	}
}

func (h *Handler) EnterDungeonVia(ctx *rtmp.RPCContext, charID int64, npcID int, spec dungeonrun.DungeonSpec) error {
	if h.dungeonRuns == nil {
		return dungeonrun.ErrRunNotFound
	}
	return h.enterDungeonAt(ctx, charID, npcID, spec, 1, false)
}
