// The charms and keys of the maze, used from the bag by a leader who stands on a floor. Three charms strengthen the whole team for a quarter
// of an hour, one throws it to a random floor of the first twelve, one sets monsters on another team of the same floor.
package mirage

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	appbuff "mcgame-server/internal/application/buff"
	appitem "mcgame-server/internal/application/item"
	appmirage "mcgame-server/internal/application/mirage"
	domainbuff "mcgame-server/internal/domain/buff"
	domainitem "mcgame-server/internal/domain/item"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const maxTargets = 8

var charmBuffs = map[int]int{domain.ExpCharm: domain.ExpBuff, domain.PowerCharm: domain.PowerBuff, domain.VigourCharm: domain.VigourBuff}

func (h *Handler) UseItem(ctx *rtmp.RPCContext, charID int64, it *domainitem.Item) (handled, used bool) {
	if it.TemplateID < domain.BronzeKey || it.TemplateID > domain.JumpCharm {
		return false, false
	}
	refusal := h.use(ctx, charID, it)
	note(ctx.Connection, refusal)
	return true, refusal == ""
}

func (h *Handler) use(ctx *rtmp.RPCContext, charID int64, it *domainitem.Item) string {
	if it.TemplateID <= domain.GoldKey {
		return "Hãy nhấp vào bảo rương trong Ảo Cảnh Tầm Bảo để dùng chìa khóa."
	}
	h.gate.Lock()
	defer h.gate.Unlock()
	ids, floor, refusal := h.climbers(ctx, charID)
	switch {
	case refusal != "":
		return refusal
	case floor == 0:
		return "Bùa phép chỉ dùng được trong các tầng của Ảo Cảnh Tầm Bảo."
	case it.SlotType != domainitem.SlotTypeBag || h.Maze.Expired(it):
		return "Bùa phép này đã hết hạn."
	case it.TemplateID == domain.LureCharm:
		return h.offerTargets(ctx, ids, it.ID)
	}
	defer h.Items.LockCharacter(charID)()
	ledger := h.Items.OpenLedger(charID)
	if err := ledger.Take(ctx.Context, it.ID, 1); err != nil {
		h.Logger.Warn("mirage charm not taken", zap.Int64("char_id", charID), zap.Error(err))
		return noteFailed
	}
	if buffID, strengthens := charmBuffs[it.TemplateID]; strengthens {
		for _, id := range ids {
			h.bless(ctx.Context, id, buffID, it.TemplateID)
		}
	} else {
		to := h.Maze.Jump(ctx.Context, ids)
		h.arrive(ids, to, fmt.Sprintf("Đạn Khiêu Phù đưa bạn đến tầng %d.", to))
	}
	rtmputils.SendLedger(ctx.Connection, ledger, h.Items.BuildClientItemDTO)
	return ""
}

func (h *Handler) bless(ctx context.Context, charID int64, buffID, charm int) {
	conn := h.conn(charID)
	b, err := h.Buffs.AddOrRefresh(ctx, charID, appbuff.AddRequest{BuffID: buffID, BuffType: domainbuff.TypeTimed, Source: appmirage.StageKey, Duration: appmirage.CharmDuration, StackCount: 1})
	if err != nil {
		h.Logger.Error("mirage charm without effect", zap.Int64("char_id", charID), zap.Int("buff_id", buffID), zap.Error(err))
		return
	}
	rtmputils.SendLongBuff(conn, h.Buffs, b)
	h.refreshStats(ctx, charID, conn)
	note(conn, h.itemName(charm)+" có hiệu lực trong 15 phút.")
}

func (h *Handler) refreshStats(ctx context.Context, charID int64, conn *rtmp.Connection) {
	if char, err := h.Chars.GetByID(ctx, charID); err == nil && char != nil && conn != nil {
		rtmputils.RefreshAndPushCharacterStats(&rtmp.RPCContext{Context: ctx, Connection: conn}, h.Items, char.Clone())
	}
}

