// Attacks from the fort panel, their outcome, and the pushes that wait until the battle screen closes.
package expedition

import (
	"context"
	"errors"
	"fmt"
	"strings"

	appcombat "mcgame-server/internal/application/combat"
	appexpedition "mcgame-server/internal/application/expedition"
	"mcgame-server/internal/application/instance"
	"mcgame-server/internal/application/stagerun"
	domain "mcgame-server/internal/domain/expedition"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) Fight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID := caller(ctx)
	area, okArea := number(args, 0)
	fort, okFort := number(args, 1)
	if charID <= 0 || !okArea || !okFort {
		return nil, nil
	}
	switch {
	case truth(args, 3):
		fort = domain.BossFort
	case fort == domain.BossFort:
		return nil, nil
	}
	if refusal := h.attack(ctx, charID, area, fort); refusal != "" {
		note(ctx.Connection, refusal)
	}
	return nil, nil
}

func (h *Handler) attack(ctx *rtmp.RPCContext, charID int64, area, fort int) string {
	conn := ctx.Connection
	mapID, _ := conn.GetSceneInfo()
	place := h.Data.GetMap(mapID)
	if place == nil || instance.RestrictedBattleMap(mapID, int(place.CopyFlag)) {
		return "Không thể tham chiến Viễn Chinh khi đang ở phó bản hoặc bản đồ PvP."
	}
	if conn.IsInBattle() || h.Battles.IsCharacterInBattle(charID) {
		return "Hãy kết thúc trận đấu trước."
	}
	inGroup, isLeader, isAFK, team, err := h.Battles.ResolveStageRoster(ctx.Context, charID, mapID)
	if err != nil {
		return noteFailed
	}
	if ok, text := stagerun.ValidatePartyLeader(inGroup, isLeader, isAFK); !ok {
		return text
	}
	ids := make([]int64, 0, len(team))
	for _, c := range team {
		if c.CurrentHP <= 0 {
			return c.Name + " đã hết máu, hãy hồi phục trước."
		}
		ids = append(ids, c.ID)
	}
	assault, err := h.War.Attack(ctx.Context, area, fort, team)
	if err != nil {
		return reason(err)
	}
	if _, err := h.Battles.StartStageBattle(ctx.Context, ids, mapID, conn.GetChannelID(), assault.Enemies, conn.IsPlayerInFront(), assault.Boss); err != nil {
		assault.Refund()
		h.Logger.Error("expedition battle not started", zap.Int("area", area), zap.Int("fort", fort), zap.Int64s("team", ids), zap.Error(err))
		return noteFailed
	}
	return ""
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	out, err := h.War.Settle(ctx, ev)
	switch {
	case errors.Is(err, appexpedition.ErrLate):
		h.tellTeam(ev.PlayerIDs, "Sự kiện đã kết thúc trước khi trận đấu xong, trận này không được tính.")
		return
	case err != nil:
		h.tellTeam(ev.PlayerIDs, noteFailed)
		return
	case !ev.Won:
		h.tellTeam(ev.PlayerIDs, "Tấn công thất bại. Hãy chỉnh đốn rồi thử lại.")
		return
	case !out.Taken && out.Fort == domain.BossFort:
		h.tellTeam(ev.PlayerIDs, "Nhóm khác đã tiêu diệt BOSS này trước.")
		return
	case !out.Taken:
		h.tellTeam(ev.PlayerIDs, "Đã hạ quái canh gác, nhưng nhóm khác chiếm được thành này trước.")
	}
	for i, id := range ev.PlayerIDs {
		pay, err := h.War.PayWin(ctx, id, out.Area, out.Fort)
		if err != nil {
			h.tellTeam([]int64{id}, noteFailed)
			continue
		}
		h.later(id, func(conn *rtmp.Connection) {
			h.showPayout(context.WithoutCancel(ctx), conn, pay)
			if i == 0 {
				h.sendArea(context.WithoutCancel(ctx), conn, out.Area)
			}
		})
	}
	if out.Taken {
		h.announce(out)
	}
}

