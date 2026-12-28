// Open-sourced by BaoLT

// Star instance RTMP handlers for Tinh Giới Thập Nhị Cung (12x12 zodiac PvE grid).
// Registers: getWarMap, clickWarMap, addWarMapTime.
package starinstance

import (
	"context"
	"errors"
	"strconv"

	appcombat "mcgame-server/internal/application/combat"
	appstar "mcgame-server/internal/application/star"
	appstarinstance "mcgame-server/internal/application/starinstance"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type BattleStarter interface {
	ResolveStageRoster(ctx context.Context, callerID int64, mapID int) (inGroup bool, isLeader bool, isAFK bool, chars []*domainchar.Character, err error)
	StartStarBattle(ctx context.Context, roster []int64, channelID int, enemies []appcombat.NPCTemplateData, playerInFront bool, sid, level int) (*combatdomain.Battle, error)
	StageCharacterConn(charID int64) *rtmp.Connection
}

type Handler struct {
	service     *appstarinstance.Service
	starService *appstar.Service
	battles     BattleStarter
	gameData    *gamedata.Manager
	charRepo    domainchar.Repository
	logger      *zap.Logger
}

func NewHandler(service *appstarinstance.Service, starService *appstar.Service, charRepo domainchar.Repository, logger *zap.Logger) *Handler {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &Handler{
		service:     service,
		starService: starService,
		charRepo:    charRepo,
		logger:      logger,
	}
}

func (h *Handler) SetBattles(battles BattleStarter, gd *gamedata.Manager) {
	h.battles = battles
	h.gameData = gd
}

func (h *Handler) RegisterHandlers(d *rtmp.RPCDispatcher) {
	d.Register("getWarMap", h.GetWarMap)
	d.Register("clickWarMap", h.ClickWarMap)
	d.Register("addWarMapTime", h.AddWarMapTime)
}

func parseIntArg(value any) (int, error) {
	switch typed := value.(type) {
	case float64:
		return int(typed), nil
	case int:
		return typed, nil
	case int64:
		return int(typed), nil
	case string:
		return strconv.Atoi(typed)
	}
	return 0, errors.New("unsupported argument type")
}

func characterIDFromCtx(ctx *rtmp.RPCContext) (int64, bool) {
	if ctx == nil || ctx.CharacterID == "" {
		return 0, false
	}
	id, err := strconv.ParseInt(ctx.CharacterID, 10, 64)
	if err != nil {
		return 0, false
	}
	return id, true
}
