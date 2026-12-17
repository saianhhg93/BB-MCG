// Public HTTP GET/HEAD endpoint for async voice message clips (/voice/<32-hex>.mp3).
package adminhttp

import (
	"context"
	"net/http"
	"strings"
)

type VoiceMessageProvider interface {
	GetMessage(ctx context.Context, id string) ([]byte, string, bool, error)
}

func (s *Server) SetVoiceProvider(provider VoiceMessageProvider) {
	s.voiceProvider = provider
}

func (s *Server) handleVoiceMessage(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, HEAD, OPTIONS")
	if r.Method == http.MethodOptions {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	if s.voiceProvider == nil {
		http.NotFound(w, r)
		return
	}

	raw := strings.TrimPrefix(r.URL.Path, "/voice/")
	id := strings.TrimSuffix(raw, ".mp3")
	if id == "" || strings.Contains(id, "/") {
		http.NotFound(w, r)
		return
	}

	data, mimeType, found, err := s.voiceProvider.GetMessage(r.Context(), id)
	if err != nil || !found {
		http.NotFound(w, r)
		return
	}

	contentType := "audio/mpeg"
	if mimeType != "" {
		contentType = mimeType
	}
	w.Header().Set("Content-Type", contentType)
	w.Header().Set("Cache-Control", "public, max-age=3600")
	w.WriteHeader(http.StatusOK)
	if r.Method == http.MethodGet {
		_, _ = w.Write(data)
	}
}
