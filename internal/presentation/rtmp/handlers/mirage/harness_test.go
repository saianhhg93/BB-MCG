// Test bench of Ảo Cảnh Tầm Bảo: the real maze, item and buff services over in-memory storage, with fake battles and connections.
// Characters 1-6 are level 60, 7 is level 49. All stand in Đông Huyền Thành on channel 2, the last of three.
package mirage

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	appmirage "mcgame-server/internal/application/mirage"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	domainmail "mcgame-server/internal/domain/mail"
	domain "mcgame-server/internal/domain/mirage"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const sunday = "2027-01-10"

func clock(hour, minute, second int) time.Time {
	return time.Date(2027, 1, 10, hour, minute, second, 0, gametime.ICT)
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

func (s *spy) count(text string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Count(strings.Join(s.msgs, "\n"), text)
}

type fakeStore struct {
	rows    map[string][]*appmirage.Entry
	done    map[string][]*appmirage.Finisher
	fail    error
	noClaim error
}

func (f *fakeStore) row(event string, id int64) *appmirage.Entry {
	for _, r := range f.rows[event] {
		if r.CharacterID == id {
			return r
		}
	}
	return nil
}
func (f *fakeStore) Enter(_ context.Context, event string, id int64) error {
	if f.fail != nil {
		return f.fail
	}
	if r := f.row(event, id); r != nil {
		r.In = true
		return nil
	}
	f.rows[event] = append(f.rows[event], &appmirage.Entry{CharacterID: id, In: true})
	return nil
}
func (f *fakeStore) Leave(_ context.Context, event string, id int64) error {
	if r := f.row(event, id); r != nil {
		r.In = false
	}
	return nil
}
func (f *fakeStore) Fall(_ context.Context, event string, ids []int64) error {
	for _, id := range ids {
		f.row(event, id).Fell = true
	}
	return nil
}
func (f *fakeStore) Entries(_ context.Context, event string) (out []appmirage.Entry, _ error) {
	for _, r := range f.rows[event] {
		out = append(out, *r)
	}
	return out, f.fail
}
func (f *fakeStore) Finish(_ context.Context, event string, ids []int64, at time.Time) (fresh []int64, _ error) {
	if f.fail != nil {
		return nil, f.fail
	}
next:
	for _, id := range ids {
		for _, d := range f.done[event] {
			if d.CharacterID == id {
				continue next
			}
		}
		f.done[event] = append(f.done[event], &appmirage.Finisher{Rank: len(f.done[event]) + 1, CharacterID: id, Name: fmt.Sprint("P", id), At: at})
		fresh = append(fresh, id)
	}
	return fresh, nil
}
func (f *fakeStore) Ranking(_ context.Context, event string) (out []appmirage.Finisher, _ error) {
	for _, d := range f.done[event] {
		out = append(out, *d)
	}
	return out, nil
}
func (f *fakeStore) mark(event string, id int64, claimed bool) bool {
	for _, d := range f.done[event] {
		if d.CharacterID == id && d.Claimed != claimed {
			d.Claimed = claimed
			return true
		}
	}
	return false
}
func (f *fakeStore) Claim(_ context.Context, event string, id int64) (bool, error) {
	if f.noClaim != nil {
		return false, f.noClaim
	}
	return f.mark(event, id, true), nil
}
func (f *fakeStore) Unclaim(_ context.Context, event string, id int64) error {
	f.mark(event, id, false)
	return nil
}

type staged struct {
	roster  []int64
	mapID   int
	enemies []appcombat.NPCTemplateData
	boss    *combatdomain.BossContext
}

type bench struct {
	t       *testing.T
	now     time.Time
	rolls   []int
	store   *fakeStore
	chars   *memrepo.Characters
	items   *memrepo.Items
	bag     *appitem.Service
	buffs   *appbuff.Service
	groups  map[int64]*domaingroup.Group
	active  map[int64]bool
	stages  []staged
	noFight error
	noMail  error
	mail    []string
	ach     []string
	h       *Handler
	srv     *rtmp.Server
	conns   map[int64]*rtmp.Connection
	spies   map[int64]*spy
}

func (b *bench) roll(n int) int {
	if len(b.rolls) == 0 {
		return n - 1
	}
	r := b.rolls[0]
	b.rolls = b.rolls[1:]
	if r >= n {
		b.t.Fatalf("roll %d of %d", r, n)
	}
	return r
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
func (b *bench) GetGroupByMember(_ context.Context, id int64) (*domaingroup.Group, error) {
	return b.groups[id], nil
}
func (b *bench) IsCharacterInBattle(id int64) bool { return b.active[id] }
func (b *bench) HealFree(_ context.Context, conn *rtmp.Connection, npcID int) error {
	if npcID != domain.CityEnvoy {
		b.t.Fatal("healed by ", npcID)
	}
	b.edit(conn.GetCharacterID(), func(c *domainchar.Character) { c.CurrentHP = 100 })
	return nil
}
func (b *bench) AdvanceOne(_ context.Context, id, achievement int64, by int) error {
	b.ach = append(b.ach, fmt.Sprint(id, ":", achievement, "+", by))
	return nil
}
func (b *bench) SendSystemMail(_ context.Context, id int64, _, _ string, _ int64, _ int, items []domainmail.Attachment) (*domainmail.Mail, error) {
	if b.noMail != nil {
		return nil, b.noMail
	}
	b.mail = append(b.mail, fmt.Sprint(id, ":", items[0].TemplateID, "x", items[0].StackCount, items[0].IsBound))
	return nil, nil
}

func (b *bench) StartStageBattle(_ context.Context, roster []int64, mapID, channelID int, enemies []appcombat.NPCTemplateData, _ bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error) {
	if b.noFight != nil {
		return nil, b.noFight
	}
	want(b.t, "battle channel", channelID, 2)
	for _, id := range roster {
		b.active[id] = true
		b.conns[id].SetBattleID("s")
	}
	b.stages = append(b.stages, staged{append([]int64(nil), roster...), mapID, enemies, boss})
	return combatdomain.NewBattle(combatdomain.BattleTypePVE, mapID), nil
}

func (b *bench) end(won bool, dead ...int64) {
	s := b.stages[len(b.stages)-1]
	b.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{StageKey: s.boss.StageKey, StageFloor: s.boss.StageFloor, BossNID: s.boss.BossNID,
		SpawnSlot: s.boss.SpawnSlot, PlayerIDs: s.roster, Won: won, EndedAt: b.now})
	for _, id := range dead {
		b.edit(id, func(c *domainchar.Character) { c.CurrentHP = 0 })
	}
	for _, id := range s.roster {
		delete(b.active, id)
		b.conns[id].ClearBattle()
		b.h.AfterBattle(context.Background(), id)
	}
}

func gameData() map[string][]string {
	tables := map[string][]string{
		models.TableItemTemplate: {},
		models.TableCreature:     {`{"id":2192,"name":"model","life":1000,"apt_stamina":1000,"apt_strength":1000}`},
		models.TableNpc:          {`{"id":2071,"name":"Su Gia","type":1,"res_code":6}`, `{"id":2072,"name":"Tieu Yeu","type":19,"res_code":7}`, `{"id":2076,"name":"Ruong Dong","type":19,"res_code":8}`},
		models.TableBuff:         {`{"id":2859,"name":"Luc","buff":1}`, `{"id":2860,"name":"Kinh","buff":1}`, `{"id":2861,"name":"Trang","buff":1}`},
		models.TablePlan: {`{"id":1,"b":1,"ii":4620,"n":1,"r":1,"st":"3-1446","t":3,"ti":29}`, `{"id":2,"b":1,"ii":4624,"n":1,"r":2,"st":"3-1446","t":3,"ti":29}`,
			`{"id":3,"b":1,"ii":4617,"n":1,"r":7,"st":"3-1447","t":3,"ti":29}`, `{"id":4,"b":1,"ii":4618,"n":1,"r":3,"st":"3-1447","t":3,"ti":29}`, `{"id":5,"b":1,"ii":4619,"n":1,"r":0,"st":"3-1447","t":3,"ti":29}`,
			`{"id":6,"b":1,"ii":4618,"n":1,"r":7,"st":"3-1448","t":3,"ti":29}`, `{"id":7,"b":1,"ii":4619,"n":1,"r":1,"st":"3-1449","t":3,"ti":29}`,
			`{"id":10,"b":1,"ii":4190,"n":1,"r":0.1,"st":"2-1456","t":2,"ti":29}`, `{"id":11,"b":1,"ii":24,"n":2,"r":1,"st":"2-1456","t":2,"ti":29}`,
			`{"id":12,"b":1,"ii":24,"n":1,"r":1,"st":"2-1458","t":2,"ti":29}`, `{"id":13,"b":1,"ii":24,"n":3,"r":1,"st":"2-1457","t":2,"ti":29}`, `{"id":14,"b":1,"ii":4190,"n":5,"r":1,"st":"2-1455","t":2,"ti":29}`},
	}
	for _, id := range []int{24, 4190, 4612, 4613, 4614, 4615, 4616, 4617, 4618, 4619, 4620, 4621, 4622, 4623, 4624, 9999} {
		stack := 99
		if id == 9999 || id >= 4612 && id <= 4616 {
			stack = 1
		}
		tables[models.TableItemTemplate] = append(tables[models.TableItemTemplate], fmt.Sprintf(`{"id":%d,"name":"I%d","type":550,"stack_max":%d}`, id, id, stack))
	}
	for id := 1780; id <= 1793; id++ {
		tables[models.TableCreature] = append(tables[models.TableCreature], fmt.Sprintf(`{"id":%d,"name":"C","life":100}`, id))
	}
	for floor := 1; floor <= domain.Floors; floor++ {
		tables[models.TableMap] = append(tables[models.TableMap], fmt.Sprintf(`{"id":%d,"name":"T","safe_x":100,"safe_y":100,"pl_battle":"500,500|900,900|110,100|300,300|400,400|600,600|700,700|800,800|200,200"}`, domain.MapOf(floor)))
	}
	return tables
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, now: clock(15, 0, 0), groups: map[int64]*domaingroup.Group{}, active: map[int64]bool{},
		store: &fakeStore{rows: map[string][]*appmirage.Entry{}, done: map[string][]*appmirage.Finisher{}}, conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}}
	var chars []*domainchar.Character
	for id := int64(1); id <= 7; id++ {
		chars = append(chars, &domainchar.Character{ID: id, Name: fmt.Sprint("P", id), Level: 60, CurrentHP: 100})
	}
	chars[6].Level = 49
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	gd, log := memrepo.GameData(t, gameData()), zap.NewNop()
	b.bag, b.buffs = appitem.NewService(b.items, log), appbuff.NewService(memrepo.NewBuffs(), gd, log)
	b.bag.SetCharacterRepository(b.chars)
	b.bag.SetGameDataManager(gd)
	b.srv = rtmp.NewServer(config.RTMPConfig{}, log, nil)
	b.h = NewHandler(Deps{
		Maze: appmirage.New(appmirage.Deps{Store: b.store, Chars: b.chars, Items: b.bag, Achievements: b, Mail: b, Buffs: b.buffs, Data: gd,
			Now: func() time.Time { return b.now }, Roll: b.roll}),
		Chars: b.chars, Items: b.bag, Buffs: b.buffs, Groups: b, Battles: b, Healer: b, Scenes: b, Places: b, Data: gd,
		Lines: func() []Line { return []Line{{0, "BB 1"}, {1, "BB 2"}, {2, "BB 3"}} }, Server: b.srv})
	for _, c := range chars {
		b.connect(c.ID, domain.HomeMapID, 2)
	}
	return b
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

