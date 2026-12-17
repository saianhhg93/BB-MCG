// Open-sourced by BaoLT

// Social handler core: dependency wiring and registration.
package social

import (
	appsocial "mcgame-server/internal/application/social"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

type Handler struct {
	socialService *appsocial.Service
	groupSvc      appsocial.GroupLookup
	rtmpServer    *rtmp.Server
	logger        *zap.Logger
}

func NewHandler(socialService *appsocial.Service, logger *zap.Logger) *Handler {
	return &Handler{
		socialService: socialService,
		logger:        logger,
	}
}

func (h *Handler) SetRTMPServer(rtmpServer *rtmp.Server) {
	h.rtmpServer = rtmpServer
}

func (h *Handler) SetGroupService(groupSvc appsocial.GroupLookup) {
	h.groupSvc = groupSvc
}

func (h *Handler) RegisterHandlers(dispatcher *rtmp.RPCDispatcher) {
	dispatcher.Register("initViewImC", h.InitViewImC)
	dispatcher.Register("getFriendList", h.GetFriendList)
	dispatcher.Register("getBlackList", h.GetBlackList)
	dispatcher.Register("addRelationByName", h.AddRelationByName)
	dispatcher.Register("delRelationship", h.DelRelationship)
	dispatcher.Register("initTS", h.InitTS)
	dispatcher.Register("findTeacher", h.FindTeacher)
	dispatcher.Register("findStudent", h.FindStudent)
	dispatcher.Register("reportTS", h.ReportTS)
	dispatcher.Register("delST", h.DelST)
	dispatcher.Register("beginBrother", h.BeginBrother)
	dispatcher.Register("updateBrotherTitle", h.UpdateBrotherTitle)
	dispatcher.Register("acceptStudent", h.AcceptStudent)
	dispatcher.Register("acceptTeacher", h.AcceptTeacher)
	dispatcher.Register("delTeacher", h.DelTeacher)
	dispatcher.Register("upTeacher", h.UpTeacher)
	dispatcher.Register("confirmTutor", h.ConfirmTutor)
	dispatcher.Register("refuseToAddFriend", h.RefuseToAddFriend)
	dispatcher.Register("getFriendOnlList", h.GetFriendOnlList)
	dispatcher.Register("changeCard", h.ChangeCard)
	dispatcher.Register("quickInvite", h.QuickInvite)
	dispatcher.Register("sureInvite", h.SureInvite)
	dispatcher.Register("submitInviter", h.SubmitInviter)
	dispatcher.Register("sendGiftTo", h.SendGiftTo)
	dispatcher.Register("serchForGift", h.SerchForGift)
	dispatcher.Register("assassinate", h.Assassinate)
	dispatcher.Register("voteForShowTime", h.VoteForShowTime)
	dispatcher.Register("guwushiqiByDenfencer", h.GuwushiqiByDenfencer)
	dispatcher.Register("updateDefencerMobai", h.UpdateDefencerMobai)
}
