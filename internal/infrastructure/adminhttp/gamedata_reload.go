// Admin gamedata and runtime config hot-reload endpoint.
package adminhttp

import (
	"crypto/subtle"
	"net/http"
	"strings"
	"time"

	"go.uber.org/zap"
)

type gameDataReloadResponse struct {
	OK             bool           `json:"ok"`
	TablesLoaded   int            `json:"tablesLoaded"`
	TotalRecords   int            `json:"totalRecords"`
	ConfigReloaded bool           `json:"configReloaded"`
	ReloadedAt     string         `json:"reloadedAt"`
	Message        string         `json:"message"`
	Stats          map[string]int `json:"stats,omitempty"`
}

func (s *Server) authorizeAdminRequest(r *http.Request) bool {
	secret := strings.TrimSpace(s.config.Secret)
	if secret == "" {
		return false
	}
	if strings.EqualFold(s.environment, "production") && secret == "admin" {
		return false
	}

	provided := strings.TrimSpace(r.Header.Get("X-Admin-Secret"))
	if provided == "" {
		auth := strings.TrimSpace(r.Header.Get("Authorization"))
		if len(auth) > 7 && strings.EqualFold(auth[:7], "Bearer ") {
			provided = strings.TrimSpace(auth[7:])
		}
	}

	if provided == "" {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(provided), []byte(secret)) == 1
}

func (s *Server) requireAdminAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !s.authorizeAdminRequest(r) {
			s.writeJSON(w, http.StatusUnauthorized, adminErrorResponse{
				OK:      false,
				Message: "unauthorized admin request",
			})
			return
		}
		next(w, r)
	}
}

func (s *Server) handleGameDataReload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if !s.authorizeAdminRequest(r) {
		s.writeJSON(w, http.StatusUnauthorized, adminErrorResponse{
			OK:      false,
			Message: "unauthorized admin request",
		})
		return
	}

	if s.gameDataReloader == nil && s.configReloader == nil {
		s.writeJSON(w, http.StatusNotImplemented, adminErrorResponse{
			OK:      false,
			Message: "gamedata reloader not configured",
		})
		return
	}

	ctx := r.Context()
	tablesLoaded := 0
	totalRecords := 0
	var stats map[string]int

	if s.gameDataReloader != nil {
		var err error
		tablesLoaded, totalRecords, err = s.gameDataReloader.ReloadAll(ctx)
		if err != nil {
			if s.logger != nil {
				s.logger.Error("admin gamedata reload failed", zap.Error(err))
			}
			s.writeJSON(w, http.StatusInternalServerError, adminErrorResponse{
				OK:      false,
				Message: "failed to reload gamedata cache: " + err.Error(),
			})
			return
		}
		stats = s.gameDataReloader.Stats()
		if s.onGameDataReload != nil {
			s.onGameDataReload()
		}
	}

	configReloaded := false
	if s.configReloader != nil {
		if err := s.configReloader.Reload(ctx); err != nil {
			if s.logger != nil {
				s.logger.Error("admin config reload failed", zap.Error(err))
			}
			s.writeJSON(w, http.StatusInternalServerError, adminErrorResponse{
				OK:      false,
				Message: "gamedata reloaded, but config reload failed: " + err.Error(),
			})
			return
		}
		configReloaded = true
	}

	if s.logger != nil {
		s.logger.Info("admin hot-reload completed",
			zap.Int("tables_loaded", tablesLoaded),
			zap.Int("total_records", totalRecords),
			zap.Bool("config_reloaded", configReloaded))
	}

	s.writeJSON(w, http.StatusOK, gameDataReloadResponse{
		OK:             true,
		TablesLoaded:   tablesLoaded,
		TotalRecords:   totalRecords,
		ConfigReloaded: configReloaded,
		ReloadedAt:     time.Now().UTC().Format(time.RFC3339),
		Message:        "Đã nạp lại cache dữ liệu game và cấu hình server thành công",
		Stats:          stats,
	})
}
