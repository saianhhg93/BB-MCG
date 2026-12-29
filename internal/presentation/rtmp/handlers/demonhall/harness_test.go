// Test bench of Chu Ma Điện: the real hall and item services over in-memory storage, with fake battles, groups and connections.
package demonhall

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appcombat "mcgame-server/internal/application/combat"
	appdemonhall "mcgame-server/internal/application/demonhall"
	appitem "mcgame-server/internal/application/item"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/demonhall"
	domaingroup "mcgame-server/internal/domain/group"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var opening = time.Date(2026, 3, 4, 13, 0, 0, 0, gametime.ICT)

type fakeStore struct {
	mu   sync.Mutex
	rows map[string]map[int64]*appdemonhall.Entrant
	king map[string]time.Time
	fail error
}

func (f *fakeStore) Enter(_ context.Context, day string, ids []int64, maxTeams int) (int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.rows[day] == nil {
		f.rows[day] = map[int64]*appdemonhall.Entrant{}
	}
	teams, last := map[int]bool{}, 0
	for _, row := range f.rows[day] {
		teams[row.Team], last = true, max(last, row.Team)
	}
	for _, id := range ids {
		if f.rows[day][id] != nil {
			return -1, f.fail
		}
	}
	if len(teams) >= maxTeams || f.fail != nil {
		return 0, f.fail
	}
	for _, id := range ids {
		f.rows[day][id] = &appdemonhall.Entrant{CharacterID: id, Team: last + 1}
	}
	return last + 1, nil
}

func (f *fakeStore) Cancel(_ context.Context, day string, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.rows[day], id)
	return nil
}

func (f *fakeStore) Leave(_ context.Context, day string, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if row := f.rows[day][id]; row != nil {
		row.Left = true
	}
	return nil
}

func (f *fakeStore) Entrants(_ context.Context, day string) ([]appdemonhall.Entrant, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []appdemonhall.Entrant
	for _, row := range f.rows[day] {
		out = append(out, *row)
	}
	return out, f.fail
}

func (f *fakeStore) SaveKingDown(_ context.Context, day string, at time.Time) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail == nil {
		f.king[day] = at
	}
	return f.fail
}

func (f *fakeStore) KingDownAt(_ context.Context, day string) (time.Time, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.king[day], f.fail
}

func (f *fakeStore) ClaimChest(_ context.Context, day string, id int64) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := f.rows[day][id]
	if f.fail != nil || row == nil || row.Left || row.ChestOpened {
		return false, f.fail
	}
	row.ChestOpened = true
	return true, nil
}

func (f *fakeStore) UnclaimChest(_ context.Context, day string, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rows[day][id].ChestOpened = false
	return nil
}

func (f *fakeStore) get(id int64) appdemonhall.Entrant {
	f.mu.Lock()
	defer f.mu.Unlock()
	if row := f.rows["2026-03-04"][id]; row != nil {
		return *row
	}
	return appdemonhall.Entrant{}
}

type recorder struct {
	mu     sync.Mutex
	medals []int64
	achs   []int64
	mails  []int
}

func (r *recorder) AddMedalToBag(_ context.Context, id int64, _, _ int) (int, int, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.medals = append(r.medals, id)
	return 1, 1, nil
}

func (r *recorder) AdvanceOne(_ context.Context, id, ach int64, _ int) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if ach == domain.KingAchievement {
		r.achs = append(r.achs, id)
	}
	return nil
}

func (r *recorder) SendSystemMail(_ context.Context, _ int64, _, _ string, _ int64, _ int, at []domainmail.Attachment) (*domainmail.Mail, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.mails = append(r.mails, at[0].TemplateID)
	return nil, nil
}

type fakeGroups map[int64]*domaingroup.Group

func (f fakeGroups) GetGroupByMember(_ context.Context, id int64) (*domaingroup.Group, error) {
	return f[id], nil
}

type started struct {
	roster  []int64
	enemies []appcombat.NPCTemplateData
	boss    *combatdomain.BossContext
}

type fakeBattles struct {
	b      *bench
	mu     sync.Mutex
	active map[int64]bool
	log    []started
	fail   error
}

