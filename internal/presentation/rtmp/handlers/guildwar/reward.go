// Shows what the war paid: chests on the field, consolation and titles at the registrar.
package guildwar

import (
	"context"
	"fmt"

	appguildwar "mcgame-server/internal/application/guildwar"
	domain "mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

func (h *Handler) openChest(ctx *rtmp.RPCContext, charID int64) {
	conn := ctx.Connection
	if !onField(conn) || h.fighting(charID, conn) {
		note(conn, noteBusy)
		return
	}
	pay, err := h.War.OpenChest(ctx.Context, charID)
	if err != nil {
		note(conn, reason(err))
		return
	}
	h.show(ctx.Context, charID, conn, pay)
	for _, p := range pay.Prizes {
		if p.Rare {
			h.Server.BroadcastToAll("onSystemMidMsg", fmt.Sprintf("%s mở Bảo Rương Bang Hội Chiến và may mắn nhận được %d %s.", pay.Char.Name, p.Count, h.itemName(p.ItemID)))
		}
	}
}

func (h *Handler) claim(ctx *rtmp.RPCContext, charID int64) {
	pay, err := h.War.ClaimConsolation(ctx.Context, charID)
	if err != nil {
		say(ctx, domain.RegistrarNPC, reason(err))
		return
	}
	h.show(ctx.Context, charID, ctx.Connection, pay)
}

func (h *Handler) claimTitle(ctx *rtmp.RPCContext, charID int64) {
	res, err := h.War.ClaimTitle(ctx.Context, charID)
	if err != nil {
		say(ctx, domain.RegistrarNPC, reason(err))
		return
	}
	rtmputils.SendTitleGrantedCallback(ctx.Connection, res.TitleID, res.Titles, res.SpecialTitles, res.IsSpecial)
	say(ctx, domain.RegistrarNPC, "Chúc mừng bang mạnh nhất tháng! Danh hiệu có hiệu lực 30 ngày.")
}

func (h *Handler) show(ctx context.Context, charID int64, conn *rtmp.Connection, pay *appguildwar.Payout) {
	if pay.Ledger != nil {
		rtmputils.SendLedger(conn, pay.Ledger, h.Items.BuildClientItemDTO)
	}
	char := pay.Char
	_ = conn.SendCallback("onAddMoney", float64(charID), "moneyBind", float64(pay.Silver), float64(char.MoneyBind))
	_ = conn.SendCallback("onUPP", map[string]interface{}{"guildContrib": char.GuildContrib})
	h.Items.ApplyCharacterElementState(ctx, char)
	h.Items.ApplyCharacterMakerSetState(ctx, char)
	bonuses := h.Items.AggregateEquipmentStats(ctx, charID)
	rtmputils.SendExpAndLevelUpCallbacksWithEquipment(conn, char, pay.Exp, pay.LeveledUp, &bonuses)
	if pay.LeveledUp && h.Levels != nil {
		h.Levels.EmitLevelUp(ctx, charID, pay.OldLevel, char.Level)
	}
	text := fmt.Sprintf("Nhận %d kinh nghiệm, %d bạc khóa", pay.Exp, pay.Silver)
	if pay.Contrib > 0 {
		text += fmt.Sprintf(", %d cống hiến bang", pay.Contrib)
	}
	for _, p := range pay.Prizes {
		text += fmt.Sprintf(", %d %s", p.Count, h.itemName(p.ItemID))
	}
	note(conn, text+".")
}