func (h *Handler) guarded(ids []int64) bool {
	for _, id := range ids {
		if h.Maze.Now().Before(h.lured[id]) {
			return true
		}
	}
	return false
}

func (h *Handler) offerTargets(ctx *rtmp.RPCContext, mine []int64, itemID int64) string {
	own := map[int64]bool{}
	for _, id := range mine {
		own[id] = true
	}
	var choices []string
	for _, conn := range h.Server.GetSceneManager().GetSceneConnections(h.line().ID, placeOf(ctx.Connection), 0) {
		id := conn.GetCharacterID()
		if own[id] || len(choices) >= 2*maxTargets {
			continue
		}
		if ids, refusal := h.team(ctx.Context, id); refusal == "" && !h.guarded(ids) {
			choices = append(choices, fmt.Sprintf("Nhóm của %s (%d người)", h.nameOf(ctx.Context, id), len(ids)), fmt.Sprintf("%s%d_%d", lurePrefix, itemID, id))
		}
	}
	if len(choices) == 0 {
		return "Không có nhóm nào khác ở tầng này để dẫn quái vật tới."
	}
	h.menu(ctx, domain.CityEnvoy, "Dẫn quái vật tới nhóm nào?", append(choices, "Thôi", closeFunc)...)
	return ""
}

func (h *Handler) lure(ctx *rtmp.RPCContext, charID int64, arg string) string {
	h.gate.Lock()
	defer h.gate.Unlock()
	first, second, _ := strings.Cut(arg, "_")
	itemID, _ := strconv.ParseInt(first, 10, 64)
	targetID, _ := strconv.ParseInt(second, 10, 64)
	mine, floor, refusal := h.climbers(ctx, charID)
	if refusal != "" {
		return refusal
	}
	defer h.Items.LockCharacter(charID)()
	it, err := h.Items.GetItemByID(ctx.Context, charID, itemID)
	if err != nil || it.TemplateID != domain.LureCharm || it.SlotType != domainitem.SlotTypeBag || h.Maze.Expired(it) {
		return "Bùa phép này không còn dùng được."
	}
	for _, id := range mine {
		if id == targetID {
			return noteFailed
		}
	}
	target := h.conn(targetID)
	if floor == 0 || target == nil || placeOf(target) != domain.MapOf(floor) {
		return "Nhóm này không còn ở tầng của bạn."
	}
	ids, busy := h.team(ctx.Context, targetID)
	if busy != "" || h.guarded(ids) {
		return "Nhóm này đang giao chiến hoặc vừa bị tập kích, hãy chọn nhóm khác."
	}
	ledger := h.Items.OpenLedger(charID)
	if err := ledger.Take(ctx.Context, itemID, 1); err != nil {
		return noteFailed
	}
	if err := h.engage(ctx.Context, ids, floor, true, h.Maze.Lure(floor)); err != nil {
		h.giveBack(ctx.Context, charID, ledger)
		rtmputils.SendLedger(ctx.Connection, ledger, h.Items.BuildClientItemDTO)
		return noteFailed
	}
	h.guard(ids)
	rtmputils.SendLedger(ctx.Connection, ledger, h.Items.BuildClientItemDTO)
	for _, id := range ids {
		note(h.conn(id), h.nameOf(ctx.Context, charID)+" dùng Dẫn Ma Phù, quái vật tập kích nhóm bạn!")
	}
	note(ctx.Connection, "Quái vật đã tập kích nhóm của "+h.nameOf(ctx.Context, targetID)+".")
	return ""
}

func (h *Handler) giveBack(ctx context.Context, charID int64, ledger *appitem.Ledger) {
	if err := ledger.Undo(ctx); err != nil {
		h.Logger.Error("mirage charm not given back", zap.Int64("char_id", charID), zap.Error(err))
	}
}

func (h *Handler) guard(ids []int64) {
	for _, id := range ids {
		h.lured[id] = h.Maze.Now().Add(appmirage.LureGuard)
	}
}
