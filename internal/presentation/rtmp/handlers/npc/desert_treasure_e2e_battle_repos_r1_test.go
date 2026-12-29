// In-memory battle, pet, battle log, and dungeon run repos for FIX_80A_R1 E2E tests.
package npc_test

import (
	"context"
	"errors"
	"sort"
	"sync"
	"time"

	"mcgame-server/internal/application/dungeonrun"
	combatdomain "mcgame-server/internal/domain/combat"
	domainpet "mcgame-server/internal/domain/pet"
	pkgerrors "mcgame-server/pkg/errors"
)

type dtMemBattleRepo struct {
	mu      sync.Mutex
	battles map[string]*combatdomain.Battle
}

func (r *dtMemBattleRepo) GetByID(id string) (*combatdomain.Battle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b, ok := r.battles[id]
	if !ok || b == nil {
		return nil, pkgerrors.ErrNotFound
	}
	return b, nil
}
func (r *dtMemBattleRepo) GetByParticipant(pid string) (*combatdomain.Battle, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, b := range r.battles {
		if b.IsActive() && b.GetParticipant(pid) != nil {
			return b, nil
		}
	}
	return nil, pkgerrors.ErrNotFound
}
func (r *dtMemBattleRepo) Store(b *combatdomain.Battle) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.battles[b.ID] = b
	return nil
}
func (r *dtMemBattleRepo) Remove(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.battles, id)
	return nil
}
func (r *dtMemBattleRepo) GetAllActive() []*combatdomain.Battle {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*combatdomain.Battle
	for _, b := range r.battles {
		if b.IsActive() {
			out = append(out, b)
		}
	}
	return out
}

type dtEmptyPetRepo struct{}

func (dtEmptyPetRepo) Save(context.Context, *domainpet.Pet) error              { return nil }
func (dtEmptyPetRepo) FindByID(context.Context, int64) (*domainpet.Pet, error) { return nil, nil }
func (dtEmptyPetRepo) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return nil, nil
}
func (dtEmptyPetRepo) FindFollowingPet(context.Context, int64) (*domainpet.Pet, error) {
	return nil, nil
}
func (dtEmptyPetRepo) Delete(context.Context, int64) error                  { return nil }
func (dtEmptyPetRepo) Count(context.Context, int64) (int, error)            { return 0, nil }
func (dtEmptyPetRepo) UpdateFollowState(context.Context, int64, bool) error { return nil }
func (dtEmptyPetRepo) ClearFollowing(context.Context, int64) error          { return nil }

type dtMemRunRepo struct {
	mu     sync.Mutex
	nextID int64
	runs   map[int64]*dungeonrun.Run
	daily  map[string]map[int64]bool

	failProgress bool
	failLeave    bool
	failCreate   bool
}

func (r *dtMemRunRepo) SetMemberDailyReward(ctx context.Context, id, cid int64, rw dungeonrun.PendingReward, day string) (bool, error) {
	r.mu.Lock()
	key := r.runs[id].Dungeon + day
	if r.daily[key][cid] {
		r.mu.Unlock()
		return false, nil
	}
	r.mu.Unlock()
	ok, err := r.SetMemberPendingReward(ctx, id, cid, rw)
	if ok {
		r.mu.Lock()
		defer r.mu.Unlock()
		if r.daily == nil {
			r.daily = map[string]map[int64]bool{}
		}
		if r.daily[key] == nil {
			r.daily[key] = map[int64]bool{}
		}
		r.daily[key][cid] = true
	}
	return ok, err
}
func (r *dtMemRunRepo) ListDailyRewarded(_ context.Context, dungeon, day string, ids []int64) ([]int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []int64
	for _, id := range ids {
		if r.daily[dungeon+day][id] {
			out = append(out, id)
		}
	}
	return out, nil
}

