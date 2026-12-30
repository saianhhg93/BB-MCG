package marriage

import (
	appmarriage "mcgame-server/internal/application/marriage"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	service     *appmarriage.Service
	rtmpServer  *rtmp.Server
	transporter func(charID int64, mapID, x, y int) bool
	enabled     func() bool
	logger      *zap.Logger
}

func NewHandler(service *appmarriage.Service, logger *zap.Logger) *Handler {
	return &Handler{
		service: service,
		logger:  logger,
	}
}

func (h *Handler) SetRTMPServer(s *rtmp.Server) {
	h.rtmpServer = s
}

func (h *Handler) SetTransporter(fn func(charID int64, mapID, x, y int) bool) {
	h.transporter = fn
}

func (h *Handler) SetSwitch(enabled func() bool) {
	h.enabled = enabled
}

func (h *Handler) whenOpen(next rtmp.HandlerFunc, closed interface{}) rtmp.HandlerFunc {
	return func(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
		if h.enabled == nil || h.enabled() {
			return next(ctx, args)
		}
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onMidNote", "Hệ thống kết hôn đang tạm đóng.")
		}
		return closed, nil
	}
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("initMarriage", h.InitMarriage)
	dispatcher.Register("marriageSeeking", h.whenOpen(h.MarriageSeeking, nil))
	dispatcher.Register("marriageRequest", h.whenOpen(h.MarriageRequest, nil))
	dispatcher.Register("marriageReqFeedback", h.whenOpen(h.MarriageReqFeedback, nil))
	dispatcher.Register("cancelMarriageSekInfo", h.CancelMarriageSekInfo)
	dispatcher.Register("getCoupleRank", h.GetCoupleRank)
	dispatcher.Register("bookWeddingHall", h.whenOpen(h.BookWeddingHall, nil))
	dispatcher.Register("cancelWeddingHall", h.CancelWeddingHall)
	dispatcher.Register("enterWeddingHall", h.EnterWeddingHall)
	dispatcher.Register("changeRing", h.ChangeRing)
	dispatcher.Register("proposalToSomeOne", h.whenOpen(h.ProposalToSomeOne, false))
	dispatcher.Register("getMyProposals", h.GetMyProposals)
	dispatcher.Register("getProposalsRank", h.GetProposalsRank)
}
