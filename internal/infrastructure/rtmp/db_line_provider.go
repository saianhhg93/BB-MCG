// Open-sourced by BaoLT

// DB-backed line list provider sourced from the runtime config store.
// Live client counts come from the RTMP connection tracker.
package rtmp

import (
	"context"
	"fmt"
	"strings"

	"mcgame-server/internal/infrastructure/config/store"
)

type ConnectionTracker interface {
	GetChannelConnectionCount(channelID int) int
}

type DBLineProvider struct {
	store       *store.Store
	connTracker ConnectionTracker
}

func NewDBLineProvider(s *store.Store, connTracker ConnectionTracker) *DBLineProvider {
	return &DBLineProvider{store: s, connTracker: connTracker}
}

func (p *DBLineProvider) GetLineList(ctx context.Context) ([]map[string]interface{}, error) {
	lines := p.store.GatewayLines()
	return buildLineListDTOs(lines, p.connTracker), nil
}

func buildLineListDTOs(lines []store.GatewayLine, connTracker ConnectionTracker) []map[string]interface{} {
	hasZeroID := false
	for _, line := range lines {
		if line.ID == 0 {
			hasZeroID = true
			break
		}
	}
	out := make([]map[string]interface{}, 0, len(lines))
	for _, line := range lines {
		clients := 0
		if connTracker != nil {
			clients = connTracker.GetChannelConnectionCount(line.ID)
		}
		wireID := line.ID - 1
		if hasZeroID {
			wireID = line.ID
		}
		name := strings.TrimSpace(line.Name)
		if name == "" {
			name = fmt.Sprintf("BB MCG %d", wireID+1)
		}

		out = append(out, map[string]interface{}{
			"id":      wireID,
			"name":    name,
			"url":     line.URL,
			"clients": clients,
			"max":     line.MaxClients,
			"status":  statusCodeFor(line.Status),
			"auction": line.Auction,
			"guild":   line.Guild,
		})
	}
	return out
}

func statusCodeFor(status string) int {
	switch status {
	case "offline", "maintenance":
		return 20
	default:
		return 10
	}
}
