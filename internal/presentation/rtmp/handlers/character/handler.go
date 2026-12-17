// Open-sourced by BaoLT

package character

import (
	"encoding/json"

	appchar "mcgame-server/internal/application/character"
	appevents "mcgame-server/internal/application/events"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainauth "mcgame-server/internal/domain/auth"
	domainchar "mcgame-server/internal/domain/character"
	domainfeature "mcgame-server/internal/domain/statfeature"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type Handler struct {
	charService  *appchar.Service
	charRepo     domainchar.Repository
	itemService  *appitem.Service
	petService   *apppet.Service
	accountRepo  domainauth.AccountRepository
	featureRepo  domainfeature.Repository
	sceneManager *rtmp.SceneManager
	rtmpServer   *rtmp.Server
	eventBus     *appevents.Bus
	reportFn     func(charID int64, kind string, payload json.RawMessage)
	logger       *zap.Logger
}

func NewHandler(charService *appchar.Service, logger *zap.Logger) *Handler {
	return &Handler{
		charService: charService,
		logger:      logger,
	}
}

func (h *Handler) SetAccountRepository(accountRepo domainauth.AccountRepository) {
	h.accountRepo = accountRepo
}

func (h *Handler) SetItemService(itemService *appitem.Service) {
	h.itemService = itemService
}

func (h *Handler) SetEventBus(bus *appevents.Bus) {
	h.eventBus = bus
}

func (h *Handler) sendExpCallbacksWithEquipment(ctx *rtmp.RPCContext, char *domainchar.Character, expGained int64, leveledUp bool) {
	if h.itemService != nil {
		h.itemService.ApplyCharacterElementState(ctx.Context, char)
		h.itemService.ApplyCharacterMakerSetState(ctx.Context, char)
		bonuses := h.itemService.AggregateEquipmentStats(ctx.Context, char.ID)
		rtmputils.SendExpAndLevelUpCallbacksWithEquipment(ctx.Connection, char, expGained, leveledUp, &bonuses)
	} else {
		rtmputils.SendExpAndLevelUpCallbacks(ctx.Connection, char, expGained, leveledUp)
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("lvUp", h.LvUp)
	dispatcher.Register("getFinalPraDef", h.GetFinalPraDef)
	dispatcher.Register("finalPraMagDef", h.FinalPraMagDef)
	dispatcher.Register("getCharDetailData", h.GetCharDetailData)
	dispatcher.Register("changeProperty", h.ChangeProperty)
	dispatcher.Register("changeNameFree", h.ChangeNameFree)
	dispatcher.Register("changeColor", h.ChangeColor)
	dispatcher.Register("npcScriptSend", h.NpcScriptSend)
	dispatcher.Register("verifyAuthentication", h.VerifyAuthentication)
	dispatcher.Register("submitAddict", h.SubmitAddict)
	dispatcher.Register("onlineReport", h.OnlineReport)
}
