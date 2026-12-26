// Open-sourced by BaoLT

package quest

import (
	"fmt"
	"strconv"

	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/infrastructure/rtmp"
	pkgerrors "mcgame-server/pkg/errors"

	"go.uber.org/zap"
)

func currentCharacterID(ctx *rtmp.RPCContext) (int64, error) {
	characterID, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, pkgerrors.ErrUnauthorized
	}
	return characterID, nil
}

func parseIntArg(arg interface{}) (int, error) {
	switch v := arg.(type) {
	case float64:
		return int(v), nil
	case int:
		return v, nil
	case string:
		parsed, err := strconv.Atoi(v)
		if err != nil {
			return 0, pkgerrors.ErrInvalidArgs
		}
		return parsed, nil
	default:
		return 0, pkgerrors.ErrInvalidArgs
	}
}

func (h *Handler) sendAddQuestCallback(ctx *rtmp.RPCContext, charID int64, qp *domainquest.QuestProgress) {
	activeQuests, _ := h.questService.GetActiveQuests(ctx.Context, charID)
	payload, ok := h.questService.AddQuestPayload(ctx.Context, qp, len(activeQuests))
	if !ok {
		h.logger.Warn("Quest without template, onAddChaQuest skipped", zap.Int("quest_id", qp.QuestID))
		return
	}

	if err := ctx.Connection.SendCallback("onAddChaQuest", payload); err != nil {
		h.logger.Error("Failed to send onAddChaQuest callback", zap.Error(err))
	}
}

func getCurrencyAmount(c *domainchar.Character, key string) float64 {
	switch key {
	case "money":
		return float64(c.Money)
	case "moneyBind":
		return float64(c.MoneyBind)
	case "gold":
		return float64(c.Gold)
	case "goldBind":
		return float64(c.GoldBind)
	case "expBattle":
		return float64(c.ExpBattle)
	default:
		return 0
	}
}

func invalidTypeError(name string, value interface{}) error {
	return fmt.Errorf("invalid %s type %T", name, value)
}