func (h *Handler) announce(out appexpedition.Outcome) {
	if out.Fort != domain.BossFort {
		h.Server.BroadcastToAll("onCrossContentionBattleInfo", battle(out.Team[0]))
		return
	}
	names := make([]string, 0, len(out.Team))
	for _, m := range out.Team {
		names = append(names, m.Name)
	}
	h.Server.BroadcastToAll("onSystemMidMsg", "Chúc mừng "+strings.Join(names, ", ")+" đã tiêu diệt BOSS Viễn Chinh Vô Ưu!")
}

func (h *Handler) tellTeam(ids []int64, text string) {
	for _, id := range ids {
		h.later(id, func(conn *rtmp.Connection) { note(conn, text) })
	}
}

func (h *Handler) later(charID int64, show func(conn *rtmp.Connection)) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	if conn.IsInBattle() {
		h.mu.Lock()
		h.parcels[charID] = append(h.parcels[charID], show)
		h.mu.Unlock()
		return
	}
	show(conn)
}

func (h *Handler) AfterBattle(_ context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	waiting := h.parcels[charID]
	delete(h.parcels, charID)
	h.mu.Unlock()
	for _, show := range waiting {
		show(conn)
	}
}

func (h *Handler) OnLogin(charID int64) {
	h.mu.Lock()
	delete(h.parcels, charID)
	h.mu.Unlock()
}

func (h *Handler) itemName(id int) string {
	if tpl := h.Data.GetItem(id); tpl != nil && tpl.Name != "" {
		return tpl.Name
	}
	return fmt.Sprintf("vật phẩm %d", id)
}

func (h *Handler) showPayout(ctx context.Context, conn *rtmp.Connection, pay *appexpedition.Payout) {
	charID := pay.Char.ID
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		char = pay.Char
	}
	for _, ledger := range pay.Ledgers {
		rtmputils.SendLedger(conn, ledger, h.Items.BuildClientItemDTO)
	}
	_ = conn.SendCallback("onAddMoney", float64(charID), "pvePoint", float64(pay.Pve), float64(char.PvePoint))
	_ = conn.SendCallback("onUPP", map[string]interface{}{"pvePoint": char.PvePoint, "stoneSealPoint": char.StoneSealPoint})
	if pay.StoneDelta != nil {
		_ = conn.SendCallback("onAddTalentStoneInBag", pay.StoneDelta)
	}
	if pay.Exp > 0 {
		h.Items.ApplyCharacterElementState(ctx, char)
		h.Items.ApplyCharacterMakerSetState(ctx, char)
		bonuses := h.Items.AggregateEquipmentStats(ctx, charID)
		rtmputils.SendExpAndLevelUpCallbacksWithEquipment(conn, char, pay.Exp, pay.LeveledUp, &bonuses)
		if pay.LeveledUp && h.Levels != nil {
			h.Levels.EmitLevelUp(ctx, charID, pay.OldLevel, pay.Char.Level)
		}
	}
	note(conn, h.summary(pay))
}

func (h *Handler) summary(pay *appexpedition.Payout) string {
	parts := []string{fmt.Sprintf("Nhận %d Điểm Anh Linh", pay.Pve)}
	if pay.Exp > 0 {
		parts = append(parts, fmt.Sprintf("%d kinh nghiệm", pay.Exp))
	}
	if pay.Seal > 0 {
		parts = append(parts, fmt.Sprintf("%d điểm phong ấn", pay.Seal))
	}
	for _, g := range pay.Goods {
		text := fmt.Sprintf("%d %s", g.Count, h.itemName(g.ItemID))
		if g.Mailed {
			text += " (gửi qua thư)"
		}
		parts = append(parts, text)
	}
	if pay.Stone != "" {
		parts = append(parts, pay.Stone)
	}
	text := strings.Join(parts, ", ") + "."
	if pay.StoneLost {
		text += " Túi Thiên Phú Thạch đã đầy nên không nhận được thạch rơi ra."
	}
	return text
}
