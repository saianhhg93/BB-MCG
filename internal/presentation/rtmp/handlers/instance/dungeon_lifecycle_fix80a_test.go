// FIX_80A Part B tests: reconnect resume/evict, ChangeLine exit, timeout warnings/deferral, and group leave.
package instance

import (
	"context"
	"sort"
	"strings"
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	"mcgame-server/internal/application/dungeonrun"
	appscene "mcgame-server/internal/application/scene"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/config"
	infrartmp "mcgame-server/internal/infrastructure/rtmp"

	"github.com/google/uuid"
	"go.uber.org/zap/zaptest"
)

type lifeSpyTransport struct {
	msgs []struct {
		method string
		args   []interface{}
	}
}

func (s *lifeSpyTransport) WriteCommand(_ context.Context, method string, args []interface{}) error {
	cp := make([]interface{}, len(args))
	copy(cp, args)
	s.msgs = append(s.msgs, struct {
		method string
		args   []interface{}
	}{method, cp})
	return nil
}
func (s *lifeSpyTransport) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return s.WriteCommand(ctx, method, args)
}
func (s *lifeSpyTransport) WriteResult(_ context.Context, _ int64, _ interface{}) error { return nil }
func (s *lifeSpyTransport) WriteError(_ context.Context, _ int64, _ error) error        { return nil }
func (s *lifeSpyTransport) Kind() string                                                { return "spy" }
func (s *lifeSpyTransport) Close() error                                                { return nil }

func (s *lifeSpyTransport) countMsg(substr string) int {
	n := 0
	for _, m := range s.msgs {
		if m.method == "onSystemMidMsg" && len(m.args) > 0 {
			if str, ok := m.args[0].(string); ok && strings.Contains(str, substr) {
				n++
			}
		}
	}
	return n
}

type lifeMemCharRepo struct {
	chars map[int64]*domainchar.Character
}

func (r *lifeMemCharRepo) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return r.chars[id], nil
}
func (r *lifeMemCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *lifeMemCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *lifeMemCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *lifeMemCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *lifeMemCharRepo) Update(context.Context, *domainchar.Character) error { return nil }
func (r *lifeMemCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *lifeMemCharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *lifeMemCharRepo) UpdatePosition(_ context.Context, id int64, pos domainchar.Position) error {
	if c := r.chars[id]; c != nil {
		c.MapID, c.PosX, c.PosY = pos.MapID, pos.X, pos.Y
	}
	return nil
}
func (r *lifeMemCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }
func (r *lifeMemCharRepo) SpendVigor(context.Context, int64, int) (int, int, bool, error) {
	return 0, 100, true, nil
}

type lifeMemDungeonRepo struct {
	nextID int64
	runs   map[int64]*dungeonrun.Run
}

