// Admin medal management actions: get_medals, add_medal, remove_medal routed through medal.Service
// so admin writes share the same per-character lock and engrave rules as live gameplay.
package adminhttp

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"go.uber.org/zap"

	appmedal "mcgame-server/internal/application/medal"
	"mcgame-server/internal/domain/character"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type addMedalPayload struct {
	MedalID int `json:"medalId"`
	Count   int `json:"count"`
}

type removeMedalPayload struct {
	Slot    int `json:"slot"`
	MedalID int `json:"medalId"`
	Count   int `json:"count"`
}

func (s *Server) executeGetMedals(w http.ResponseWriter, ctx context.Context, char *character.Character) {
	if !s.storeReady(w, s.medalManager != nil, "medal manager") {
		return
	}
	snapshot, err := s.medalManager.GetAdminSnapshot(ctx, char.ID)
	if err != nil {
		s.logger.Error("admin get_medals failed", zap.Int64("character_id", char.ID), zap.Error(err))
		s.writeJSON(w, http.StatusInternalServerError, adminErrorResponse{OK: false, Message: "không thể tải danh sách Ấn Chương"})
		return
	}
	s.writeJSON(w, http.StatusOK, adminActionResponse{
		OK:       true,
		Action:   "get_medals",
		TargetID: char.ID,
		Data:     snapshot,
	})
}

func (s *Server) executeAddMedal(w http.ResponseWriter, ctx context.Context, char *character.Character, raw json.RawMessage) {
	if !s.storeReady(w, s.medalManager != nil, "medal manager") {
		return
	}
	var payload addMedalPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "invalid add_medal payload"})
		return
	}
	if payload.MedalID <= 0 {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "medalId phải lớn hơn 0"})
		return
	}
	if payload.Count < appmedal.AdminMinMedalCount || payload.Count > appmedal.AdminMaxMedalCount {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "số lượng phải từ 1 đến 999"})
		return
	}

	slot, total, err := s.medalManager.AdminAddMedal(ctx, char.ID, payload.MedalID, payload.Count)
	if err != nil {
		status := http.StatusInternalServerError
		msg := "không thể thêm Ấn Chương"
		switch {
		case errors.Is(err, appmedal.ErrUnknownMedal), errors.Is(err, appmedal.ErrInvalidArgs), errors.Is(err, appmedal.ErrBagFull):
			status = http.StatusBadRequest
			msg = err.Error()
		}
		s.logger.Warn("admin add_medal failed", zap.Int64("character_id", char.ID), zap.Int("medal_id", payload.MedalID), zap.Error(err))
		s.writeJSON(w, status, adminErrorResponse{OK: false, Message: msg})
		return
	}

	deliveryMode := "database_only"
	statusMessage := "đã lưu, áp dụng khi đăng nhập"
	if conn := s.getConnection(char.ID); conn != nil {
		deliveryMode = "live_session"
		statusMessage = "đã đồng bộ tới người chơi đang online"
		_ = conn.SendCallback("updateMedalInBag", map[string]interface{}{
			"i": slot,
			"t": payload.MedalID,
			"n": total,
		})
	}

	s.writeJSON(w, http.StatusOK, adminActionResponse{
		OK:            true,
		Action:        "add_medal",
		TargetID:      char.ID,
		DeliveryMode:  deliveryMode,
		StatusMessage: statusMessage,
		Data: map[string]interface{}{
			"slot":    slot,
			"medalId": payload.MedalID,
			"count":   payload.Count,
			"total":   total,
		},
	})
}

func (s *Server) executeRemoveMedal(w http.ResponseWriter, ctx context.Context, char *character.Character, raw json.RawMessage) {
	if !s.storeReady(w, s.medalManager != nil, "medal manager") {
		return
	}
	var payload removeMedalPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "invalid remove_medal payload"})
		return
	}
	if payload.Slot <= 0 || payload.MedalID <= 0 {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "slot và medalId phải lớn hơn 0"})
		return
	}
	if payload.Count < appmedal.AdminMinMedalCount {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "số lượng phải lớn hơn hoặc bằng 1"})
		return
	}

	res, err := s.medalManager.AdminRemoveMedal(ctx, char.ID, payload.Slot, payload.MedalID, payload.Count)
	if err != nil {
		status := http.StatusInternalServerError
		msg := "không thể xóa Ấn Chương"
		switch {
		case errors.Is(err, appmedal.ErrSlotChanged):
			status = http.StatusConflict
			msg = "Ô Ấn Chương đã thay đổi, vui lòng tải lại"
		case errors.Is(err, appmedal.ErrInvalidArgs):
			status = http.StatusBadRequest
			msg = err.Error()
		}
		s.logger.Warn("admin remove_medal failed", zap.Int64("character_id", char.ID), zap.Int("slot", payload.Slot), zap.Error(err))
		s.writeJSON(w, status, adminErrorResponse{OK: false, Message: msg})
		return
	}

	deliveryMode := "database_only"
	statusMessage := "đã lưu, áp dụng khi đăng nhập"
	if conn := s.getConnection(char.ID); conn != nil {
		deliveryMode = "live_session"
		statusMessage = "đã đồng bộ tới người chơi đang online"
		if res.Move != nil {
			_ = conn.SendCallback("onMoveMedal", adminMoveMedalWire(res.Move))
		}
		if res.WasEquipped {
			if s.statRefresher != nil {
				freshChar := char
				if s.characterProvider != nil {
					if loaded, loadErr := s.characterProvider.FindByID(ctx, char.ID); loadErr == nil && loaded != nil {
						freshChar = loaded
					}
				}
				s.statRefresher.ApplyCharacterElementState(ctx, freshChar)
				s.statRefresher.ApplyCharacterMakerSetState(ctx, freshChar)
				bonuses := s.statRefresher.AggregateEquipmentStats(ctx, freshChar.ID)
				_ = conn.SendCallback("onInitViewProp", character.BuildViewPropertiesWithEquipment(freshChar, bonuses))
				_ = conn.SendCallback("onUPP", character.BuildStatRefreshUPPPayloadWithEquipment(freshChar, bonuses))
			}
			if res.Move != nil && res.Move.PetChanged {
				rtmputils.RefreshActivePetProp(ctx, conn, s.activePetReader, char.ID)
			}
		}
	}

	s.writeJSON(w, http.StatusOK, adminActionResponse{
		OK:            true,
		Action:        "remove_medal",
		TargetID:      char.ID,
		DeliveryMode:  deliveryMode,
		StatusMessage: statusMessage,
		Data:          res,
	})
}

func adminMoveMedalWire(res *appmedal.MoveResult) map[string]interface{} {
	payload := map[string]interface{}{
		"type":       res.Type,
		"joinTid":    res.JoinTid,
		"petJoinTid": res.PetJoinTid,
		"pa":         adminEntriesToWire(res.ChangedPA),
		"ba":         adminEntriesToWire(res.ChangedBA),
	}
	if res.HasDel {
		payload["del"] = res.Del
	}
	return payload
}

func adminEntriesToWire(entries map[int]appmedal.BagEntry) map[string]interface{} {
	out := make(map[string]interface{}, len(entries))
	for slot, entry := range entries {
		if entry.T <= 0 || entry.N <= 0 {
			continue
		}
		out[strconv.Itoa(slot)] = map[string]interface{}{
			"i": entry.I,
			"t": entry.T,
			"n": entry.N,
		}
	}
	return out
}
