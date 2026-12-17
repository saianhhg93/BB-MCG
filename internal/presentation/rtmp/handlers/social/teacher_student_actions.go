// RTMP handlers for teacher-student & tutor workflow (acceptStudent, acceptTeacher, delTeacher, upTeacher, confirmTutor).
package social

import (
	"mcgame-server/internal/infrastructure/rtmp"
)

func (h *Handler) AcceptStudent(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	teacherID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	studentID, ok := socialInt64Arg(args[0])
	if !ok {
		return nil, nil
	}
	res, opErr := h.socialService.AcceptStudent(ctx.Context, teacherID, studentID)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onFindStudent", map[string]interface{}{"t": 1, "f": 6})
		}
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onMakeTS", map[string]interface{}{
			"t": 1,
			"i": res.StudentID,
			"n": res.StudentName,
			"l": res.StudentLv,
		})
	}
	if h.rtmpServer != nil {
		_ = h.rtmpServer.BroadcastToCharacter(res.StudentID, "onMakeTS", map[string]interface{}{
			"t": 2,
			"i": res.TeacherID,
			"n": res.TeacherName,
			"l": res.TeacherLv,
		})
	}
	return nil, nil
}

func (h *Handler) AcceptTeacher(ctx *rtmp.RPCContext, args []interface{}) (interface{}, error) {
	studentID, err := parseSessionCharacterID(ctx)
	if err != nil || len(args) < 1 {
		return nil, nil
	}
	teacherID, ok := socialInt64Arg(args[0])
	if !ok {
		return nil, nil
	}
	res, opErr := h.socialService.AcceptTeacher(ctx.Context, studentID, teacherID)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onFindTeacher", map[string]interface{}{"t": 2, "f": 6})
		}
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onMakeTS", map[string]interface{}{
			"t": 2,
			"i": res.TeacherID,
			"n": res.TeacherName,
			"l": res.TeacherLv,
		})
	}
	if h.rtmpServer != nil {
		_ = h.rtmpServer.BroadcastToCharacter(res.TeacherID, "onMakeTS", map[string]interface{}{
			"t": 1,
			"i": res.StudentID,
			"n": res.StudentName,
			"l": res.StudentLv,
		})
	}
	return nil, nil
}

func (h *Handler) DelTeacher(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	studentID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return nil, nil
	}
	res, opErr := h.socialService.DelTeacher(ctx.Context, studentID)
	if opErr != nil {
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onDelST", map[string]interface{}{
			"t": 2,
			"i": res.TeacherID,
			"n": res.TeacherName,
		})
	}
	if h.rtmpServer != nil {
		_ = h.rtmpServer.BroadcastToCharacter(res.TeacherID, "onDelST", map[string]interface{}{
			"t": 1,
			"i": res.StudentID,
			"n": res.StudentName,
		})
	}
	return nil, nil
}

func (h *Handler) UpTeacher(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	teacherID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return false, nil
	}
	newTL, newTP, opErr := h.socialService.UpTeacher(ctx.Context, teacherID)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Điểm sư phụ chưa đủ để thăng cấp.")
		}
		return false, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onUPP", map[string]interface{}{
			"tl": newTL,
			"tp": newTP,
		})
		_ = ctx.Connection.SendCallback("onSystemSay", "Thăng cấp sư đồ thành công!")
	}
	return true, nil
}

func (h *Handler) ConfirmTutor(ctx *rtmp.RPCContext, _ []interface{}) (interface{}, error) {
	recruitID, err := parseSessionCharacterID(ctx)
	if err != nil {
		return nil, nil
	}
	leaderID, leaderName, opErr := h.socialService.ConfirmTutor(ctx.Context, recruitID)
	if opErr != nil {
		if ctx.Connection != nil {
			_ = ctx.Connection.SendCallback("onSystemMidMsg", "Xác nhận tiến cử thất bại.")
		}
		return nil, nil
	}
	if ctx.Connection != nil {
		_ = ctx.Connection.SendCallback("onSystemMidMsg", "Xác nhận tiến cử tân thủ thành công!")
	}
	if h.rtmpServer != nil {
		_ = h.rtmpServer.BroadcastToCharacter(leaderID, "onSystemSay", "Tân thủ đã chấp nhận lời tiến cử của "+leaderName+".")
	}
	return nil, nil
}
