// Open-sourced by BaoLT

package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"mcgame-server/internal/domain/guild"
)

func decodeGuildBuildings(raw []byte) map[int]int {
	out := make(map[int]int)
	if len(raw) == 0 {
		return out
	}
	var strMap map[string]int
	if err := json.Unmarshal(raw, &strMap); err != nil {
		return out
	}
	for k, v := range strMap {
		if id, convErr := strconv.Atoi(k); convErr == nil && v > 0 {
			out[id] = v
		}
	}
	return out
}

func (r *GuildRepository) CompleteGuildBuilding(ctx context.Context, req guild.CompleteBuildingRequest) (*guild.CompleteBuildingResult, error) {
	var ok bool
	var reason string
	var rawChanges []byte
	err := r.db.pool.QueryRow(
		ctx,
		"select ok, reason, slot_changes from player.complete_guild_building($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)",
		req.GuildID, req.ExtendID, req.ExpectedTID, req.TargetTID,
		req.MoneyCost, req.ExpCost, req.GenMCost, req.RareMCost, req.SPMCost, req.NewGuildLevel,
	).Scan(&ok, &reason, &rawChanges)
	if err != nil {
		return nil, fmt.Errorf("failed to complete guild building: %w", err)
	}
	res := &guild.CompleteBuildingResult{
		OK:     ok,
		Reason: reason,
	}
	if len(rawChanges) > 0 {
		var changes []guild.BuildingSlotChange
		if err := json.Unmarshal(rawChanges, &changes); err != nil {
			return nil, fmt.Errorf("failed to decode building slot changes: %w", err)
		}
		res.SlotChanges = changes
	}
	return res, nil
}