func (r *dtMemRunRepo) CreateRun(_ context.Context, d string, l int64, ch, diff int, st, en time.Time, mids []int64) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failCreate {
		return 0, errors.New("forced create failure")
	}
	r.nextID++
	run := &dungeonrun.Run{ID: r.nextID, Dungeon: d, LeaderID: l, ChannelID: ch, Difficulty: diff, StartedAt: st, EndAt: en, Status: dungeonrun.RunStatusActive, Members: map[int64]*dungeonrun.Member{}}
	for i, mid := range mids {
		run.Members[mid] = &dungeonrun.Member{RunID: r.nextID, CharacterID: mid, JoinOrder: i + 1, Status: dungeonrun.MemberStatusIn, RewardState: dungeonrun.RewardStateNone}
	}
	r.runs[r.nextID] = run
	return r.nextID, nil
}
func (r *dtMemRunRepo) ListActiveRuns(context.Context) ([]*dungeonrun.Run, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []*dungeonrun.Run
	for _, run := range r.runs {
		if run.Status == dungeonrun.RunStatusActive {
			out = append(out, run.Clone())
		}
	}
	return out, nil
}
func (r *dtMemRunRepo) UpdateProgress(_ context.Context, id int64, p dungeonrun.Progress) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.failProgress {
		return false, errors.New("progress not saved")
	}
	if run, ok := r.runs[id]; ok {
		run.Progress = p.Clone()
		return true, nil
	}
	return false, nil
}
func (r *dtMemRunRepo) MarkMemberLeft(_ context.Context, id, cid int64) (bool, int64, bool, error) {
	if r.failLeave {
		return false, 0, false, errors.New("run store is down")
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	run, ok := r.runs[id]
	if !ok {
		return false, 0, false, nil
	}
	m, ok := run.Members[cid]
	if !ok || m.Status != dungeonrun.MemberStatusIn {
		return false, run.LeaderID, run.Status == dungeonrun.RunStatusEnded, nil
	}
	m.Status = dungeonrun.MemberStatusLeft
	var active []*dungeonrun.Member
	for _, mm := range run.Members {
		if mm.Status == dungeonrun.MemberStatusIn {
			active = append(active, mm)
		}
	}
	if len(active) == 0 {
		run.Status = dungeonrun.RunStatusEnded
		return true, 0, true, nil
	}
	sort.Slice(active, func(i, j int) bool { return active[i].JoinOrder < active[j].JoinOrder })
	if run.LeaderID == cid {
		run.LeaderID = active[0].CharacterID
	}
	return true, run.LeaderID, false, nil
}
func (r *dtMemRunRepo) SetLeader(_ context.Context, id, newLeader int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if run, ok := r.runs[id]; ok && run.Status == dungeonrun.RunStatusActive {
		run.LeaderID = newLeader
		return true, nil
	}
	return false, nil
}
func (r *dtMemRunRepo) EndRun(_ context.Context, id int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if run, ok := r.runs[id]; ok {
		run.Status = dungeonrun.RunStatusEnded
		for _, m := range run.Members {
			m.Status = dungeonrun.MemberStatusLeft
		}
		return true, nil
	}
	return false, nil
}
func (r *dtMemRunRepo) SetMemberPendingReward(_ context.Context, id, cid int64, rw dungeonrun.PendingReward) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if run, ok := r.runs[id]; ok {
		if m, ok := run.Members[cid]; ok && m.RewardState == dungeonrun.RewardStateNone {
			m.RewardState = dungeonrun.RewardStatePending
			m.Reward = rw
			return true, nil
		}
	}
	return false, nil
}
func (r *dtMemRunRepo) ClaimMemberReward(_ context.Context, id, cid int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if run, ok := r.runs[id]; ok {
		if m, ok := run.Members[cid]; ok && m.RewardState == dungeonrun.RewardStatePending {
			m.RewardState = dungeonrun.RewardStateClaimed
			return true, nil
		}
	}
	return false, nil
}
func (r *dtMemRunRepo) RevertMemberRewardPending(_ context.Context, id, cid int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if run, ok := r.runs[id]; ok {
		if m, ok := run.Members[cid]; ok && m.RewardState == dungeonrun.RewardStateClaimed {
			m.RewardState = dungeonrun.RewardStatePending
			return true, nil
		}
	}
	return false, nil
}
func (r *dtMemRunRepo) ListPendingRewards(_ context.Context, cid int64) ([]dungeonrun.PendingRewardRecord, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var out []dungeonrun.PendingRewardRecord
	for _, run := range r.runs {
		if m, ok := run.Members[cid]; ok && m.RewardState == dungeonrun.RewardStatePending {
			out = append(out, dungeonrun.PendingRewardRecord{RunID: run.ID, Dungeon: run.Dungeon, Reward: m.Reward})
		}
	}
	return out, nil
}

type dtNoopBattleLogRepo struct{}

func (dtNoopBattleLogRepo) CreateInitial(context.Context, *combatdomain.Battle) (int64, error) {
	return 1, nil
}
func (dtNoopBattleLogRepo) Save(context.Context, *combatdomain.Battle) error { return nil }
func (dtNoopBattleLogRepo) FindByID(context.Context, int64) (*combatdomain.BattleLog, error) {
	return nil, nil
}
func (dtNoopBattleLogRepo) FindByParticipant(context.Context, string, int) ([]*combatdomain.BattleLog, error) {
	return nil, nil
}
func (dtNoopBattleLogRepo) FindRecent(context.Context, int) ([]*combatdomain.BattleLog, error) {
	return nil, nil
}
