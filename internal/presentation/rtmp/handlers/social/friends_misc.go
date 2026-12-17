// RTMP handlers for friend refusals/online list, card game, PVP quick invites, inviters, groupon gifts, showtime votes, and defender morale/mobai.
package social

import (
	"fmt"

	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) RefuseToAddFriend(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	payload, ok := args[0].(map[string]interface{})
	if !ok || payload == nil {
		return nil, nil
	}
	targetID, okID := socialInt64Arg(payload["targetId"])
	selfName, _ := payload["selfName"].(string)
	if !okID || targetID <= 0 {
		return nil, nil
	}
	if selfName == "" {
		selfName, _ = h.socialService.GetCharacterName(ctx.Context, charID)
	}
	if h.rtmpServer != nil {
		_ = h.rtmpServer.BroadcastToCharacter(targetID, "onRefusedToAddFriend", map[string]interface{}{
			"id":   charID,
			"name": selfName,
		})
	}
	return nil, nil
}

func (h *Handler) GetFriendOnlList(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return nil, nil
	}
	list, opErr := h.socialService.GetOnlineFriendList(ctx.Context, charID)
	if opErr != nil {
		list = []map[string]interface{}{}
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onGetFriendOnlList", list)
		_ = ctx.Connection.SendCallback("onGetOnlFriend", list)
	}
	return nil, nil
}

func (h *Handler) ChangeCard(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return map[string]interface{}{"changeTime": 0}, nil
	}
	var flags [5]bool
	for i := 0; i < 5 && i < len(args); i++ {
		flags[i] = socialBoolArg(args[i])
	}
	res, char, opErr := h.socialService.ChangeCard(ctx.Context, charID, flags)
	if opErr != nil {
		return map[string]interface{}{"changeTime": 0}, nil
	}
	if char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
	}
	return res, nil
}

func (h *Handler) QuickInvite(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return nil, nil
	}
	leaderName, _ := h.socialService.GetCharacterName(ctx.Context, charID)
	payload := map[string]interface{}{
		"cid":   charID,
		"index": 1,
		"name":  leaderName,
	}
	if h.rtmpServer != nil {
		for _, idStr := range h.rtmpServer.GetOnlineCharacterIDs() {
			if targetID, ok := socialInt64Arg(idStr); ok && targetID > 0 && targetID != charID {
				_ = h.rtmpServer.BroadcastToCharacter(targetID, "inviteByLeader", payload)
			}
		}
	}
	return nil, nil
}

func (h *Handler) SureInvite(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 3 {
		return nil, nil
	}
	leaderID, ok := socialInt64Arg(args[0])
	acceptFlag, okFlag := socialIntArg(args[2])
	if !ok || !okFlag || leaderID <= 0 {
		return nil, nil
	}
	if acceptFlag == -1 || acceptFlag == 0 {
		if h.rtmpServer != nil {
			_ = h.rtmpServer.BroadcastToCharacter(leaderID, "onInviteResult", nil)
		}
		return nil, nil
	}
	if h.groupSvc != nil {
		_, _ = h.groupSvc.Join(ctx.Context, leaderID, charID)
	}
	return nil, nil
}

func (h *Handler) SubmitInviter(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return nil, nil
	}
	serverID := 1
	inviterName := ""
	if len(args) >= 1 {
		if sID, ok := socialIntArg(args[0]); ok {
			serverID = sID
		}
	}
	if len(args) >= 2 {
		inviterName, _ = args[1].(string)
	}
	code, _ := h.socialService.SubmitInviter(ctx.Context, charID, serverID, inviterName)
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSubmitInviter", code)
	}
	return nil, nil
}

func (h *Handler) SendGiftTo(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	targetName, _ := args[0].(string)
	itemIDStr := fmt.Sprintf("%v", args[1])
	_, msg, _ := h.socialService.SendGiftTo(ctx.Context, charID, targetName, itemIDStr)
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("grouponAlert", msg)
	}
	return nil, nil
}

func (h *Handler) SerchForGift(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return false, nil
	}
	found, opErr := h.socialService.SearchForGift(ctx.Context, charID)
	if opErr != nil {
		return false, nil
	}
	return found, nil
}

func (h *Handler) Assassinate(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	targetID, ok := socialInt64Arg(args[0])
	if !ok || targetID <= 0 || targetID == charID {
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Đã phát động truy sát mục tiêu!")
	}
	return nil, nil
}

func (h *Handler) VoteForShowTime(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 3 {
		return nil, nil
	}
	candidateID, ok1 := socialInt64Arg(args[0])
	count, ok2 := socialIntArg(args[1])
	itemTID, ok3 := socialIntArg(args[2])
	if !ok1 || !ok2 || !ok3 {
		return nil, nil
	}
	entries, ok, opErr := h.socialService.VoteForShowTime(ctx.Context, charID, candidateID, count, itemTID)
	if opErr != nil || !ok {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onGetShowTimeData", map[string]interface{}{}, false)
		}
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onGetShowTimeData", entries, true)
	}
	return nil, nil
}

func (h *Handler) GuwushiqiByDenfencer(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return nil, nil
	}
	param := 0
	if len(args) >= 2 {
		param, _ = socialIntArg(args[1])
	}
	char, opErr := h.socialService.GuwushiqiByDefencer(ctx.Context, charID, param)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Vàng không đủ để cổ vũ sĩ khí (cần 10 vàng).")
		}
		return nil, nil
	}
	if char != nil && ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{"gold": char.Gold})
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cổ vũ sĩ khí thành công!")
	}
	return nil, nil
}

func (h *Handler) UpdateDefencerMobai(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	charID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 2 {
		return nil, nil
	}
	count, ok1 := socialIntArg(args[0])
	defencerID, ok2 := socialInt64Arg(args[1])
	if !ok1 || !ok2 {
		return nil, nil
	}
	if opErr := h.socialService.UpdateDefencerMobai(ctx.Context, charID, count, defencerID); opErr != nil {
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Mặc bái thành công!")
	}
	return nil, nil
}
