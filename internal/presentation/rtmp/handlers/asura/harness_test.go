// Test bench of Đấu Trường Tu La: the real match and item services over in-memory storage, with fake battles and connections. Characters 1-5
// have the levels 90, 150, 100, 85, 79; the toss always falls on Liên Quân. The contest is that of Saturday 28/03/2026, channels 1 to 5.
package asura

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appasura "mcgame-server/internal/application/asura"
	appcombat "mcgame-server/internal/application/combat"
	appitem "mcgame-server/internal/application/item"
	domain "mcgame-server/internal/domain/asura"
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
	last map[string]interface{}
}

func (s *spy) WriteCommand(_ context.Context, method string, args []interface{}) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.msgs = append(s.msgs, method+fmt.Sprint(args))
	if len(args) > 0 {
		s.last[method] = args[0]
	}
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

func (s *spy) obj(method string) map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()
	out, _ := s.last[method].(map[string]interface{})
	return out
}

type bout struct {
	battle  *combatdomain.Battle
	enemies []appcombat.NPCTemplateData
	who     []int64
}

type bench struct {
	t       *testing.T
	now     time.Time
	store   *fakeStore
	chars   *memrepo.Characters
	items   *memrepo.Items
	groups  map[int64]*domaingroup.Group
	active  map[int64]bool
	bouts   []bout
	daily   int
	heals   int
	noFight error
	stuck   bool
	h       *Handler
	srv     *rtmp.Server
	conns   map[int64]*rtmp.Connection
	spies   map[int64]*spy
}

func (b *bench) RecordTask(_ context.Context, _ int64, task string, by int) error {
	if task == "43" {
		b.daily += by
	}
	return nil
}

func (b *bench) TransportPlayer(id int64, mapID, x, y int) bool {
	conn := b.h.conn(id)
	if conn == nil || b.stuck {
		return false
	}
	old, _ := conn.GetSceneInfo()
	if old != mapID {
		conn.SetSceneInfo(mapID, id)
		b.srv.GetSceneManager().MoveToScene(conn.GetChannelID(), old, mapID, conn)
	}
	b.edit(id, func(c *domainchar.Character) { c.PosX, c.PosY = x, y })
	return true
}
func (b *bench) GetSafePoint(int) (int, int) { return 3000, 1500 }
func (b *bench) GetGroupByMember(_ context.Context, id int64) (*domaingroup.Group, error) {
	return b.groups[id], nil
}
func (b *bench) IsCharacterInBattle(id int64) bool { return b.active[id] }
func (b *bench) HealFree(_ context.Context, conn *rtmp.Connection, _ int) error {
	b.heals++
	b.edit(conn.GetCharacterID(), func(c *domainchar.Character) { c.CurrentHP = c.MaxHP })
	return nil
}

func (b *bench) open(kind combatdomain.BattleType, channelID int, enemies []appcombat.NPCTemplateData, ids ...int64) (*combatdomain.Battle, error) {
	if b.noFight != nil {
		return nil, b.noFight
	}
	battle := combatdomain.NewBattle(kind, domain.MapID)
	battle.ID, battle.ChannelID, battle.CurrentRound = fmt.Sprint("b", len(b.bouts)), channelID, 3
	for side, id := range ids {
		p := combatdomain.NewParticipant(fmt.Sprint(id), "P", combatdomain.Side(side), false)
		p.EntityID, p.EntityType, p.IsAlive, p.MaxHP, p.CurrentHP = id, combatdomain.ParticipantTypeCharacter, true, 100, 100
		battle.AddParticipant(p)
		b.active[id] = true
		b.conns[id].SetBattleID(battle.ID)
	}
	b.bouts = append(b.bouts, bout{battle, enemies, ids})
	return battle, nil
}

func (b *bench) StartTeamBattle(_ context.Context, red, blue []int64, _, channelID int) (*combatdomain.Battle, error) {
	return b.open(combatdomain.BattleTypePVP, channelID, nil, red[0], blue[0])
}

func (b *bench) StartStageBattle(_ context.Context, roster []int64, _, channelID int, enemies []appcombat.NPCTemplateData, _ bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error) {
	battle, err := b.open(combatdomain.BattleTypePVE, channelID, enemies, roster...)
	if battle != nil {
		battle.BossCtx = boss
	}
	return battle, err
}

func (b *bench) quit(ids []int64, dead ...int64) {
	for _, id := range ids {
		if slices.Contains(dead, id) {
			b.edit(id, func(c *domainchar.Character) { c.CurrentHP = 0 })
		}
		delete(b.active, id)
		b.conns[id].ClearBattle()
		b.h.AfterBattle(context.Background(), id)
	}
}

func (b *bench) win(at int) { b.finish(at, true, 7) }

func (b *bench) finish(at int, won bool, left int, dead ...int64) {
	ctx, x := context.Background(), b.bouts[at]
	b.h.OnStageBattleEnd(ctx, appcombat.StageBattleResult{StageKey: appasura.StageKey, StageFloor: x.battle.BossCtx.StageFloor, SpawnSlot: x.battle.BossCtx.SpawnSlot,
		PlayerIDs: x.who, Won: won, LeadHP: left, EndedAt: b.now})
	b.quit(x.who, dead...)
}

