package petarena

import (
	"context"

	apppetarena "mcgame-server/internal/application/petarena"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type DailyTaskRecorder interface {
	RecordTask(ctx context.Context, charID int64, taskID string, countDelta int) error
}

type PPVEReplayProvider interface {
	GetReplay(replayID string) (map[string]interface{}, []interface{}, bool)
}

type ConnectionFinder interface {
	GetConnectionByCharacterID(characterID string) *rtmp.Connection
}

type Handler struct {
	arenaService     *apppetarena.Service
	ppveReplay       PPVEReplayProvider
	dailyActRecorder DailyTaskRecorder
	connections      ConnectionFinder
	replays          replayQueue
	logger           *zap.Logger
}

func NewHandler(arenaService *apppetarena.Service, logger *zap.Logger) *Handler {
	return &Handler{arenaService: arenaService, logger: logger, replays: replayQueue{delay: replayRoundsDelay}}
}

func (h *Handler) SetPPVEReplayProvider(provider PPVEReplayProvider) {
	h.ppveReplay = provider
}

func (h *Handler) SetConnectionFinder(finder ConnectionFinder) {
	h.connections = finder
}

func (h *Handler) SetDailyActRecorder(r DailyTaskRecorder) {
	h.dailyActRecorder = r
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("getPetArenaData", h.GetPetArenaData)
	dispatcher.Register("getPetArenaActivityInfo", h.GetPetArenaActivityInfo)
	dispatcher.Register("getPetArenaDataActivity", h.GetPetArenaDataActivity)
	dispatcher.Register("getPetArenaRank", h.GetPetArenaRank)
	dispatcher.Register("getPetArenaRankActivity", h.GetPetArenaRankActivity)
	dispatcher.Register("getPetRankAward", h.GetPetRankAward)
	dispatcher.Register("getPetRankAwardActivity", h.GetPetRankAwardActivity)
	dispatcher.Register("getPetArenaSysMsg", h.GetPetArenaSysMsg)
	dispatcher.Register("getPetArenaSysMsgActivity", h.GetPetArenaSysMsgActivity)
	dispatcher.Register("getPetArenaConf", h.GetPetArenaConf)
	dispatcher.Register("getPetArenaConfActivity", h.GetPetArenaConfActivity)
	dispatcher.Register("getPetConf", h.GetPetConf)
	dispatcher.Register("petFightConf", h.PetFightConf)
	dispatcher.Register("petArenaFight", h.PetArenaFight)
	dispatcher.Register("petArenaFightActivity", h.PetArenaFightActivity)
	dispatcher.Register("petArenaTicket", h.PetArenaTicket)
	dispatcher.Register("petArenaTicketActivity", h.PetArenaTicketActivity)
	dispatcher.Register("petFightResultActivity", h.PetFightResultActivity)
	dispatcher.Register("addPetFightNum", h.AddPetFightNum)
	dispatcher.Register("addPetFightNumActivity", h.AddPetFightNumActivity)
	dispatcher.Register("clearArenaCD", h.ClearArenaCD)
	dispatcher.Register("clearArenaCDActivity", h.ClearArenaCDActivity)
	dispatcher.Register("replayPetFight", h.ReplayPetFight)
	dispatcher.Register("replayPetPVEFight", h.ReplayPetPVEFight)
	dispatcher.Register("getLastPetArenaRank", h.GetLastPetArenaRank)
	dispatcher.Register("getLastPetArenaRankActivity", h.GetLastPetArenaRankActivity)
	h.registerKing(dispatcher)
}
