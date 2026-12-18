// PVP Room, ladder rank, CrossBattle rank, and replay RTMP handlers (13 RPCs).
package pk

import (
	"context"
	"strconv"

	apppk "mcgame-server/internal/application/pk"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type ReplayProvider func(ctx context.Context, battleID int64) (map[string]interface{}, error)

func (h *Handler) SetRoomService(s *apppk.RoomService) {
	h.roomService = s
}

func (h *Handler) SetReplayProvider(fn ReplayProvider) {
	h.replayFn = fn
}

func (h *Handler) SetSceneManager(sm *rtmp.SceneManager) {
	h.sceneManager = sm
}

func (h *Handler) broadcastRoomPeers(peers []int64, excludeCID int64, method string, args ...interface{}) {
	if h.rtmpServer == nil {
		return
	}
	for _, pid := range peers {
		if pid <= 0 || pid == excludeCID {
			continue
		}
		if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(pid, 10)); conn != nil {
			_ = conn.SendCallback(method, args...)
		}
	}
}

func (h *Handler) InitPVPRoom(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.roomService == nil {
		return map[string]interface{}{}, nil
	}
	return h.roomService.ListRoomsDTO(), nil
}

func (h *Handler) CheckPVPLine(_ *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	return h.roomService != nil, nil
}

func (h *Handler) CreatePVPRoom(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil {
		return nil, nil
	}
	dto, ok := h.roomService.CreateRoom(ctx.Context, ctx.Connection.GetCharacterID())
	if !ok {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Cần cấp độ 50 trở lên để tạo phòng PVP 3v3.")
		return nil, nil
	}
	return dto, nil
}

func (h *Handler) LeavePVPRoom(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	roomID, updatedDTO, peers, _ := h.roomService.LeaveGroup(charID)
	if roomID > 0 {
		h.broadcastRoomPeers(peers, charID, "onDelGroupMember", map[string]interface{}{
			"index": roomID,
			"cid":   charID,
			"obj":   updatedDTO,
		})
	}
	h.roomService.MoveOutArena(ctx.Context, charID)
	_ = ctx.Connection.SendCallback("closePVPShadePanel")
	rtmputils.TransportToScene(ctx, h.transporter, h.sceneManager, charID, apppk.PVPReturnMapID, apppk.PVPReturnX, apppk.PVPReturnY)
	return nil, nil
}

func (h *Handler) LeftPVPGroup(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil {
		return map[string]interface{}{}, nil
	}
	charID := ctx.Connection.GetCharacterID()
	roomID, updatedDTO, peers, allRooms := h.roomService.LeaveGroup(charID)
	if roomID > 0 {
		h.broadcastRoomPeers(peers, charID, "onDelGroupMember", map[string]interface{}{
			"index": roomID,
			"cid":   charID,
			"obj":   updatedDTO,
		})
	}
	return allRooms, nil
}

func (h *Handler) AddPVPGroup(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil || len(args) < 1 {
		return nil, nil
	}
	roomID, ok := parsePKIntArg(args[0])
	if !ok || roomID <= 0 {
		return nil, nil
	}
	pass := ""
	if len(args) >= 3 {
		pass = parsePKPassArg(args[2])
	}
	charID := ctx.Connection.GetCharacterID()
	dto, peers, joined := h.roomService.JoinRoom(ctx.Context, charID, roomID, pass)
	if !joined {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không thể vào phòng PVP (sai mật khẩu hoặc phòng đầy).")
		return nil, nil
	}
	h.broadcastRoomPeers(peers, charID, "onAddRoomMember", dto)
	return dto, nil
}

func (h *Handler) PVPKickByLeader(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil || len(args) < 1 {
		return nil, nil
	}
	targetID, ok := parsePKInt64Arg(args[0])
	if !ok || targetID <= 0 {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	roomID, updatedDTO, peers, allRooms, kicked := h.roomService.KickMember(charID, targetID)
	if !kicked {
		return nil, nil
	}
	if h.rtmpServer != nil {
		if targetConn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(targetID, 10)); targetConn != nil {
			_ = targetConn.SendCallback("onPVPKickByLeader", allRooms)
		}
	}
	h.broadcastRoomPeers(peers, targetID, "onDelGroupMember", map[string]interface{}{
		"index": roomID,
		"cid":   targetID,
		"obj":   updatedDTO,
	})
	return nil, nil
}

func (h *Handler) broadcastPVPQueuePeers(peers []int64, isLeader bool, seatIdx int, charID int64, readyState bool, qState int) {
	if h.rtmpServer == nil {
		return
	}
	for _, pid := range peers {
		if pid <= 0 {
			continue
		}
		conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(pid, 10))
		if conn == nil {
			continue
		}
		if !conn.IsWebSocket() {
			flashState := qState
			if !isLeader {
				flashState = 1
			}
			_ = conn.SendCallback("onPushPVPQueue", flashState)
			continue
		}
		var payload map[string]interface{}
		if isLeader {
			payload = map[string]interface{}{"type": 2, "state": qState}
		} else {
			payload = map[string]interface{}{"type": 1, "index": seatIdx, "cid": charID, "state": readyState}
		}
		_ = conn.SendCallback("onPushPVPQueue", payload)
	}
}