func (b *bench) endDuel(at int, winner combatdomain.Side, dead ...int64) {
	x := b.bouts[at]
	for _, id := range dead {
		x.battle.GetParticipant(fmt.Sprint(id)).IsAlive = false
	}
	b.h.OnPVPEnd(context.Background(), x.battle, winner)
	b.quit(x.who, dead...)
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, now: clock(15, 30, 0), groups: map[int64]*domaingroup.Group{}, active: map[int64]bool{}, conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{},
		store: &fakeStore{fighters: map[string]map[int64]*appasura.Fighter{}, records: map[string]map[int]*appasura.Record{}}}
	var chars []*domainchar.Character
	for i, level := range []int{90, 150, 100, 85, 79} {
		chars = append(chars, &domainchar.Character{ID: int64(i + 1), Name: fmt.Sprint("P", i+1), Level: level, CurrentHP: 100, MaxHP: 100})
	}
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	var templates, npcs, creatures []string
	for id := 4751; id <= 4757; id++ {
		templates = append(templates, fmt.Sprintf(`{"id":%d,"name":"Tui","type":550,"stack_max":99}`, id))
	}
	for id := 2145; id <= 2165; id++ {
		npcs = append(npcs, fmt.Sprintf(`{"id":%d,"name":"N%d","type":28}`, id, id))
	}
	for _, id := range []int{596, 1131, 1341, 1348, 1362, 1466} {
		creatures = append(creatures, fmt.Sprintf(`{"id":%d,"name":"C%d","life":100}`, id, id))
	}
	creatures = append(creatures, `{"id":2192,"name":"model","life":100000,"apt_stamina":1000,"apt_strength":1000}`)
	gd, log := memrepo.GameData(t, map[string][]string{models.TableItemTemplate: templates, models.TableNpc: npcs, models.TableCreature: creatures}), zap.NewNop()
	bag := appitem.NewService(b.items, log)
	bag.SetCharacterRepository(b.chars)
	bag.SetGameDataManager(gd)
	b.srv = rtmp.NewServer(config.RTMPConfig{}, log, nil)
	b.h = NewHandler(Deps{
		War:   appasura.New(appasura.Deps{Store: b.store, Items: bag, Data: gd, Now: func() time.Time { return b.now }, Toss: func(int) int { return 0 }}),
		Chars: b.chars, Bag: bag, Groups: b, Duels: b, Battles: b, Healer: b, Scenes: b, Places: b, Data: gd, Daily: b,
		Closed: func(mapID int) bool { return mapID == 54 }, Server: b.srv,
		Lines: func() []Line { return []Line{{1, "BB 1"}, {2, "BB 2"}, {3, "BB 3"}, {4, "BB 4"}, {5, "BB 5"}} }})
	for _, c := range chars {
		b.connect(c.ID, domain.HomeMapID, 4)
	}
	return b
}

func (b *bench) connect(id int64, mapID, channel int) {
	conn := rtmp.NewConnection(uint32(id), nil, nil, zap.NewNop())
	b.spies[id] = &spy{last: map[string]interface{}{}}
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

func (b *bench) edit(id int64, change func(*domainchar.Character)) {
	char := b.chars.Get(id)
	change(char)
	_ = b.chars.Update(context.Background(), char)
}

func (b *bench) put(id int64, x, y int) {
	b.edit(id, func(c *domainchar.Character) { c.PosX, c.PosY = x, y })
}

func (b *bench) goTo(id int64) int {
	_, _ = b.h.GotoMap(b.ctx(id), nil)
	return b.mapOf(id)
}

func (b *bench) join(ids ...int64) *bench {
	b.t.Helper()
	for _, id := range ids {
		want(b.t, fmt.Sprint("map of ", id), b.goTo(id), domain.MapID)
	}
	return b
}

func (b *bench) hit(id int64, serial int) int {
	before := len(b.bouts)
	_, _ = b.h.PlayerVSNPC(b.ctx(id), []interface{}{float64(appasura.UnitID(0, serial))})
	return len(b.bouts) - before
}

func (b *bench) fighter(id int64) *appasura.Fighter { return b.store.fighters["2026-03-28"][id] }

func (b *bench) record() *appasura.Record { return b.store.records["2026-03-28"][0] }

func (b *bench) claim(id int64, prize appasura.Prize) string {
	_, _ = b.h.award(prize)(b.ctx(id), nil)
	list, _ := b.items.FindByCharacterID(context.Background(), id)
	out := ""
	for _, it := range list {
		out += fmt.Sprint(it.TemplateID, "x", it.StackCount, "/", it.IsBound, " ")
	}
	return out
}

func (b *bench) fillBag(id int64) {
	for slot := 0; slot < 400; slot++ {
		_ = b.items.Create(context.Background(), &domainitem.Item{CharacterID: id, TemplateID: 4753, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 99})
	}
}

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
