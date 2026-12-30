// Channels of Bang Hội Chiến: every online line in the order players see them, one pair of guilds each.
package main

import (
	"cmp"
	"slices"

	"mcgame-server/internal/infrastructure/config/store"
	guildwarhandler "mcgame-server/internal/presentation/rtmp/handlers/guildwar"
)

func guildWarLines(config *store.Store) []guildwarhandler.Line {
	lines := slices.DeleteFunc(slices.Clone(config.GatewayLines()), func(l store.GatewayLine) bool { return !l.IsOnline() })
	slices.SortStableFunc(lines, func(a, b store.GatewayLine) int { return cmp.Compare(a.SortOrder, b.SortOrder) })
	out := make([]guildwarhandler.Line, 0, len(lines))
	for _, l := range lines {
		out = append(out, guildwarhandler.Line{ID: l.ID, Name: l.Name})
	}
	return out
}

func channelIDs(lines []guildwarhandler.Line) []int {
	out := make([]int, 0, len(lines))
	for _, l := range lines {
		out = append(out, l.ID)
	}
	return out
}
