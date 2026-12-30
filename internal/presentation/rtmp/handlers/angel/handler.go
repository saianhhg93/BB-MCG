// RTMP handler for Angel Blessing (Thiên Sứ Eva) post-battle menu and accept/decline scripts.
package angel

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	appangel "mcgame-server/internal/application/angel"
	appquest "mcgame-server/internal/application/quest"
	domainchar "mcgame-server/internal/domain/character"
	domainquest "mcgame-server/internal/domain/quest"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	ScriptDecline      = "angel_decline"
	ScriptAcceptPrefix = "angel_accept_"
	defaultEvaText     = "Ngươi là người may mắn được Thiên Sứ Eva chọn để chúc phúc!"
)

type QuestAcceptedPusher interface {
	PushQuestAcceptedCallbacks(ctx *rtmp.RPCContext, characterID int64, questID, npcID int, qp *domainquest.QuestProgress, char *domainchar.Character, feeInfo appquest.AcceptFeeInfo)
}

type BattleStateChecker interface {
	IsCharacterInBattle(charID int64) bool
}

type QuestTemplateSource interface {
	GetQuest(id int) *models.QuestTemplate
}

type Deps struct {
	Angel     *appangel.Service
	Quests    *appquest.Service
	Callbacks QuestAcceptedPusher
	Battles   BattleStateChecker
	Data      QuestTemplateSource
	Server    *rtmp.Server
	Logger    *zap.Logger
}

type Handler struct {
	Deps
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps}
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	if h.Server == nil || charID <= 0 {
		return nil
	}
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func (h *Handler) inBattle(charID int64, conn *rtmp.Connection) bool {
	return (conn != nil && conn.IsInBattle()) || (h.Battles != nil && h.Battles.IsCharacterInBattle(charID))
}

func (h *Handler) AfterBattle(ctx context.Context, charID int64) {
	if h == nil || h.Angel == nil {
		return
	}
	conn := h.conn(charID)
	if conn == nil || h.inBattle(charID, conn) {
		return
	}
	offer, ok := h.Angel.TakePendingOffer(ctx, charID)
	if !ok {
		return
	}
	content := defaultEvaText
	if h.Data != nil {
		if tpl := h.Data.GetQuest(offer.QuestID); tpl != nil && tpl.StartText != "" {
			content = tpl.StartText
		}
	}
	options := []map[string]interface{}{
		{"label": "Nhận lời chúc phúc", "func": fmt.Sprintf("%s%d", ScriptAcceptPrefix, offer.QuestID)},
		{"label": "Để lúc khác", "func": ScriptDecline},
	}
	if err := conn.SendCallbackSync("onList", appangel.EvaNPCID, appangel.EvaNPCName, content, options); err != nil {
		h.Logger.Error("Failed to send Angel Eva onList callback", zap.Int64("char_id", charID), zap.Int("quest_id", offer.QuestID), zap.Error(err))
	}
}

func (h *Handler) Script(ctx *rtmp.RPCContext, charID int64, funcID string) bool {
	if h == nil || ctx == nil || ctx.Connection == nil {
		return false
	}
	if funcID == ScriptDecline {
		return true
	}
	if !strings.HasPrefix(funcID, ScriptAcceptPrefix) {
		return false
	}
	questID, err := strconv.Atoi(strings.TrimPrefix(funcID, ScriptAcceptPrefix))
	if err != nil || questID <= 0 {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Lời mời không hợp lệ.")
		return true
	}
	if h.inBattle(charID, ctx.Connection) {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Hãy kết thúc trận đấu trước.")
		return true
	}
	if h.Quests == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể nhận nhiệm vụ lúc này.")
		return true
	}
	qp, char, feeInfo, err := h.Quests.AcceptQuestWithFeeInfo(ctx.Context, charID, questID, h.Quests.GetInitialObjectives(questID))
	if err != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", appquest.RuleErrorMessage(err))
		return true
	}
	if h.Callbacks != nil {
		h.Callbacks.PushQuestAcceptedCallbacks(ctx, charID, questID, 0, qp, char, feeInfo)
	}
	return true
}
