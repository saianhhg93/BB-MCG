// Open-sourced by BaoLT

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

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("initMarriage", h.InitMarriage)
	dispatcher.Register("marriageSeeking", h.MarriageSeeking)
	dispatcher.Register("marriageRequest", h.MarriageRequest)
	dispatcher.Register("marriageReqFeedback", h.MarriageReqFeedback)
	dispatcher.Register("cancelMarriageSekInfo", h.CancelMarriageSekInfo)
	dispatcher.Register("getCoupleRank", h.GetCoupleRank)
	dispatcher.Register("bookWeddingHall", h.BookWeddingHall)
	dispatcher.Register("cancelWeddingHall", h.CancelWeddingHall)
	dispatcher.Register("enterWeddingHall", h.EnterWeddingHall)
	dispatcher.Register("changeRing", h.ChangeRing)
	dispatcher.Register("proposalToSomeOne", h.ProposalToSomeOne)
	dispatcher.Register("getMyProposals", h.GetMyProposals)
	dispatcher.Register("getProposalsRank", h.GetProposalsRank)
}
