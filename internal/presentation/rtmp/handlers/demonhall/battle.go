// Fights and chests of Chu Ma Điện. Only the leader starts a fight; every member who entered and stands in the hall joins it. What a
// win paid is shown after the battle screen closes.
package demonhall

import (
	"context"
	"errors"
	"fmt"
	"strings"

	appcombat "mcgame-server/internal/application/combat"
	appdemonhall "mcgame-server/internal/application/demonhall"
	domain "mcgame-server/internal/domain/demonhall"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

const maxFighters = 5

type parcel struct {
	news []string
	pays []*appdemonhall.Payout
}

func (h *Handler) challenge(ctx *rtmp.RPCContext, charID int64, spawnID int) {
	npcID := 0
	h.mu.Lock()
	if sp, ok := h.shown[spawnID]; ok {
		npcID = sp.NPCID
	}
	h.mu.Unlock()
	if npcID == 0 || !inHall(ctx.Connection) {
		say(ctx, spawnID, appdemonhall.NoteGone)
		return
	}
	entrants, err := h.Hall.Entrants(ctx.Context)
	if err != nil {
		h.Logger.Error("demon hall entrants not read", zap.Error(err))
		say(ctx, spawnID, noteFailed)
		return
	}
	roster, refusal := h.roster(ctx.Context, charID, entrants)
	if refusal != "" {
		say(ctx, spawnID, refusal)
		return
	}
	if err := h.fight(ctx.Context, roster, npcID, spawnID, ctx.Connection.IsPlayerInFront()); err != nil {
		say(ctx, spawnID, reason(err))
	}
}

func (h *Handler) roster(ctx context.Context, charID int64, entrants map[int64]appdemonhall.Entrant) ([]int64, string) {
	if e, ok := entrants[charID]; !ok || e.Left {
		return nil, noteOutside
	}
	if h.fighting(charID, h.conn(charID)) {
		return nil, noteBusy
	}
	group, err := h.Groups.GetGroupByMember(ctx, charID)
	if err != nil {
		return nil, noteFailed
	}
	ids := []int64{charID}
	if group != nil {
		if group.LeaderID != charID {
			return nil, "Chỉ nhóm trưởng mới có thể khiêu chiến."
		}
		for _, m := range group.Members {
			if e, ok := entrants[m.CharID]; m.CharID != charID && !m.AFK && ok && !e.Left {
				ids = append(ids, m.CharID)
			}
		}
	}
	var out []int64
	for _, id := range ids {
		conn := h.conn(id)
		if conn == nil || !inHall(conn) || h.fighting(id, conn) {
			continue
		}
		if char, err := h.Chars.GetByID(ctx, id); err == nil && char != nil && char.CurrentHP > 0 {
			out = append(out, id)
		}
	}
	if len(out) == 0 || out[0] != charID {
		return nil, "Bạn đã hết máu, hãy hồi phục trước."
	}
	return out[:min(len(out), maxFighters)], ""
}

func (h *Handler) fight(ctx context.Context, roster []int64, npcID, spawnID int, inFront bool) error {
	level := domain.MinLevel
	for _, id := range roster {
		if char, err := h.Chars.GetByID(ctx, id); err == nil && char != nil {
			level = max(level, char.Level)
		}
	}
	enemies, err := h.Hall.Enemies(npcID, level)
	if err != nil {
		h.Logger.Error("demon hall enemies not built", zap.Int("npc_id", npcID), zap.Error(err))
		return err
	}
	boss, err := h.Hall.Challenge(spawnID, roster)
	if err != nil {
		return err
	}
	if _, err := h.Battles.StartStageBattle(ctx, roster, domain.MapID, domain.ChannelID, enemies, inFront, boss); err != nil {
		h.Hall.Release(spawnID)
		h.Logger.Error("demon hall battle not started", zap.Int("npc_id", npcID), zap.Int64s("roster", roster), zap.Error(err))
		return err
	}
	return nil
}

func (h *Handler) OnStageBattleEnd(ctx context.Context, ev appcombat.StageBattleResult) {
	err := h.Hall.BattleEnded(ctx, ev)
	news := ""
	switch {
	case errors.Is(err, appdemonhall.ErrLate):
		if ev.Won {
			news = "Mục tiêu đã biến mất trước khi trận đấu kết thúc, trận này không có thưởng."
		}
	case err != nil:
		h.Logger.Error("demon hall battle not settled", zap.Error(err))
		return
	case !ev.Won:
		news = "Khiêu chiến thất bại. Hãy hồi phục rồi thử lại."
	default:
		h.payWin(ctx, ev)
		return
	}
	for _, id := range ev.PlayerIDs {
		h.deliver(ctx, id, parcel{news: []string{news}})
	}
}

func (h *Handler) payWin(ctx context.Context, ev appcombat.StageBattleResult) {
	var names []string
	for _, id := range ev.PlayerIDs {
		pay, err := h.Hall.PayKill(ctx, id, ev.BossNID)
		if err != nil {
			h.Logger.Error("demon hall win not paid", zap.Int64("char_id", id), zap.Int("npc_id", ev.BossNID), zap.Error(err))
			h.deliver(ctx, id, parcel{news: []string{noteFailed}})
			continue
		}
		names = append(names, pay.Char.Name)
		h.deliver(ctx, id, parcel{news: []string{"Đã đánh bại " + h.npcName(ev.BossNID) + "."}, pays: []*appdemonhall.Payout{pay}})
		h.boast(pay)
	}
	if ev.BossNID == domain.KingNPC {
		h.Server.BroadcastToAll("onSystemMidMsg", "Chúc mừng "+strings.Join(names, ", ")+" đã tiêu diệt Chu Ma Vương! Bảo Rương Ma Điện xuất hiện trong 5 phút.")
	}
	h.refreshSpawns()
}

func (h *Handler) boast(pay *appdemonhall.Payout) {
	if pay.Rare {
		h.Server.BroadcastToAll("onSystemMidMsg", fmt.Sprintf("%s trong Chu Ma Điện đã may mắn nhận được %d %s.", pay.Char.Name, pay.Count, h.itemName(pay.ItemID)))
	}
}

func (h *Handler) deliver(ctx context.Context, charID int64, p parcel) {
	conn := h.conn(charID)
	if conn == nil {
		return
	}
	if conn.IsInBattle() {
		h.mu.Lock()
		old := h.parcels[charID]
		h.parcels[charID] = parcel{news: append(old.news, p.news...), pays: append(old.pays, p.pays...)}
		h.mu.Unlock()
		return
	}
	h.hand(ctx, charID, conn, p)
}

func (h *Handler) hand(ctx context.Context, charID int64, conn *rtmp.Connection, p parcel) {
	for _, text := range p.news {
		note(conn, text)
	}
	for _, pay := range p.pays {
		h.show(ctx, charID, conn, pay)
	}
}

func (h *Handler) show(ctx context.Context, charID int64, conn *rtmp.Connection, pay *appdemonhall.Payout) {
	char, err := h.Chars.GetByID(ctx, charID)
	if err != nil || char == nil {
		char = pay.Char
	}
	if pay.Ledger != nil {
		rtmputils.SendLedger(conn, pay.Ledger, h.Items.BuildClientItemDTO)
	}
	_ = conn.SendCallback("onAddMoney", float64(charID), "moneyBind", float64(pay.Silver), float64(char.MoneyBind))
	h.Items.ApplyCharacterElementState(ctx, char)
	h.Items.ApplyCharacterMakerSetState(ctx, char)
	bonuses := h.Items.AggregateEquipmentStats(ctx, charID)
	rtmputils.SendExpAndLevelUpCallbacksWithEquipment(conn, char, pay.Exp, pay.LeveledUp, &bonuses)
	if pay.LeveledUp && h.Levels != nil {
		h.Levels.EmitLevelUp(ctx, charID, pay.OldLevel, pay.Char.Level)
	}
	text := fmt.Sprintf("Nhận %d kinh nghiệm, %d bạc khóa", pay.Exp, pay.Silver)
	if pay.ItemID > 0 {
		text += fmt.Sprintf(", %d %s", pay.Count, h.itemName(pay.ItemID))
		if pay.Mailed {
			text += " (gửi qua thư)"
		}
	}
	if pay.Medal {
		text += ", Ấn Chương Yêu Thú"
	}
	note(conn, text+".")
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	conn := h.conn(charID)
	if conn == nil || conn.IsInBattle() {
		return
	}
	h.mu.Lock()
	p, ok := h.parcels[charID]
	delete(h.parcels, charID)
	h.mu.Unlock()
	if ok {
		h.hand(ctx, charID, conn, p)
	}
}

func (h *Handler) OnLogin(charID int64) {
	h.mu.Lock()
	delete(h.parcels, charID)
	h.mu.Unlock()
}

func (h *Handler) openChest(ctx *rtmp.RPCContext, charID int64, chestID int) {
	conn := ctx.Connection
	if !inHall(conn) || h.fighting(charID, conn) {
		note(conn, noteBusy)
		return
	}
	pay, err := h.Hall.OpenChest(ctx.Context, charID, chestID)
	if err != nil {
		note(conn, reason(err))
		return
	}
	note(conn, "Đã mở Bảo Rương Ma Điện!")
	h.show(ctx.Context, charID, conn, pay)
	h.boast(pay)
	h.refreshSpawns()
	h.sendHome(ctx.Context, charID)
}