func (h *Handler) ReadyOrStartPVP(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil {
		return nil, nil
	}
	charID := ctx.Connection.GetCharacterID()
	isLeader, seatIdx, readyState, qState, peers, ok := h.roomService.ToggleReadyOrStart(ctx.Context, charID)
	if !ok {
		return nil, nil
	}
	h.broadcastPVPQueuePeers(peers, isLeader, seatIdx, charID, readyState, qState)
	if !isLeader || qState != 2 {
		return nil, nil
	}
	teamA, teamB, matched := h.roomService.MatchQueuedRooms()
	if !matched || h.combatService == nil || h.rtmpServer == nil {
		return nil, nil
	}
	channelID := ctx.Connection.GetChannelID()
	battle, err := h.combatService.StartTeamPVPBattle(ctx.Context, teamA, teamB, apppk.PVPArenaMapID, channelID)
	if err != nil || battle == nil {
		h.roomService.RollbackMatchRooms(append(append([]int64(nil), teamA...), teamB...))
		return nil, nil
	}
	h.roomService.RegisterTeamMatch(battle.ID)
	cList := battle.ToDTO()["cList"]
	for _, cid := range teamA {
		if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(cid, 10)); conn != nil {
			h.dispatchPVPBattleStart(conn, battle, cList, cid, false)
		}
	}
	for _, cid := range teamB {
		if conn := h.rtmpServer.GetConnectionByCharacterID(strconv.FormatInt(cid, 10)); conn != nil {
			h.dispatchPVPBattleStart(conn, battle, cList, cid, true)
		}
	}
	return nil, nil
}

func (h *Handler) QuickEnterRoom(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil || len(args) < 1 {
		return nil, nil
	}
	roomID, ok := parsePKIntArg(args[0])
	if !ok || roomID <= 0 {
		return nil, nil
	}
	pass := ""
	if len(args) >= 2 {
		pass = parsePKPassArg(args[1])
	}
	charID := ctx.Connection.GetCharacterID()
	dto, peers, joined := h.roomService.JoinRoom(ctx.Context, charID, roomID, pass)
	if !joined {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Phòng PVP không tồn tại hoặc sai mật khẩu.")
		return nil, nil
	}
	_ = ctx.Connection.SendCallback("onEnterPVPRoom", dto)
	h.broadcastRoomPeers(peers, charID, "onAddRoomMember", dto)
	return nil, nil
}

func (h *Handler) UpdatePVPGroupLimit(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil || len(args) < 2 {
		return nil, nil
	}
	minLv, ok1 := parsePKIntArg(args[0])
	maxLv, ok2 := parsePKIntArg(args[1])
	if !ok1 || !ok2 {
		return nil, nil
	}
	roomID, peers, ok := h.roomService.UpdateLimit(ctx.Connection.GetCharacterID(), minLv, maxLv)
	if ok {
		h.broadcastRoomPeers(peers, 0, "onUpdatePVPRoom", map[string]interface{}{
			"type":   "level",
			"roomId": roomID,
			"lev":    map[string]interface{}{"min": minLv, "max": maxLv},
		})
	}
	return nil, nil
}

func (h *Handler) UpdatePVPGroupPass(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || h.roomService == nil || len(args) < 1 {
		return nil, nil
	}
	pass := parsePKPassArg(args[0])
	roomID, peers, ok := h.roomService.UpdatePass(ctx.Connection.GetCharacterID(), pass)
	if ok {
		h.broadcastRoomPeers(peers, 0, "onUpdatePVPRoom", map[string]interface{}{
			"type":   "pass",
			"roomId": roomID,
			"pass":   pass,
		})
	}
	return nil, nil
}

func (h *Handler) GetLastPVPRank(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	if h.roomService == nil {
		return map[string]interface{}{}, nil
	}
	return h.roomService.ListLastPVPRank(ctx.Context), nil
}

func (h *Handler) GetCrossBattleRank(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if h.roomService == nil {
		return map[string]interface{}{}, nil
	}
	filter := ""
	if len(args) > 0 {
		if s, ok := args[0].(string); ok {
			filter = s
		}
	}
	return h.roomService.ListCrossBattleRank(ctx.Context, filter), nil
}

func (h *Handler) ApplyReplayInfoByBid(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	if ctx == nil || ctx.Connection == nil || len(args) < 1 {
		return false, nil
	}
	bid, ok := parsePKInt64Arg(args[0])
	if !ok || bid <= 0 || h.replayFn == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Bản ghi trận đấu không tồn tại hoặc đã hết hạn.")
		return false, nil
	}
	replay, err := h.replayFn(ctx.Context, bid)
	if err != nil || replay == nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Không tìm thấy replay trận đấu.")
		return false, nil
	}
	_ = ctx.Connection.SendCallback("onBattleReplay", replay)
	if rounds, ok := replay["rounds"].([]interface{}); ok {
		_ = ctx.Connection.SendCallback("onBattlePlayList", rounds)
	}
	_ = ctx.Connection.SendCallback("onWatchEnd")
	return true, nil
}

func parsePKIntArg(raw interface{}) (int, bool) {
	n, ok := parsePKInt64Arg(raw)
	return int(n), ok
}

func parsePKInt64Arg(raw interface{}) (int64, bool) {
	switch v := raw.(type) {
	case int:
		return int64(v), true
	case int32:
		return int64(v), true
	case int64:
		return v, true
	case float64:
		return int64(v), true
	case string:
		n, err := strconv.ParseInt(v, 10, 64)
		return n, err == nil
	default:
		return 0, false
	}
}

func parsePKPassArg(raw interface{}) string {
	switch v := raw.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case float64:
		return strconv.FormatInt(int64(v), 10)
	default:
		return ""
	}
}