func (f *fakeBattles) StartStageBattle(_ context.Context, roster []int64, _, _ int, enemies []appcombat.NPCTemplateData, _ bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return nil, f.fail
	}
	for _, id := range roster {
		f.active[id] = true
		f.b.conns[id].SetBattleID("b")
	}
	f.log = append(f.log, started{roster, enemies, boss})
	return nil, nil
}

func (f *fakeBattles) IsCharacterInBattle(id int64) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.active[id]
}

type spy struct {
	mu   sync.Mutex
	msgs []string
}

func (s *spy) WriteCommand(_ context.Context, method string, args []interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.msgs = append(s.msgs, method+fmt.Sprint(args))
	return nil
}
func (s *spy) WriteCommandSync(ctx context.Context, method string, args []interface{}) error {
	return s.WriteCommand(ctx, method, args)
}
func (s *spy) WriteResult(context.Context, int64, interface{}) error { return nil }
func (s *spy) WriteError(context.Context, int64, error) error        { return nil }
func (s *spy) Close() error                                          { return nil }
func (s *spy) Kind() string                                          { return "spy" }

func (s *spy) saw(text string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Contains(strings.Join(s.msgs, "\n"), text)
}

type bench struct {
	t       *testing.T
	now     time.Time
	roll    func(int) int
	store   *fakeStore
	rec     *recorder
	groups  fakeGroups
	battles *fakeBattles
	chars   *memrepo.Characters
	items   *memrepo.Items
	deps    appdemonhall.Deps
	h       *Handler
	srv     *rtmp.Server
	conns   map[int64]*rtmp.Connection
	spies   map[int64]*spy
}

func (b *bench) TransportPlayer(id int64, mapID, _, _ int) bool {
	conn := b.h.conn(id)
	if conn == nil {
		return false
	}
	old, _ := conn.GetSceneInfo()
	conn.SetSceneInfo(mapID, id)
	b.srv.GetSceneManager().MoveToScene(conn.GetChannelID(), old, mapID, conn)
	return true
}

func (b *bench) GetSafePoint(int) (int, int) { return 1, 1 }

func tables() map[string][]string {
	var items, creatures, npcs []string
	ids := []int{1661, 1662, 2843, 2937, 3245, 3427, 3428, 3859, 5032}
	for id := 3162; id <= 3177; id++ {
		ids = append(ids, id)
	}
	for _, id := range append(ids, 9999) {
		items = append(items, fmt.Sprintf(`{"id":%d,"name":"V%d","type":550,"stack_max":99}`, id, id))
	}
	for _, id := range []int{2192, 1240, 1241, 1242, 1243, 1244, 1245, 1246, 1247, 1248, 1249, 1250, 1251} {
		creatures = append(creatures, fmt.Sprintf(`{"id":%d,"name":"C%d","level":100,"life":1000,"attack":1000,"defence":1000}`, id, id))
	}
	for id := domain.EliteNPC; id <= domain.KeeperNPC; id++ {
		npcs = append(npcs, fmt.Sprintf(`{"id":%d,"name":"N%d","type":25,"res_code":7}`, id, id))
	}
	return map[string][]string{models.TableItemTemplate: items, models.TableCreature: creatures, models.TableNpc: npcs}
}

