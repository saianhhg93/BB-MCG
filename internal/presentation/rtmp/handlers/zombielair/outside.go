// Gatekeeper NPC 1633 (map 9): daily ticket, solo entry, Cổ Đồng exchange, shop and rules.
package zombielair

import (
	"errors"
	"fmt"
	"strconv"

	appzombielair "mcgame-server/internal/application/zombielair"
	domainpet "mcgame-server/internal/domain/pet"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

func (h *Handler) checkOutsideCaller(ctx *rtmp.RPCContext, charID int64) string {
	if !h.IsOpen() {
		return appzombielair.ErrEventClosed.Error()
	}
	mapID, _ := ctx.Connection.GetSceneInfo()
	if mapID != appzombielair.EntryMapOutside {
		return "Hãy đến gặp Kẻ Gác Cổng Địa Ngục tại Đông Huyền Thành."
	}
	if h.inBattle(charID, ctx.Connection) {
		return noteBusy
	}
	return ""
}

func (h *Handler) clickGatekeeper(ctx *rtmp.RPCContext, charID int64) {
	if refused := h.checkOutsideCaller(ctx, charID); refused != "" {
		npcMsg(ctx.Connection, appzombielair.EntryNPCID, refused)
		return
	}
	h.sendGatekeeperMenu(ctx)
}

func (h *Handler) sendGatekeeperMenu(ctx *rtmp.RPCContext) {
	name := h.npcName(appzombielair.EntryNPCID, "Kẻ Gác Cổng Địa Ngục")
	content := "Quỷ Môn Quan đã mở! Hãy nhận Giấy Chiêu Mộ và một mình tiến vào Sào Huyệt Cương Thi."
	if h.Data != nil {
		if tpl := h.Data.GetNPC(appzombielair.EntryNPCID); tpl != nil && tpl.OnServiceText != "" {
			content = tpl.OnServiceText
		}
	}
	options := []map[string]interface{}{
		{"label": "Nhận Giấy Chiêu Mộ", "func": "zl_ticket"},
		{"label": "Vào Sào Huyệt Cương Thi", "func": "zl_enter"},
		{"label": "Đổi Cổ Đồng lấy EXP nhân vật", "func": "zl_ex_char"},
		{"label": "Đổi Cổ Đồng lấy EXP pet", "func": "zl_ex_pet"},
		{"label": "Cửa hàng", "func": "zl_shop"},
		{"label": "Thể lệ", "func": "zl_rules"},
	}
	if err := ctx.Connection.SendCallbackSync("onList", appzombielair.EntryNPCID, name, content, options); err != nil {
		h.Logger.Error("zombie lair gatekeeper menu failed", zap.Error(err))
	}
}

func (h *Handler) execOutsideScript(ctx *rtmp.RPCContext, charID int64, funcID string) {
	if refused := h.checkOutsideCaller(ctx, charID); refused != "" {
		npcMsg(ctx.Connection, appzombielair.EntryNPCID, refused)
		return
	}
	switch funcID {
	case "zl_menu":
		h.sendGatekeeperMenu(ctx)
	case "zl_ticket":
		h.claimTicket(ctx, charID)
	case "zl_enter":
		h.enter(ctx, charID)
	case "zl_shop":
		if h.OpenShop != nil {
			if err := h.OpenShop(ctx, appzombielair.ShopID); err != nil {
				h.Logger.Error("zombie lair open shop failed", zap.Error(err))
			}
		}
	case "zl_rules":
		back := []map[string]interface{}{{"label": "Quay lại", "func": "zl_menu"}}
		_ = ctx.Connection.SendCallbackSync("onList", appzombielair.EntryNPCID, "Thể lệ", h.Lair.RulesText(), back)
	case "zl_ex_char":
		h.sendExchangeMenu(ctx, false)
	case "zl_ex_pet":
		h.sendExchangeMenu(ctx, true)
	case "zl_ex_char_1":
		h.exchange(ctx, charID, false, false)
	case "zl_ex_char_all":
		h.exchange(ctx, charID, false, true)
	case "zl_ex_pet_1":
		h.exchange(ctx, charID, true, false)
	case "zl_ex_pet_all":
		h.exchange(ctx, charID, true, true)
	}
}

func (h *Handler) claimTicket(ctx *rtmp.RPCContext, charID int64) {
	ledger, err := h.Lair.ClaimDailyTicket(ctx.Context, charID)
	if err != nil {
		npcMsg(ctx.Connection, appzombielair.EntryNPCID, userErr(err))
		return
	}
	rtmputils.SendLedger(ctx.Connection, ledger, h.Items.BuildClientItemDTO)
	npcMsg(ctx.Connection, appzombielair.EntryNPCID, fmt.Sprintf("Bạn đã nhận 1 [%s] (hạn 24 giờ).", appzombielair.TicketName))
}

func (h *Handler) enter(ctx *rtmp.RPCContext, charID int64) {
	if h.Groups != nil {
		g, err := h.Groups.GetGroupByMember(ctx.Context, charID)
		if err != nil {
			npcMsg(ctx.Connection, appzombielair.EntryNPCID, "Không thể kiểm tra trạng thái nhóm.")
			return
		}
		if g != nil && len(g.Members) > 0 {
			npcMsg(ctx.Connection, appzombielair.EntryNPCID, "Hãy rời nhóm trước, Sào Huyệt chỉ đi một mình.")
			return
		}
	}
	run, ledger, err := h.Lair.Enter(ctx.Context, charID, ctx.Connection.GetChannelID())
	if err != nil {
		npcMsg(ctx.Connection, appzombielair.EntryNPCID, userErr(err))
		return
	}
	x, y := h.Places.GetSafePoint(appzombielair.MapFloor1)
	ctx.Connection.SetInstanceRunID(run.ID)
	if h.Scenes == nil || !h.Scenes.TransportPlayer(charID, appzombielair.MapFloor1, x, y) {
		ctx.Connection.SetInstanceRunID(0)
		h.Lair.RollbackEnter(ctx.Context, run.ID, charID, ledger)
		npcMsg(ctx.Connection, appzombielair.EntryNPCID, "Không thể vào Sào Huyệt, đã hoàn lại vé.")
		return
	}
	rtmputils.SendLedger(ctx.Connection, ledger, h.Items.BuildClientItemDTO)
	midMsg(ctx.Connection, fmt.Sprintf("Đã vào %s (Tầng 1/%d). Thời gian phiên: %d phút.", appzombielair.Name, appzombielair.MaxFloor, appzombielair.RunMinutes))
}

func (h *Handler) sendExchangeMenu(ctx *rtmp.RPCContext, toPet bool) {
	target := "nhân vật"
	prefix := "zl_ex_char"
	if toPet {
		target = "pet đang theo"
		prefix = "zl_ex_pet"
	}
	options := []map[string]interface{}{
		{"label": "Đổi 1 Cổ Đồng", "func": prefix + "_1"},
		{"label": "Đổi hết Cổ Đồng", "func": prefix + "_all"},
		{"label": "Quay lại", "func": "zl_menu"},
	}
	content := fmt.Sprintf("Mỗi Cổ Đồng đổi 0,3 × EXP cơ bản cho %s. Bạn muốn đổi bao nhiêu?", target)
	_ = ctx.Connection.SendCallbackSync("onList", appzombielair.EntryNPCID, "Đổi Cổ Đồng", content, options)
}

func (h *Handler) exchange(ctx *rtmp.RPCContext, charID int64, toPet, all bool) {
	res, err := h.Lair.ExchangeCoins(ctx.Context, charID, toPet, all)
	if err != nil {
		npcMsg(ctx.Connection, appzombielair.EntryNPCID, userErr(err))
		return
	}
	rtmputils.SendLedger(ctx.Connection, res.Ledger, h.Items.BuildClientItemDTO)
	if toPet && res.Pet != nil {
		sendPetExpCallbacks(ctx.Connection, res.Pet, res.PetLeveled)
		npcMsg(ctx.Connection, appzombielair.EntryNPCID, fmt.Sprintf("Đổi thành công %d Cổ Đồng: pet nhận %d EXP.", res.CoinsUsed, res.ExpGained))
		return
	}
	if res.Char != nil {
		rtmputils.SendExpAndLevelUpWithRefresh(ctx.Context, ctx.Connection, h.Items, res.Char, res.ExpGained, res.LeveledUp)
	}
	npcMsg(ctx.Connection, appzombielair.EntryNPCID, fmt.Sprintf("Đổi thành công %d Cổ Đồng: nhận %d EXP.", res.CoinsUsed, res.ExpGained))
}

func sendPetExpCallbacks(conn *rtmp.Connection, pet *domainpet.Pet, leveledUp bool) {
	if conn == nil || pet == nil {
		return
	}
	_ = conn.SendCallback("onUpdatePet", float64(pet.ID), "exp", strconv.FormatInt(pet.ClientExperience(), 10))
	if leveledUp {
		_ = conn.SendCallback("onUpdatePet", float64(pet.ID), "level", strconv.Itoa(pet.Level))
		rtmputils.SendPetSoulSlots(conn, pet)
	}
}

func userErr(err error) string {
	for _, known := range []error{
		appzombielair.ErrEventClosed,
		appzombielair.ErrLevelTooLow,
		appzombielair.ErrTicketLimit,
		appzombielair.ErrBagFull,
		appzombielair.ErrTicketMissing,
		appzombielair.ErrTicketExpired,
		appzombielair.ErrAlreadyInRun,
		appzombielair.ErrNotInLair,
		appzombielair.ErrNoActivePet,
		appzombielair.ErrNoCoins,
		appzombielair.ErrGone,
		appzombielair.ErrBadPhase,
	} {
		if errors.Is(err, known) {
			return known.Error()
		}
	}
	return noteFailed
}
