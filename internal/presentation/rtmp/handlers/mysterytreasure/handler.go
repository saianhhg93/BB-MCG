// Package mysterytreasure handles the Mystery Treasure (Mật Bảo) panel RPCs.
// Inbound (reply via _result Responder):
//   - onGetMysBookData        [] -> per-kind learned-book map {kind:{...}}
//   - onGetMysMakeData        [] -> {learnedRec, skiLvl, skiPt}
//   - onGetMysBagData         [] -> {slot:{mid,num}} from feature state
//   - onGetChipBagData        [] -> {slot:{chipId,num}} delegates to rune service
//   - getMysTreBuffByKind     [kind] -> {idx:{propVal,t}}
//   - getMysTreBuffSimpleData [] -> flat stat-totals object
//
// Inbound (write-paths, reply via _result Responder):
//   - onGetMysAddTimes      [] -> {n, t:"month0idx|day"} (addTimes purchase preview state)
//   - addLimitMakeTimes     [] -> {n, t} buy a daily craft slot (charge gold, recompute cap)
//   - onGetMakeLimitTimes   [] -> {n, t} remaining daily make cap from real state
//
// Inbound (push-based, null responder, returns _result [undefined]):
//   - mysTreObjResolve [mysItemDic] -> pushes updateRuneChipBag+onAddMoney×2+updateMysTreBag
//   - makeMysTre [recipeId, slotMap{1-6:{idx}}, stackMap{1-6:num}] -> craft (no push; client
//     re-fetches via onGetMysBagData/onGetMysBookData/onGetMakeLimitTimes)
//
// Outbound helper (shared encoder):
//   - updateMysTreBag(bagMap) pushes {slot:{mid,num}} to client
//
// NOTE: onGetMakeLimitTimes is now served here (reads real makeLimitTimes from state); the
// legacy craft-package registration must be removed by main.go so this handler is authoritative.
package mysterytreasure

import (
	"context"

	appmystre "mcgame-server/internal/application/mysterytreasure"
	apprune "mcgame-server/internal/application/rune"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"

	"go.uber.org/zap"
)

type characterAccessor interface {
	GetByID(ctx context.Context, characterID int64) (*domainchar.Character, error)
	Save(ctx context.Context, char *domainchar.Character) error
}

type characterLocker interface {
	LockCharacter(charID int64) func()
}

type Handler struct {
	logger      *zap.Logger
	mysService  *appmystre.Service
	runeService *apprune.Service
	chars       characterAccessor
	charLocker  characterLocker
	itemService rtmputils.StatRefreshService
	gameData    *gamedata.Manager
}

func NewHandler(mysService *appmystre.Service, runeService *apprune.Service, logger *zap.Logger) *Handler {
	return &Handler{
		logger:      logger,
		mysService:  mysService,
		runeService: runeService,
	}
}

func (h *Handler) SetCharacterService(svc characterAccessor) {
	h.chars = svc
}

func (h *Handler) SetItemService(svc rtmputils.StatRefreshService) {
	h.itemService = svc
	if l, ok := svc.(characterLocker); ok {
		h.charLocker = l
	}
}

func (h *Handler) SetCharacterLocker(locker characterLocker) {
	h.charLocker = locker
}

func (h *Handler) pushStatRefresh(ctx *rtmp.RPCContext, charID int64) {
	if h == nil || ctx == nil || ctx.Connection == nil || h.itemService == nil || h.chars == nil {
		return
	}
	char, err := h.chars.GetByID(ctx.Context, charID)
	if err != nil || char == nil {
		return
	}
	rtmputils.SendStatRefreshUPP(ctx, h.itemService, char)
	rtmputils.SendInitViewProp(ctx, h.itemService, char)
}

func (h *Handler) SetGameDataManager(mgr *gamedata.Manager) {
	h.gameData = mgr
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("onGetMysBookData", h.GetMysBookData)
	dispatcher.Register("onGetMysMakeData", h.GetMysMakeData)
	dispatcher.Register("onGetMysBagData", h.GetMysBagData)
	dispatcher.Register("onGetChipBagData", h.GetChipBagData)
	dispatcher.Register("getMysTreBuffByKind", h.GetMysTreBuffByKind)
	dispatcher.Register("getMysTreBuffSimpleData", h.GetMysTreBuffSimpleData)
	dispatcher.Register("mysTreObjResolve", h.ObjResolve)
	dispatcher.Register("onGetMysAddTimes", h.GetMysAddTimes)
	dispatcher.Register("addLimitMakeTimes", h.AddLimitMakeTimes)
	dispatcher.Register("makeMysTre", h.MakeMysTre)
	dispatcher.Register("onGetMakeLimitTimes", h.GetMakeLimitTimes)
}
