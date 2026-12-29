// Viễn Chinh Vô Ưu panels (activity 34, crossContention* in the client). Every push below has the shape the Flash and H5 panels read.
package expedition

import (
	"context"
	"strconv"
	"sync"

	appcombat "mcgame-server/internal/application/combat"
	appexpedition "mcgame-server/internal/application/expedition"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/expedition"
	domaingroup "mcgame-server/internal/domain/group"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

const (
	noteFailed = "Không thể xử lý yêu cầu, vui lòng thử lại."

	textFirstFailed = 88
	textFirstNone   = 95
	textScoreFailed = 102
	textScoreNone   = 103
	textTimeFailed  = 128
	textTimeNone    = 129
	textGiveUpFail  = 138
	textNotHolder   = 142
)

type Battles interface {
	ResolveStageRoster(ctx context.Context, callerID int64, mapID int) (inGroup, isLeader, isAFK bool, chars []*domainchar.Character, err error)
	StartStageBattle(ctx context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, bossCtx *combatdomain.BossContext) (*combatdomain.Battle, error)
	IsCharacterInBattle(charID int64) bool
}

type Groups interface {
	GetGroupByMember(ctx context.Context, charID int64) (*domaingroup.Group, error)
}

type GameData interface {
	GetItem(id int) *models.ItemTemplateTemplate
	GetMap(id int) *models.MapTemplate
}

type LevelUps interface {
	EmitLevelUp(ctx context.Context, charID int64, oldLevel, newLevel int)
}

type Deps struct {
	War     *appexpedition.Service
	Chars   appexpedition.Characters
	Items   *appitem.Service
	Groups  Groups
	Battles Battles
	Data    GameData
	Levels  LevelUps
	Server  *rtmp.Server
	Logger  *zap.Logger
}

type Handler struct {
	Deps
	mu      sync.Mutex
	parcels map[int64][]func(conn *rtmp.Connection)
}

func NewHandler(deps Deps) *Handler {
	if deps.Logger == nil {
		deps.Logger = zap.NewNop()
	}
	return &Handler{Deps: deps, parcels: map[int64][]func(*rtmp.Connection){}}
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	d.Register("crossContentionFight", h.Fight)
	d.Register("crossContentionGiveUp", h.GiveUp)
	d.Register("minusMoneyForCrossContention", h.Buy)
	d.Register("crossContentionGetFirstOccupyAward", h.claim(appexpedition.KindFirst, textFirstNone, textFirstFailed))
	d.Register("crossContentionGetScoreAward", h.claim(appexpedition.KindScore, textScoreNone, textScoreFailed))
	d.Register("crossContentionGetTimeAward", h.claim(appexpedition.KindTime, textTimeNone, textTimeFailed))
	d.Register("crossContentionShowFirstOccupyAward", h.show("onShowFirstOccupyAward", firstAward))
	d.Register("crossContentionShowScoreAward", h.show("onShowScoreAward", scoreAward))
	d.Register("crossContentionShowTimeAward", h.show("onShowTimeAward", timeAward))
	d.Register("crossContentionLookBattleInfo", h.LookBattles)
	d.Register("crossContentionOpenPointPanel", h.OpenFort)
	d.Register("crossContentionOpenSinglePanel", h.OpenArea)
	d.Register("getCrossContentionFlag", h.Flag)
	d.Register("getCrossContentionMyState", h.Flag)
	d.Register("getCrossContentionSingleState", h.Area)
	d.Register("getCrossContentionTotalState", h.Overview)
	d.Register("getCrossContentionServerState", h.Overview)
}

func (h *Handler) conn(charID int64) *rtmp.Connection {
	return h.Server.GetConnectionByCharacterID(strconv.FormatInt(charID, 10))
}

func note(conn *rtmp.Connection, text string) {
	if conn != nil && text != "" {
		_ = conn.SendCallback("onSystemMidMsgOrNote", text)
	}
}

func reason(err error) string { return appitem.RefusalText(err, noteFailed) }

func caller(ctx *rtmp.RPCContext) int64 {
	if ctx == nil || ctx.Connection == nil {
		return 0
	}
	return ctx.Connection.GetCharacterID()
}

func number(args []interface{}, i int) (int, bool) {
	if i >= len(args) {
		return 0, false
	}
	switch v := args[i].(type) {
	case float64:
		return int(v), v == float64(int(v))
	case int:
		return v, true
	case string:
		n, err := strconv.Atoi(v)
		return n, err == nil
	}
	return 0, false
}

func truth(args []interface{}, i int) bool {
	if i >= len(args) {
		return false
	}
	v, _ := args[i].(bool)
	return v
}

func (h *Handler) Overview(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID := caller(ctx)
	if charID <= 0 {
		return nil, nil
	}
	war, err := h.War.War(ctx.Context)
	if err != nil {
		note(ctx.Connection, noteFailed)
		return nil, nil
	}
	attempts, err := h.War.AttemptsOf(ctx.Context, charID)
	if err != nil {
		note(ctx.Connection, noteFailed)
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onGetCrossContentionTotalState", overview(war, charID, war.Open(h.War.Now()), attempts))
	return nil, nil
}

func (h *Handler) Area(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if caller(ctx) <= 0 {
		return nil, nil
	}
	area, ok := number(args, 0)
	if !ok || !domain.ValidArea(area) {
		area = domain.EventAt(h.War.Now()).HomeArea()
	}
	h.sendArea(ctx.Context, ctx.Connection, area)
	return nil, nil
}

func (h *Handler) sendArea(ctx context.Context, conn *rtmp.Connection, area int) {
	war, err := h.War.War(ctx)
	if err != nil {
		note(conn, noteFailed)
		return
	}
	_ = conn.SendCallback("onGetCrossContentionSingleState", areaState(war, area))
}

func (h *Handler) Flag(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	h.sendFlag(ctx, "onCrossContentionOpenFightPanel")
	return nil, nil
}

func (h *Handler) sendFlag(ctx *rtmp.RPCContext, method string) {
	charID := caller(ctx)
	if charID <= 0 {
		return
	}
	attempts, err := h.War.AttemptsOf(ctx.Context, charID)
	if err != nil {
		note(ctx.Connection, noteFailed)
		return
	}
	_ = ctx.Connection.SendCallback(method, flag(attempts))
}

func (h *Handler) Buy(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID := caller(ctx)
	what, ok := number(args, 0)
	if charID <= 0 || !ok {
		return nil, nil
	}
	char, err := h.War.Buy(ctx.Context, charID, what, truth(args, 1))
	if err != nil {
		note(ctx.Connection, reason(err))
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	h.sendFlag(ctx, "onAddCrossContentionFlag")
	return nil, nil
}

func (h *Handler) GiveUp(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID := caller(ctx)
	area, okArea := number(args, 0)
	fort, okFort := number(args, 1)
	if charID <= 0 || !okArea || !okFort {
		return nil, nil
	}
	left, err := h.War.GiveUp(ctx.Context, charID, area, fort)
	reply := map[string]interface{}{"flag": left}
	if err != nil {
		reply["data"] = textGiveUpFail
	} else if !left {
		reply["data"] = textNotHolder
	}
	_ = ctx.Connection.SendCallback("onCrossContentionGiveUp", reply)
	return nil, nil
}

func (h *Handler) LookBattles(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if caller(ctx) <= 0 {
		return nil, nil
	}
	war, err := h.War.War(ctx.Context)
	if err != nil {
		note(ctx.Connection, noteFailed)
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onCrossContentionLookBattleInfo", battles(war))
	return nil, nil
}

func (h *Handler) OpenFort(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if fort, ok := number(args, 0); ok {
		h.tellGroup(ctx, "onCrossContentionOpenPointPanel", fort)
	}
	return nil, nil
}

func (h *Handler) OpenArea(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	h.tellGroup(ctx, "onCrossContentionOpenSinglePanel")
	return nil, nil
}

func (h *Handler) tellGroup(ctx *rtmp.RPCContext, method string, args ...interface{}) {
	charID := caller(ctx)
	if charID <= 0 {
		return
	}
	group, err := h.Groups.GetGroupByMember(ctx.Context, charID)
	if err != nil || group == nil {
		_ = ctx.Connection.SendCallback(method, args...)
		return
	}
	for _, m := range group.Members {
		if conn := h.conn(m.CharID); conn != nil {
			_ = conn.SendCallback(method, args...)
		}
	}
}
