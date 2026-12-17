// Admin quick-grant actions: grant_pet and grant_title with live RTMP callbacks.
package adminhttp

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"go.uber.org/zap"

	"mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	rtmputils "mcgame-server/internal/presentation/rtmp/utils"
)

type grantPetPayload struct {
	CreatureID int     `json:"creatureId"`
	Quality    float64 `json:"quality,omitempty"`
	Count      int     `json:"count,omitempty"`
}

type grantTitlePayload struct {
	TitleID int `json:"titleId"`
}

func (s *Server) executeGrantPet(w http.ResponseWriter, ctx context.Context, char *character.Character, raw json.RawMessage) {
	if !s.storeReady(w, s.petGranter != nil, "pet granter") {
		return
	}

	var payload grantPetPayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "invalid grant_pet payload"})
		return
	}
	if payload.CreatureID <= 0 {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "creatureId must be greater than 0"})
		return
	}
	if payload.Quality < 0 || payload.Quality > 20 {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "quality must be between 0 and 20"})
		return
	}

	count := payload.Count
	if count <= 0 {
		count = 1
	}
	if count > 10 {
		count = 10
	}

	templateIDs := make([]int, count)
	for i := range templateIDs {
		templateIDs[i] = payload.CreatureID
	}

	pets, err := s.petGranter.ContractPetsWithAwardQuality(ctx, char.ID, templateIDs, payload.Quality)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("admin grant_pet failed",
				zap.Int64("character_id", char.ID),
				zap.Int("creature_id", payload.CreatureID),
				zap.Error(err))
		}
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: err.Error()})
		return
	}

	s.saveAndFlush(char.ID)

	deliveryMode := "database_only"
	conn := s.getConnection(char.ID)
	if conn != nil {
		deliveryMode = "live_session"
		missing := make(map[int]string)
		for _, p := range pets {
			if p != nil && p.TemplateID > 2330 && !conn.HasLoadedCreatureTemplate(p.TemplateID) {
				missing[p.TemplateID] = p.Name
			}
		}
		if len(missing) > 0 {
			rtmp.PreloadCreatureTemplates(conn, missing, 400*time.Millisecond)
		}
		for _, p := range pets {
			if p == nil {
				continue
			}
			_ = rtmp.SendOnAddPet(conn, p.ToDTO(), p.TemplateID, p.Name, 400*time.Millisecond)
		}
	}

	granted := make([]map[string]interface{}, 0, len(pets))
	for _, p := range pets {
		if p != nil {
			granted = append(granted, map[string]interface{}{
				"id":         p.ID,
				"templateId": p.TemplateID,
				"name":       p.Name,
				"growRate":   p.GrowRate,
			})
		}
	}

	s.writeJSON(w, http.StatusOK, adminActionResponse{
		OK:            true,
		Action:        "grant_pet",
		TargetID:      char.ID,
		DeliveryMode:  deliveryMode,
		StatusMessage: "Đã gửi pet cho nhân vật",
		Data: map[string]interface{}{
			"pets":  granted,
			"count": len(granted),
		},
	})
}

func (s *Server) executeGrantTitle(w http.ResponseWriter, ctx context.Context, char *character.Character, raw json.RawMessage) {
	if !s.storeReady(w, s.titleGranter != nil, "title granter") {
		return
	}

	var payload grantTitlePayload
	if err := json.Unmarshal(raw, &payload); err != nil {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "invalid grant_title payload"})
		return
	}
	if payload.TitleID <= 0 {
		s.writeJSON(w, http.StatusBadRequest, adminErrorResponse{OK: false, Message: "titleId must be greater than 0"})
		return
	}

	res, err := s.titleGranter.GrantTitle(ctx, char.ID, payload.TitleID)
	if err != nil {
		if s.logger != nil {
			s.logger.Error("admin grant_title failed",
				zap.Int64("character_id", char.ID),
				zap.Int("title_id", payload.TitleID),
				zap.Error(err))
		}
		s.writeJSON(w, http.StatusInternalServerError, adminErrorResponse{OK: false, Message: err.Error()})
		return
	}

	deliveryMode := "database_only"
	if conn := s.getConnection(char.ID); conn != nil {
		deliveryMode = "live_session"
		rtmputils.SendTitleGrantedCallback(conn, res.TitleID, res.Titles, res.SpecialTitles, res.IsSpecial)
	}

	s.writeJSON(w, http.StatusOK, adminActionResponse{
		OK:            true,
		Action:        "grant_title",
		TargetID:      char.ID,
		DeliveryMode:  deliveryMode,
		StatusMessage: "Đã cấp danh hiệu cho nhân vật",
		Data: map[string]interface{}{
			"added":         res.Added,
			"titleId":       res.TitleID,
			"titles":        res.Titles,
			"specialTitles": res.SpecialTitles,
			"isSpecial":     res.IsSpecial,
		},
	})
}