func newBench(t *testing.T, teams int) *bench {
	t.Helper()
	b := &bench{t: t, now: opening.Add(time.Minute), roll: func(int) int { return 0 }, rec: &recorder{}, groups: fakeGroups{},
		store: &fakeStore{rows: map[string]map[int64]*appdemonhall.Entrant{}, king: map[string]time.Time{}},
		conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}}
	b.battles = &fakeBattles{b: b, active: map[int64]bool{}}
	var chars []*domainchar.Character
	for team := 0; team < teams; team++ {
		g := &domaingroup.Group{LeaderID: int64(team*10 + 1)}
		for i := 1; i <= 3; i++ {
			id := int64(team*10 + i)
			g.Members = append(g.Members, domaingroup.Member{CharID: id, Name: fmt.Sprint("P", id)})
			b.groups[id] = g
			chars = append(chars, &domainchar.Character{ID: id, Name: fmt.Sprint("P", id), Level: 150, CurrentHP: 100})
		}
	}
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	gd, log := memrepo.GameData(t, tables()), zap.NewNop()
	bag := appitem.NewService(b.items, log)
	bag.SetCharacterRepository(b.chars)
	bag.SetGameDataManager(gd)
	b.deps = appdemonhall.Deps{Store: b.store, Chars: b.chars, Items: bag, Medals: b.rec, Achievements: b.rec, Mail: b.rec, Creatures: gd,
		Now: func() time.Time { return b.now }, Roll: func(n int) int { return b.roll(n) }}
	b.srv = rtmp.NewServer(config.RTMPConfig{}, log, nil)
	b.boot(gd)
	for _, c := range chars {
		b.connect(c.ID, domain.HomeMapID, domain.ChannelID)
	}
	return b
}

func (b *bench) boot(gd GameData) {
	b.h = NewHandler(Deps{Hall: appdemonhall.New(b.deps), Chars: b.chars, Items: b.deps.Items, Groups: b.groups, Battles: b.battles,
		Scenes: b, Places: b, Data: gd, Server: b.srv})
}

func (b *bench) connect(id int64, mapID, channel int) {
	conn := rtmp.NewConnection(uint32(id), nil, nil, zap.NewNop())
	b.spies[id] = &spy{}
	conn.SetTransport(b.spies[id])
	conn.SetChannelID(channel)
	conn.SetSession("s", "a", "u")
	conn.SetCharacter(strconv.FormatInt(id, 10))
	conn.SetSceneInfo(mapID, id)
	b.srv.GetSceneManager().AddToScene(channel, mapID, conn)
	b.srv.RegisterConnection(conn)
	b.conns[id] = conn
}

func (b *bench) ctx(id int64) *rtmp.RPCContext {
	return &rtmp.RPCContext{Context: context.Background(), ConnID: uint32(id), CharacterID: strconv.FormatInt(id, 10), Connection: b.conns[id]}
}

func (b *bench) at(after time.Duration) {
	b.now = opening.Add(after)
	b.h.Tick(context.Background(), b.now)
}

func (b *bench) enter(ids ...int64) {
	for _, id := range ids {
		b.h.Script(b.ctx(id), id, "chu_ma_dien_enter_1776")
	}
}

func (b *bench) mapOf(id int64) int {
	m, _ := b.conns[id].GetSceneInfo()
	return m
}

func (b *bench) spawnOf(npcID int) int {
	for _, sp := range b.h.Hall.Spawns() {
		if sp.NPCID == npcID {
			return sp.ID
		}
	}
	return 0
}

func (b *bench) count(npcID int) int {
	n := 0
	for _, sp := range b.h.Hall.Spawns() {
		if sp.NPCID == npcID {
			n++
		}
	}
	return n
}

func (b *bench) finish(won bool) {
	b.t.Helper()
	b.battles.mu.Lock()
	if len(b.battles.log) == 0 {
		b.battles.mu.Unlock()
		b.t.Fatal("no battle to finish")
	}
	last := b.battles.log[len(b.battles.log)-1]
	b.battles.mu.Unlock()
	b.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{StageKey: last.boss.StageKey, StageFloor: last.boss.StageFloor,
		BossNID: last.boss.BossNID, SpawnSlot: last.boss.SpawnSlot, PlayerIDs: last.roster, Won: won, EndedAt: b.now})
	for _, id := range last.roster {
		b.battles.mu.Lock()
		delete(b.battles.active, id)
		b.battles.mu.Unlock()
		b.conns[id].ClearBattle()
		b.h.AfterBattle(context.Background(), id)
	}
}

func (b *bench) kill(leader int64, npcID int) {
	b.t.Helper()
	before := len(b.battles.log)
	b.h.Click(b.ctx(leader), leader, b.spawnOf(npcID))
	if len(b.battles.log) != before+1 {
		b.t.Fatalf("no battle against %d", npcID)
	}
	b.finish(true)
}

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}

var errDown = errors.New("db down")
