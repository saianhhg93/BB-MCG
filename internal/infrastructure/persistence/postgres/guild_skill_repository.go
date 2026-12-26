// Postgres implementations for FIX_64 atomic guild resource updates and skill development.
package postgres

import (
	"context"
	"fmt"

	"mcgame-server/internal/domain/guild"
)

func (r *GuildRepository) AddGuildResources(ctx context.Context, guildID, expDelta, fundsDelta int64) (int64, int64, error) {
	var ok bool
	var exp, funds int64
	err := r.db.pool.QueryRow(ctx, "select ok, experience, funds from player.add_guild_resources($1, $2, $3)", guildID, expDelta, fundsDelta).Scan(&ok, &exp, &funds)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to add guild resources: %w", err)
	}
	if !ok {
		return 0, 0, fmt.Errorf("guild not found")
	}
	return exp, funds, nil
}

func (r *GuildRepository) DevelopGuildSkill(ctx context.Context, req guild.DevelopSkillRequest) (*guild.DevelopSkillResult, error) {
	var res guild.DevelopSkillResult
	familyIDs := req.FamilySkillIDs
	if familyIDs == nil {
		familyIDs = []int{}
	}
	err := r.db.pool.QueryRow(
		ctx,
		"select ok, reason from player.develop_guild_skill($1, $2, $3, $4, $5, $6)",
		req.GuildID, req.SkillID, req.SkillLevel, familyIDs, req.MoneyCost, req.ExpCost,
	).Scan(&res.OK, &res.Reason)
	if err != nil {
		return nil, fmt.Errorf("failed to develop guild skill: %w", err)
	}
	return &res, nil
}
