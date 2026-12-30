// Test bench of Trận Chiến Achilles: the real arena, item and buff services over in-memory storage, with fake battles and connections.
// Characters 1-6 have the levels 60, 150, 62, 149, 90, 49; the lot leaves the list as it is. The contest is that of Saturday 28/03/2026.
package achilles

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appachilles "mcgame-server/internal/application/achilles"
	appbuff "mcgame-server/internal/application/buff"
	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/achilles"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var errTest = errors.New("test")

func clock(hour, minute, second int) time.Time {
	return time.Date(2026, 3, 28, hour, minute, second, 0, gametime.ICT)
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

type row struct{ match, spike int }

type bench struct {
	t        *testing.T
	now      time.Time
	rows     map[int64]*row
	attacks  map[string]int
	contests map[string]bool
	done     map[string]int
	chars    *memrepo.Characters
	items    *memrepo.Items
	groups   map[int64]*domaingroup.Group
	active   map[int64]bool
	duels    []*combatdomain.Battle
	stuck    bool
	failDB   error
	noFight  error
	h        *Handler
	srv      *rtmp.Server
	conns    map[int64]*rtmp.Connection
	spies    map[int64]*spy
}

func (b *bench) fighter(id int64) appachilles.Fighter {
	r, char := b.rows[id], b.chars.Get(id)
	return appachilles.Fighter{CharacterID: id, Name: char.Name, Level: char.Level, SpikeWins: r.spike, Total: r.match + min(r.spike, domain.SpikeWinsCap)}
}

func (b *bench) Win(_ context.Context, contest string, id int64, bySpike bool) (appachilles.Fighter, error) {
	if b.failDB != nil {
		return appachilles.Fighter{}, b.failDB
	}
	b.contests[contest] = true
	if b.rows[id] == nil {
		b.rows[id] = &row{}
	}
	if bySpike {
		b.rows[id].spike++
	} else {
		b.rows[id].match++
	}
	return b.fighter(id), nil
}

func (b *bench) Board(context.Context, string) ([]appachilles.Fighter, error) {
	var out []appachilles.Fighter
	for id := int64(1); id <= 40; id++ {
		if b.rows[id] != nil {
			out = append(out, b.fighter(id))
		}
	}
	return out, b.failDB
}

func (b *bench) Attack(_ context.Context, _ string, a, c int64, limit int) (bool, error) {
	key := fmt.Sprint(a, ">", c)
	if b.failDB != nil || b.attacks[key] >= limit {
		return false, b.failDB
	}
	b.attacks[key]++
	return true, nil
}

func (b *bench) TakeBack(_ context.Context, _ string, a, c int64) error {
	b.attacks[fmt.Sprint(a, ">", c)]--
	return nil
}

func (b *bench) AdvanceOne(_ context.Context, id, achievement int64, by int) error {
	b.done[fmt.Sprint(id, "/", achievement)] += by
	return nil
}

func (b *bench) TransportPlayer(id int64, mapID, _, _ int) bool {
	conn := b.h.conn(id)
	if conn == nil || b.stuck {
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
func (b *bench) HealFree(_ context.Context, conn *rtmp.Connection, _ int) error {
	b.edit(conn.GetCharacterID(), func(c *domainchar.Character) { c.CurrentHP = 100 })
	return nil
}

func (b *bench) StartTeamBattle(_ context.Context, red, blue []int64, mapID, channelID int) (*combatdomain.Battle, error) {
	if b.noFight != nil {
		return nil, b.noFight
	}
	battle := combatdomain.NewBattle(combatdomain.BattleTypePVP, mapID)
	battle.ID, battle.ChannelID, battle.CurrentRound = fmt.Sprint("b", len(b.duels)), channelID, 3
	for side, id := range map[combatdomain.Side]int64{combatdomain.SidePlayer: red[0], combatdomain.SideEnemy: blue[0]} {
		p := combatdomain.NewParticipant(fmt.Sprint(id), "P", side, false)
		p.EntityID, p.EntityType, p.IsAlive = id, combatdomain.ParticipantTypeCharacter, true
		battle.AddParticipant(p)
		pet := combatdomain.NewParticipant(fmt.Sprint("pet", id), "Pet", side, false)
		pet.EntityID, pet.EntityType, pet.IsAlive = 900+id, combatdomain.ParticipantTypePet, true
		battle.AddParticipant(pet)
		b.active[id] = true
		b.conns[id].SetBattleID(battle.ID)
	}
	b.duels = append(b.duels, battle)
	return battle, nil
}

func (b *bench) who(at int) string {
	out := [2]string{}
	for _, p := range b.duels[at].Participants {
		if p.EntityType == combatdomain.ParticipantTypeCharacter && p.Side == combatdomain.SidePlayer {
			out[0] = p.ID
		} else if p.EntityType == combatdomain.ParticipantTypeCharacter {
			out[1] = p.ID
		}
	}
	return out[0] + " v " + out[1]
}

func (b *bench) end(at int, winner combatdomain.Side, dead ...int64) {
	battle := b.duels[at]
	for _, id := range dead {
		battle.GetParticipant(fmt.Sprint(id)).IsAlive = false
		b.edit(id, func(c *domainchar.Character) { c.CurrentHP = 0 })
	}
	b.h.OnPVPEnd(context.Background(), battle, winner)
	for _, p := range battle.Participants {
		if p.EntityType != combatdomain.ParticipantTypeCharacter {
			continue
		}
		delete(b.active, p.EntityID)
		b.conns[p.EntityID].ClearBattle()
		b.h.AfterBattle(context.Background(), p.EntityID)
	}
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, now: clock(19, 0, 0), rows: map[int64]*row{}, attacks: map[string]int{}, contests: map[string]bool{}, done: map[string]int{},
		groups: map[int64]*domaingroup.Group{}, active: map[int64]bool{}, conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}}
	var chars []*domainchar.Character
	for i, level := range []int{60, 150, 62, 149, 90, 49} {
		chars = append(chars, &domainchar.Character{ID: int64(i + 1), Name: fmt.Sprint("P", i+1), Level: level, CurrentHP: 100, Money: 1_000_000, MoneyBind: 7})
	}
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	gd, log := memrepo.GameData(t, map[string][]string{
		models.TableItemTemplate: {`{"id":2702,"name":"Gai","type":550,"stack_max":99999}`},
		models.TableNpc:          {`{"id":1522,"name":"Quan Ly","type":1}`, `{"id":1523,"name":"Dich Chuyen","type":1}`},
	}), zap.NewNop()
	bag := appitem.NewService(b.items, log)
	bag.SetCharacterRepository(b.chars)
	bag.SetGameDataManager(gd)
	b.srv = rtmp.NewServer(config.RTMPConfig{}, log, nil)
	b.h = NewHandler(Deps{
		Arena: appachilles.New(appachilles.Deps{Store: b, Chars: b.chars, Items: bag, Achievements: b, Now: func() time.Time { return b.now }}),
		Chars: b.chars, Items: bag, Buffs: appbuff.NewService(memrepo.NewBuffs(), nil, log), Groups: b, Duels: b, Battles: b, Healer: b, Scenes: b, Places: b,
		Data: gd, Lines: func() []Line { return []Line{{4, "BB 1"}, {5, "BB 2"}} }, Shuffle: func(int, func(i, j int)) {}, Server: b.srv})
	for _, c := range chars {
		b.connect(c.ID, domain.HomeMapID, 4)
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
	mapID, _ := conn.GetSceneInfo()
	b.srv.GetSceneManager().RemoveFromScene(conn.GetChannelID(), mapID, conn.ID)
	b.srv.RemoveConnection(conn.ID)
}

func (b *bench) ctx(id int64) *rtmp.RPCContext {
	return &rtmp.RPCContext{Context: context.Background(), ConnID: uint32(id), CharacterID: strconv.FormatInt(id, 10), Connection: b.conns[id]}
}

func (b *bench) at(when time.Time) {
	b.now = when
	b.h.Tick(context.Background())
}

func (b *bench) do(id int64, f string) {
	b.t.Helper()
	if !b.h.Script(b.ctx(id), id, f) {
		b.t.Fatalf("%s not handled", f)
	}
}

func (b *bench) edit(id int64, change func(*domainchar.Character)) {
	char := b.chars.Get(id)
	change(char)
	_ = b.chars.Update(context.Background(), char)
}

func (b *bench) join(ids ...int64) *bench {
	b.t.Helper()
	for _, id := range ids {
		b.do(id, enterFunc)
		want(b.t, fmt.Sprint("map of ", id), b.mapOf(id), domain.MapID)
	}
	return b
}

func (b *bench) spikes(id int64, count int) {
	if err := b.items.Create(context.Background(), &domainitem.Item{CharacterID: id, TemplateID: domain.SpikeItem, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: 1, StackCount: count}); err != nil {
		b.t.Fatal(err)
	}
}

func (b *bench) left(id int64) int {
	n := 0
	list, _ := b.items.FindByCharacterID(context.Background(), id)
	for _, it := range list {
		n += it.StackCount
	}
	return n
}

func (b *bench) stab(a, c int64) bool { return b.h.Attack(b.ctx(a), a, c) }

func (b *bench) mapOf(id int64) int {
	m, _ := b.conns[id].GetSceneInfo()
	return m
}

func (b *bench) purse(id int64) string {
	c := b.chars.Get(id)
	return fmt.Sprint(c.ArenaPoints, "/", c.AchillesMedal)
}

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}
