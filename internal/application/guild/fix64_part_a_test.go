// FIX_64 Part A tests: atomic guild resources under concurrency, unified contribution sync (p_total=0 on spend),
// Guild Loop 2 reward totals and non-member rejection, and UpgradeGuildLevel block per Q6.
package guild

import (
	"context"
	"errors"
	"sync"
	"testing"

	"mcgame-server/internal/domain/character"
	domainguild "mcgame-server/internal/domain/guild"

	"go.uber.org/zap"
)

type partACharSvc struct {
	mu    sync.Mutex
	chars map[int64]*character.Character
}

func (s *partACharSvc) GetByID(_ context.Context, id int64) (*character.Character, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.chars[id]
	if c == nil {
		return nil, nil
	}
	return c.Clone(), nil
}

func (s *partACharSvc) Update(_ context.Context, c *character.Character) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.chars[c.ID] = c.Clone()
	return nil
}

type partAGuildRepo struct {
	Repository
	mu              sync.Mutex
	g               *domainguild.Guild
	members         map[int64]bool
	memberNormal    map[int64]int64
	memberDonate    map[int64]int64
	memberTotal     map[int64]int64
	lastTotalPassed int64
	contribErr      error
}

func (r *partAGuildRepo) GetByID(_ context.Context, id int64) (*domainguild.Guild, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.g == nil || r.g.ID != id {
		return nil, nil
	}
	cp := *r.g
	return &cp, nil
}

func (r *partAGuildRepo) GetByMemberID(_ context.Context, charID int64) (*domainguild.Guild, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.g == nil || !r.members[charID] {
		return nil, nil
	}
	cp := *r.g
	return &cp, nil
}

func (r *partAGuildRepo) GetMembers(_ context.Context, guildID int64) ([]*domainguild.GuildMember, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.g == nil || r.g.ID != guildID {
		return nil, nil
	}
	var out []*domainguild.GuildMember
	for cid := range r.members {
		out = append(out, &domainguild.GuildMember{GuildID: guildID, CharacterID: cid, Rank: domainguild.RankLeader})
	}
	return out, nil
}

func (r *partAGuildRepo) AddGuildResources(_ context.Context, guildID, expDelta, fundsDelta int64) (int64, int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.g == nil || r.g.ID != guildID {
		return 0, 0, ErrGuildNotFound
	}
	r.g.Experience += expDelta
	r.g.Funds += fundsDelta
	return r.g.Experience, r.g.Funds, nil
}

func (r *partAGuildRepo) AddMemberContribution(_ context.Context, _, charID, normal, donate, total int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.contribErr != nil {
		return r.contribErr
	}
	r.memberNormal[charID] += normal
	r.memberDonate[charID] += donate
	r.memberTotal[charID] += total
	r.lastTotalPassed = total
	return nil
}

func newPartAFixture() (*Service, *partAGuildRepo, *partACharSvc) {
	repo := &partAGuildRepo{
		g:            &domainguild.Guild{ID: 1, Name: "Test", LeaderID: 1, Level: 1},
		members:      map[int64]bool{1: true},
		memberNormal: map[int64]int64{},
		memberDonate: map[int64]int64{},
		memberTotal:  map[int64]int64{},
	}
	chars := &partACharSvc{
		chars: map[int64]*character.Character{
			1: {ID: 1, Name: "Leader"},
			2: {ID: 2, Name: "Outsider"},
		},
	}
	return NewService(repo, chars, zap.NewNop()), repo, chars
}

func TestFIX64A_ConcurrentLoopRewardsAndOutsiderBlocked(t *testing.T) {
	ctx := context.Background()
	svc, repo, chars := newPartAFixture()

	var wg sync.WaitGroup
	for round := 1; round <= 15; round++ {
		wg.Add(1)
		go func(k int64) {
			defer wg.Done()
			if _, _, _, err := svc.GrantGuildLoopReward(ctx, 1, 4000*k, 2500*k, 200*k); err != nil {
				t.Errorf("round %d err=%v", k, err)
			}
		}(int64(round))
	}
	wg.Wait()

	if repo.g.Experience != 480000 || repo.g.Funds != 300000 {
		t.Fatalf("guild resources = (exp=%d funds=%d), want (480000, 300000)", repo.g.Experience, repo.g.Funds)
	}
	ch := chars.chars[1]
	if ch.GuildContrib != 24000 || repo.memberNormal[1] != 24000 || repo.memberTotal[1] != 24000 {
		t.Fatalf("contrib sync mismatch: char=%d member=%d total=%d", ch.GuildContrib, repo.memberNormal[1], repo.memberTotal[1])
	}

	gid, _, _, err := svc.GrantGuildLoopReward(ctx, 2, 4000, 2500, 200)
	if err != nil || gid != 0 || repo.g.Experience != 480000 {
		t.Fatalf("outsider must grant nothing: gid=%d exp=%d err=%v", gid, repo.g.Experience, err)
	}
}

func TestFIX64A_ContributionSpendKeepsTotalAndRollsBackOnError(t *testing.T) {
	ctx := context.Background()
	svc, repo, chars := newPartAFixture()

	if _, _, err := svc.AdjustMemberContribution(ctx, 1, 500, 300, true); err != nil {
		t.Fatalf("earn err=%v", err)
	}
	nSpent, dSpent, updated, err := svc.SpendMemberContribution(ctx, 1, 600)
	if err != nil || nSpent != 500 || dSpent != 100 {
		t.Fatalf("spend got n=%d d=%d err=%v", nSpent, dSpent, err)
	}
	if updated.GuildContrib != 0 || updated.DonateContrib != 200 {
		t.Fatalf("char after spend = (%d, %d), want (0, 200)", updated.GuildContrib, updated.DonateContrib)
	}
	if repo.memberNormal[1] != 0 || repo.memberDonate[1] != 200 || repo.memberTotal[1] != 800 || repo.lastTotalPassed != 0 {
		t.Fatalf("member after spend = (n=%d d=%d total=%d lastTotal=%d)", repo.memberNormal[1], repo.memberDonate[1], repo.memberTotal[1], repo.lastTotalPassed)
	}

	repo.contribErr = errors.New("db fail")
	if _, _, err := svc.AdjustMemberContribution(ctx, 1, 100, 0, true); err == nil {
		t.Fatalf("expected error on db fail")
	}
	if chars.chars[1].GuildContrib != 0 || chars.chars[1].DonateContrib != 200 {
		t.Fatalf("char must rollback on member contrib error: (%d, %d)", chars.chars[1].GuildContrib, chars.chars[1].DonateContrib)
	}
}

func TestFIX64A_UpgradeGuildLevelBlocked(t *testing.T) {
	svc, repo, _ := newPartAFixture()
	repo.g.Funds = 9999999
	_, err := svc.UpgradeGuildLevel(context.Background(), 1, 1)
	if !errors.Is(err, ErrGuildLevelUpViaMainHall) {
		t.Fatalf("err = %v, want ErrGuildLevelUpViaMainHall", err)
	}
	if repo.g.Level != 1 || repo.g.Funds != 9999999 {
		t.Fatalf("guild modified on rejected level up: %+v", repo.g)
	}
}
