// Open-sourced by BaoLT

// Arena entities for pet battle ranking and season management.
// ArenaRanking tracks character ratings with Elo-based matchmaking.
// Win streaks and season rewards; the ticket columns are kept for the table only, fights are counted in Entry.
package petarena

import "time"

type ArenaRanking struct {
	ID                int64
	CharacterID       int64
	PetID             *int64
	Rating            int
	Wins              int
	Losses            int
	WinStreak         int
	MaxWinStreak      int
	Season            int
	Tickets           int
	MaxTickets        int
	LastTicketRefresh time.Time
	LastFightAt       *time.Time
	CreatedAt         time.Time
	UpdatedAt         time.Time
}

type ArenaBattle struct {
	ID                   int64
	AttackerID           int64
	DefenderID           int64
	AttackerPetID        int64
	DefenderPetID        int64
	AttackerRatingBefore int
	DefenderRatingBefore int
	WinnerID             *int64
	RatingChange         int
	Replay               DuelReplay
	Season               int
	CreatedAt            time.Time
}

type ArenaReward struct {
	ID             int64
	CharacterID    int64
	Season         int
	Rank           int
	Rating         int
	RewardsClaimed map[string]interface{}
	ClaimedAt      *time.Time
	CreatedAt      time.Time
}

type ArenaConfig struct {
	Season              int
	MaxTickets          int
	TicketRefreshHours  int
	BaseRating          int
	RatingKFactor       int
	WinStreakBonusStart int
}

func DefaultArenaConfig() *ArenaConfig {
	return &ArenaConfig{
		Season:              1,
		MaxTickets:          10,
		TicketRefreshHours:  6,
		BaseRating:          1000,
		RatingKFactor:       32,
		WinStreakBonusStart: 3,
	}
}

func NewArenaRanking(characterID int64, season int) *ArenaRanking {
	now := time.Now()
	config := DefaultArenaConfig()
	return &ArenaRanking{
		CharacterID:       characterID,
		Rating:            config.BaseRating,
		Wins:              0,
		Losses:            0,
		WinStreak:         0,
		MaxWinStreak:      0,
		Season:            season,
		Tickets:           config.MaxTickets,
		MaxTickets:        config.MaxTickets,
		LastTicketRefresh: now,
		CreatedAt:         now,
		UpdatedAt:         now,
	}
}

func (r *ArenaRanking) RecordWin(ratingChange int) {
	r.Wins++
	r.WinStreak++
	if r.WinStreak > r.MaxWinStreak {
		r.MaxWinStreak = r.WinStreak
	}
	r.Rating += ratingChange
	now := time.Now()
	r.LastFightAt = &now
	r.UpdatedAt = now
}

func (r *ArenaRanking) RecordLoss(ratingChange int) {
	r.Losses++
	r.WinStreak = 0
	r.Rating -= ratingChange
	if r.Rating < 0 {
		r.Rating = 0
	}
	now := time.Now()
	r.LastFightAt = &now
	r.UpdatedAt = now
}