func (b *bench) drop(id int64) {
	conn := b.conns[id]
	b.srv.GetSceneManager().RemoveFromScene(conn.GetChannelID(), b.mapOf(id), conn.ID)
	b.srv.RemoveConnection(conn.ID)
}

func (b *bench) ctx(id int64) *rtmp.RPCContext {
	return &rtmp.RPCContext{Context: context.Background(), ConnID: uint32(id), CharacterID: strconv.FormatInt(id, 10), Connection: b.conns[id]}
}

func (b *bench) at(when time.Time) {
	b.now = when
	b.h.Tick(context.Background())
}

func (b *bench) do(id int64, funcs ...string) {
	b.t.Helper()
	for _, f := range funcs {
		if !b.h.Script(b.ctx(id), id, f) {
			b.t.Fatalf("%s not handled", f)
		}
	}
}

func (b *bench) click(id int64, spawn int) {
	b.t.Helper()
	if !b.h.Click(b.ctx(id), id, spawn) {
		b.t.Fatalf("click %d not handled", spawn)
	}
}

func (b *bench) edit(id int64, change func(*domainchar.Character)) {
	char := b.chars.Get(id)
	change(char)
	_ = b.chars.Update(context.Background(), char)
}

func (b *bench) group(ids ...int64) {
	g := &domaingroup.Group{LeaderID: ids[0]}
	for _, id := range ids {
		g.Members = append(g.Members, domaingroup.Member{CharID: id})
		b.groups[id] = g
	}
}