func (r *lifeMemDungeonRepo) CreateRun(_ context.Context, d string, l int64, ch, diff int, st, en time.Time, mids []int64) (int64, error) {
	r.nextID++
	run := &dungeonrun.Run{ID: r.nextID, Dungeon: d, LeaderID: l, ChannelID: ch, Difficulty: diff, StartedAt: st, EndAt: en, Status: dungeonrun.RunStatusActive, Members: map[int64]*dungeonrun.Member{}}
	for i, mid := range mids {
		run.Members[mid] = &dungeonrun.Member{RunID: r.nextID, CharacterID: mid, JoinOrder: i + 1, Status: dungeonrun.MemberStatusIn, RewardState: dungeonrun.RewardStateNone}
	}
	r.runs[r.nextID] = run
	return r.nextID, nil
}
func (r *lifeMemDungeonRepo) ListActiveRuns(context.Context) ([]*dungeonrun.Run, error) {
	return nil, nil
}
func (r *lifeMemDungeonRepo) UpdateProgress(_ context.Context, id int64, p dungeonrun.Progress) (bool, error) {
	if run, ok := r.runs[id]; ok {
		run.Progress = p.Clone()
		return true, nil
	}
	return false, nil
}
func (r *lifeMemDungeonRepo) MarkMemberLeft(_ context.Context, id, cid int64) (bool, int64, bool, error) {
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
func (r *lifeMemDungeonRepo) SetLeader(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *lifeMemDungeonRepo) EndRun(context.Context, int64) (bool, error) { return true, nil }
func (r *lifeMemDungeonRepo) SetMemberPendingReward(context.Context, int64, int64, dungeonrun.PendingReward) (bool, error) {
	return true, nil
}
func (r *lifeMemDungeonRepo) ClaimMemberReward(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *lifeMemDungeonRepo) SetMemberDailyReward(ctx context.Context, runID, charID int64, rw dungeonrun.PendingReward, _ string) (bool, error) {
	return r.SetMemberPendingReward(ctx, runID, charID, rw)
}
func (r *lifeMemDungeonRepo) ListDailyRewarded(context.Context, string, string, []int64) ([]int64, error) {
	return nil, nil
}
func (r *lifeMemDungeonRepo) RevertMemberRewardPending(context.Context, int64, int64) (bool, error) {
	return true, nil
}
func (r *lifeMemDungeonRepo) ListPendingRewards(context.Context, int64) ([]dungeonrun.PendingRewardRecord, error) {
	return nil, nil
}

func TestDungeonLifecycle_ReconnectWarningsAndTimeout(t *testing.T) {
	logger := zaptest.NewLogger(t)
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	dRepo := &lifeMemDungeonRepo{runs: make(map[int64]*dungeonrun.Run)}
	runs := dungeonrun.NewService(dRepo)
	runs.SetClock(func() time.Time { return now })

	cRepo := &lifeMemCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "P1", MapID: 501, PosX: 800, PosY: 900},
		2: {ID: 2, Name: "P2", MapID: 501, PosX: 800, PosY: 900},
	}}
	charSvc := appchar.NewService(cRepo, logger)
	sceneSvc := appscene.NewService(cRepo, nil, nil, nil, logger)
	sm := infrartmp.NewSceneManager()
	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)
	life := NewDungeonLifecycle(runs, charSvc, sceneSvc, sm, srv, logger)

	spec, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	run, err := runs.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1, 2})
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	c1 := infrartmp.NewConnection(1, nil, nil, logger)
	s1 := &lifeSpyTransport{}
	c1.SetTransport(s1)
	c1.SetChannelID(1)
	c1.SetSession("s1", "a1", "u1")
	c1.SetCharacter("1")
	c1.SetSceneInfo(501, 1)
	srv.RegisterConnection(c1)

	rpc1 := &infrartmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "1", Connection: c1}
	life.HandlePreLogin(rpc1, cRepo.chars[1])
	life.HandlePostLogin(rpc1, cRepo.chars[1])
	if c1.GetInstanceRunID() != run.ID || cRepo.chars[1].MapID != 501 {
		t.Fatalf("same-channel reconnect should resume run %d on map 501", run.ID)
	}
	if s1.countMsg("Thời gian còn lại") != 1 {
		t.Fatalf("expected remaining minutes notice, got %+v", s1.msgs)
	}

	c2 := infrartmp.NewConnection(2, nil, nil, logger)
	s2 := &lifeSpyTransport{}
	c2.SetTransport(s2)
	c2.SetChannelID(2)
	c2.SetSession("s2", "a2", "u2")
	c2.SetCharacter("2")
	c2.SetSceneInfo(501, 2)
	rpc2 := &infrartmp.RPCContext{Context: context.Background(), ConnID: 2, CharacterID: "2", Connection: c2}
	life.HandlePreLogin(rpc2, cRepo.chars[2])
	if cRepo.chars[2].MapID != 9 || c2.GetInstanceRunID() != 0 {
		t.Fatalf("wrong-channel reconnect should evict to map 9, got map=%d run=%d", cRepo.chars[2].MapID, c2.GetInstanceRunID())
	}

	now = run.EndAt.Add(-9 * time.Minute)
	life.Tick(context.Background(), now)
	life.Tick(context.Background(), now)
	if s1.countMsg("10 phút") != 1 {
		t.Fatalf("10-minute warning must fire once, got %d", s1.countMsg("10 phút"))
	}

	c1.SetBattleID("b-active")
	now = run.EndAt.Add(time.Second)
	life.Tick(context.Background(), now)
	if c1.GetInstanceRunID() != run.ID {
		t.Fatal("player in battle must not be evicted on timeout tick")
	}
	c1.ClearBattle()
	life.Tick(context.Background(), now)
	if c1.GetInstanceRunID() != 0 || cRepo.chars[1].MapID != 9 {
		t.Fatalf("player should be evicted to map 9 after battle ends: run=%d map=%d", c1.GetInstanceRunID(), cRepo.chars[1].MapID)
	}
}

func TestDungeonLifecycle_ExpireRunDoesNotSpamLeaderChangeNotices(t *testing.T) {
	logger := zaptest.NewLogger(t)
	now := time.Date(2026, 12, 27, 12, 0, 0, 0, time.UTC)
	dRepo := &lifeMemDungeonRepo{runs: make(map[int64]*dungeonrun.Run)}
	runs := dungeonrun.NewService(dRepo)
	runs.SetClock(func() time.Time { return now })

	cRepo := &lifeMemCharRepo{chars: map[int64]*domainchar.Character{
		1: {ID: 1, Name: "L1", MapID: 500},
		2: {ID: 2, Name: "M2", MapID: 500},
		3: {ID: 3, Name: "M3", MapID: 500},
	}}
	sm := infrartmp.NewSceneManager()
	srv := infrartmp.NewServer(config.RTMPConfig{}, logger, nil)
	life := NewDungeonLifecycle(runs, appchar.NewService(cRepo, logger), appscene.NewService(cRepo, nil, nil, nil, logger), sm, srv, logger)

	spec, _ := dungeonrun.SpecByKey(dungeonrun.DesertTreasureKey)
	run, err := runs.CreateRun(context.Background(), spec, 1, 1, 1, []int64{1, 2, 3})
	if err != nil {
		t.Fatalf("CreateRun: %v", err)
	}

	spies := map[int64]*lifeSpyTransport{}
	for _, cid := range []int64{1, 2, 3} {
		conn := infrartmp.NewConnection(uint32(cid), nil, nil, logger)
		spy := &lifeSpyTransport{}
		spies[cid] = spy
		conn.SetTransport(spy)
		conn.SetChannelID(1)
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(string(rune('0' + cid)))
		conn.SetSceneInfo(500, cid)
		conn.SetInstanceRunID(run.ID)
		sm.AddToScene(1, 500, conn)
		srv.RegisterConnection(conn)
	}

	now = run.EndAt.Add(time.Second)
	life.Tick(context.Background(), now)

	for _, cid := range []int64{1, 2, 3} {
		if n := spies[cid].countMsg("trưởng nhóm mới"); n != 0 {
			t.Fatalf("expireRun must not send leader-change notices, char %d got %d", cid, n)
		}
		if cRepo.chars[cid].MapID != 9 {
			t.Fatalf("expected char %d evicted to map 9, got %d", cid, cRepo.chars[cid].MapID)
		}
	}
}
