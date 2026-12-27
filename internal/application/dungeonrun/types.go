// Domain models, progress structures, and repository contract for persistent dungeon runs.
package dungeonrun

import (
	"context"
	"encoding/json"
	"errors"
	"time"
)

const (
	RunStatusActive = "active"
	RunStatusEnded  = "ended"

	MemberStatusIn   = "in"
	MemberStatusLeft = "left"

	RewardStateNone    = "none"
	RewardStatePending = "pending"
	RewardStateClaimed = "claimed"
)

var (
	ErrRunNotFound   = errors.New("dungeon run not found")
	ErrAlreadyInRun  = errors.New("character already in active dungeon run")
	ErrEntryInFlight = errors.New("dungeon entry already in progress")
	ErrNotRunLeader  = errors.New("caller is not run leader")
	ErrInvalidMember = errors.New("target is not an active member of this run")
)

type RewardItem struct {
	TemplateID int  `json:"tid"`
	Qty        int  `json:"qty"`
	IsBound    bool `json:"bind,omitempty"`
}

type PendingReward struct {
	Exp       int64        `json:"exp,omitempty"`
	MoneyBind int64        `json:"moneyBind,omitempty"`
	Items     []RewardItem `json:"items,omitempty"`
}

type PendingRewardRecord struct {
	RunID   int64
	Dungeon string
	Reward  PendingReward
}

type Progress struct {
	KilledBosses    map[int]bool    `json:"killedBosses,omitempty"`
	KilledTreasures map[int]bool    `json:"killedTreasures,omitempty"`
	QuestFinishes   map[int][]int64 `json:"questFinishes,omitempty"`
	OpenedChests    map[int64]bool  `json:"openedChests,omitempty"`
	AnyChestOpened  bool            `json:"anyChestOpened,omitempty"`
	OpenedGates     map[int]bool    `json:"openedGates,omitempty"`
	WarnedMinutes   map[int]bool    `json:"warnedMinutes,omitempty"`
}

func (p *Progress) Clone() Progress {
	if p == nil {
		return Progress{}
	}
	out := Progress{
		AnyChestOpened: p.AnyChestOpened,
	}
	if len(p.KilledBosses) > 0 {
		out.KilledBosses = make(map[int]bool, len(p.KilledBosses))
		for k, v := range p.KilledBosses {
			out.KilledBosses[k] = v
		}
	}
	if len(p.KilledTreasures) > 0 {
		out.KilledTreasures = make(map[int]bool, len(p.KilledTreasures))
		for k, v := range p.KilledTreasures {
			out.KilledTreasures[k] = v
		}
	}
	if len(p.QuestFinishes) > 0 {
		out.QuestFinishes = make(map[int][]int64, len(p.QuestFinishes))
		for k, v := range p.QuestFinishes {
			cp := make([]int64, len(v))
			copy(cp, v)
			out.QuestFinishes[k] = cp
		}
	}
	if len(p.OpenedChests) > 0 {
		out.OpenedChests = make(map[int64]bool, len(p.OpenedChests))
		for k, v := range p.OpenedChests {
			out.OpenedChests[k] = v
		}
	}
	if len(p.OpenedGates) > 0 {
		out.OpenedGates = make(map[int]bool, len(p.OpenedGates))
		for k, v := range p.OpenedGates {
			out.OpenedGates[k] = v
		}
	}
	if len(p.WarnedMinutes) > 0 {
		out.WarnedMinutes = make(map[int]bool, len(p.WarnedMinutes))
		for k, v := range p.WarnedMinutes {
			out.WarnedMinutes[k] = v
		}
	}
	return out
}

func ParseProgress(raw []byte) Progress {
	var p Progress
	if len(raw) == 0 {
		return p
	}
	_ = json.Unmarshal(raw, &p)
	return p
}

func (p Progress) Marshal() []byte {
	b, err := json.Marshal(p)
	if err != nil {
		return []byte("{}")
	}
	return b
}

type Member struct {
	RunID       int64         `json:"runId"`
	CharacterID int64         `json:"characterId"`
	JoinOrder   int           `json:"joinOrder"`
	Status      string        `json:"status"`
	RewardState string        `json:"rewardState"`
	Reward      PendingReward `json:"reward,omitempty"`
}

type Run struct {
	ID         int64
	Dungeon    string
	LeaderID   int64
	ChannelID  int
	Difficulty int
	StartedAt  time.Time
	EndAt      time.Time
	Status     string
	Progress   Progress
	Members    map[int64]*Member
}

func (r *Run) Clone() *Run {
	if r == nil {
		return nil
	}
	cp := &Run{
		ID:         r.ID,
		Dungeon:    r.Dungeon,
		LeaderID:   r.LeaderID,
		ChannelID:  r.ChannelID,
		Difficulty: r.Difficulty,
		StartedAt:  r.StartedAt,
		EndAt:      r.EndAt,
		Status:     r.Status,
		Progress:   r.Progress.Clone(),
		Members:    make(map[int64]*Member, len(r.Members)),
	}
	for id, m := range r.Members {
		if m == nil {
			continue
		}
		mc := *m
		if len(m.Reward.Items) > 0 {
			mc.Reward.Items = make([]RewardItem, len(m.Reward.Items))
			copy(mc.Reward.Items, m.Reward.Items)
		}
		cp.Members[id] = &mc
	}
	return cp
}

func (r *Run) ActiveMemberIDs() []int64 {
	if r == nil {
		return nil
	}
	out := make([]int64, 0, len(r.Members))
	for id, m := range r.Members {
		if m != nil && m.Status == MemberStatusIn {
			out = append(out, id)
		}
	}
	return out
}

type LeaveResult struct {
	Marked        bool
	OldLeaderID   int64
	NewLeaderID   int64
	LeaderChanged bool
	RunEnded      bool
}

type Repository interface {
	CreateRun(ctx context.Context, dungeon string, leaderID int64, channelID, difficulty int, startedAt, endAt time.Time, memberIDs []int64) (int64, error)
	ListActiveRuns(ctx context.Context) ([]*Run, error)
	UpdateProgress(ctx context.Context, runID int64, progress Progress) (bool, error)
	MarkMemberLeft(ctx context.Context, runID, charID int64) (marked bool, newLeaderID int64, runEnded bool, err error)
	SetLeader(ctx context.Context, runID, newLeaderID int64) (bool, error)
	EndRun(ctx context.Context, runID int64) (bool, error)
	SetMemberPendingReward(ctx context.Context, runID, charID int64, reward PendingReward) (bool, error)
	ClaimMemberReward(ctx context.Context, runID, charID int64) (bool, error)
	RevertMemberRewardPending(ctx context.Context, runID, charID int64) (bool, error)
	ListPendingRewards(ctx context.Context, charID int64) ([]PendingRewardRecord, error)
}