func (b *bench) onFloor(floor int, ids ...int64) {
	b.t.Helper()
	b.now = clock(15, 0, 0)
	for _, id := range ids {
		b.do(id, roomPrefix+"1")
		want(b.t, "in the room", b.mapOf(id), 535)
		b.TransportPlayer(id, domain.MapOf(floor), 0, 0)
	}
	b.at(clock(15, 40, 0))
}

func (b *bench) give(id int64, templateID, count int, props map[string]interface{}) int64 {
	b.t.Helper()
	it, err := b.bag.AddItemWithBindAndColor(context.Background(), id, templateID, domainitem.ItemTypeConsumable, count, true, 0)
	if err != nil {
		b.t.Fatal(err)
	}
	if props != nil {
		it = it.Clone()
		it.Properties = props
		_ = b.items.Update(context.Background(), it)
	}
	return it.ID
}

func (b *bench) use(id, itemID int64) (handled, used bool) {
	return b.h.UseItem(b.ctx(id), id, b.items.Get(itemID))
}

func (b *bench) spawn(floor, npcID int) int {
	b.t.Helper()
	for _, sp := range b.h.Maze.Spawns(floor) {
		if sp.NPCID == npcID {
			return sp.ID
		}
	}
	b.t.Fatalf("no npc %d on floor %d", npcID, floor)
	return 0
}

func (b *bench) win(id int64, floor, npcID int) {
	b.t.Helper()
	fights := len(b.stages)
	b.click(id, b.spawn(floor, npcID))
	want(b.t, "fight started", len(b.stages), fights+1)
	b.end(true)
}

func (b *bench) exp(id int64) int64 {
	start := &domainchar.Character{Level: 60}
	return b.chars.Get(id).CumulativeExp() - start.CumulativeExp()
}

func (b *bench) in(id int64) bool { return b.store.row(sunday, id).In }

func (b *bench) mapOf(id int64) int {
	m, _ := b.conns[id].GetSceneInfo()
	return m
}

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}

var errTest = errors.New("test")
