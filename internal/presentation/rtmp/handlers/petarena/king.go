// Thú Vương Tranh Bá requests, named as in the Lezi client. The panel belongs to our own client extension, so every request answers through
// the responder: the whole panel, plus note with the line to show. No Lezi callback is pushed, the shipped clients do not have them.
package petarena

import (
	"context"
	"fmt"
	"strconv"

	apppetarena "mcgame-server/internal/application/petarena"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func (h *Handler) registerKing(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getPetArenaKingData", h.KingData)
	dispatcher.Register("payKingTicket", h.KingTicket)
	dispatcher.Register("getPetArenaKingConf", h.KingConf)
	dispatcher.Register("petArenaKingTicket", h.KingTeam)
	dispatcher.Register("petArenaKingFight", h.KingFight)
	dispatcher.Register("addPetFightNumKing", h.KingTurn)
	dispatcher.Register("clearKingArenaCD", h.KingWait)
	dispatcher.Register("getPetRankAwardKing", h.KingAward)
}

func (h *Handler) kingReply(ctx *rtmp.RPCContext, charID int64, note string, err error) (interface{}, error) {
	if err != nil {
		text, known := apppetarena.PlayerMessage(err)
		if !known {
			h.logger.Error("king arena request failed", zap.Int64("character_id", charID), zap.Error(err))
			text = "Không thể xử lý yêu cầu, vui lòng thử lại."
		}
		note = text
	}
	view, err := h.arenaService.KingView(requestContext(ctx), charID)
	if err != nil {
		h.logger.Error("king arena panel failed", zap.Int64("character_id", charID), zap.Error(err))
		return map[string]interface{}{"state": apppetarena.KingIdle, "note": "Không tải được dữ liệu, vui lòng thử lại."}, nil
	}
	view["note"] = note
	return view, nil
}

func (h *Handler) KingData(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	return h.kingReply(ctx, charID, "", nil)
}

func (h *Handler) KingTicket(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.kingSpend(ctx, "Đã mua vé, hãy xếp đội hình.", h.arenaService.KingBuyTicket)
}

func (h *Handler) KingTurn(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	seen, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	return h.kingSpend(ctx, "Đã mua thêm 1 lượt.", func(c context.Context, id int64) (*domainchar.Character, error) {
		return h.arenaService.KingBuyTurn(c, id, int(seen))
	})
}

func (h *Handler) KingWait(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.kingSpend(ctx, "Đã xoá thời gian chờ.", h.arenaService.KingClearWait)
}

func (h *Handler) kingSpend(ctx *rtmp.RPCContext, done string, buy func(context.Context, int64) (*domainchar.Character, error)) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	char, err := buy(requestContext(ctx), charID)
	if err == nil {
		h.push(ctx, "onUPP", map[string]interface{}{"gold": char.Gold, "goldBind": char.GoldBind})
	}
	return h.kingReply(ctx, charID, done, err)
}

func (h *Handler) KingConf(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	pets, conf, err := h.arenaService.KingFormation(requestContext(ctx), charID)
	if err != nil {
		return h.refuse(ctx, "getPetArenaKingConf", err)
	}
	rows := make([]interface{}, 0, len(pets))
	for _, p := range pets {
		rows = append(rows, map[string]interface{}{
			"id": strconv.FormatInt(p.ID, 10), "name": p.Name, "level": p.Level, "kind": p.TemplateID, "grow": fmt.Sprintf("%.2f", p.GrowRate),
		})
	}
	seats := make(map[string]interface{}, len(conf))
	for seat, value := range conf {
		if row, ok := value.(map[string]interface{}); ok {
			if id, err := parseInt64Arg(row["pid"]); err == nil {
				seats[seat] = strconv.FormatInt(id, 10)
			}
		}
	}
	return map[string]interface{}{"pets": rows, "seats": seats, "limit": apppetarena.KingMaxPets}, nil
}

func (h *Handler) KingTeam(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	sent, err := parseConfArg(args[0])
	if err != nil {
		return nil, err
	}
	conf := make(map[string]interface{}, len(sent))
	for seat, value := range sent {
		pos, err := strconv.Atoi(seat)
		if err != nil || pos < 0 || pos > 9 {
			return nil, pkgerrors.ErrInvalidArgs
		}
		if row, ok := value.(map[string]interface{}); ok {
			value = row["pid"]
		}
		petID, err := parseInt64Arg(value)
		if err != nil {
			return nil, err
		}
		conf[seat] = map[string]interface{}{"pid": float64(petID), "pos": float64(pos)}
	}
	err = h.arenaService.KingSetTeam(requestContext(ctx), charID, conf)
	saved := err == nil
	reply, err := h.kingReply(ctx, charID, "Đã lưu đội hình.", err)
	if view, ok := reply.(map[string]interface{}); ok {
		view["saved"] = saved
	}
	return reply, err
}

func (h *Handler) KingFight(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	if err := ensureArgs(args, 1); err != nil {
		return nil, err
	}
	opponent, err := parseInt64Arg(args[0])
	if err != nil {
		return nil, err
	}
	out, err := h.arenaService.KingFight(requestContext(ctx), charID, opponent)
	if err != nil {
		return h.kingReply(ctx, charID, "", err)
	}
	if out.Points > 0 {
		h.pushPoints(ctx, charID, domainchar.CurrencyPetArena, out.Points, out.Char.PetArenaPoint)
	}
	note := fmt.Sprintf("Thua %s, nhận %d điểm đấu pet.", out.DefenderName, out.Points)
	if out.Won {
		note = fmt.Sprintf("Thắng %s, nhận %d điểm đấu pet.", out.DefenderName, out.Points)
	}
	if out.NewPlace > 0 {
		note += fmt.Sprintf(" Bạn lên hạng %d.", out.NewPlace)
	}
	reply, err := h.kingReply(ctx, charID, note, nil)
	if view, ok := reply.(map[string]interface{}); ok {
		view["bid"] = strconv.FormatInt(out.BattleID, 10)
	}
	return reply, err
}

func (h *Handler) KingAward(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := currentCharacterID(ctx)
	if err != nil {
		return nil, err
	}
	char, points, err := h.arenaService.KingClaim(requestContext(ctx), charID)
	if err == nil {
		h.pushPoints(ctx, charID, domainchar.CurrencyPetArena, points, char.PetArenaPoint)
	}
	return h.kingReply(ctx, charID, fmt.Sprintf("Đã nhận %d điểm đấu pet.", points), err)
}
