// Test bench of Bang Hội Chiến: the real war and item services over in-memory storage, with fake battles, guilds and connections.
// Guild 1 has characters 11-13, guild 2 has 21-23, guild 3 has 31-33; the first of each leads its guild and its group.
package guildwar

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appguildwar "mcgame-server/internal/application/guildwar"
	appitem "mcgame-server/internal/application/item"
	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domainguild "mcgame-server/internal/domain/guild"
	domain "mcgame-server/internal/domain/guildwar"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

const warKey = "2026-03-27"

var friday = time.Date(2026, 3, 27, 0, 0, 0, 0, gametime.ICT)

func clock(hour, minute int) time.Time {
	return friday.Add(time.Duration(hour)*time.Hour + time.Duration(minute)*time.Minute)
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

type bench struct {
	t       *testing.T
	now     time.Time
	roll    func(int) int
	store   *fakeStore
	chars   *memrepo.Characters
	items   *memrepo.Items
	groups  map[int64]*domaingroup.Group
	active  map[int64]bool
	battles []*combatdomain.Battle
	started [][2][]int64
	noFight error
	noTitle error
	healed  map[int64]int
	place   map[int64][2]int
	h       *Handler
	srv     *rtmp.Server
	conns   map[int64]*rtmp.Connection
	spies   map[int64]*spy
}

func (b *bench) TransportPlayer(id int64, mapID, x, y int) bool {
	conn := b.h.conn(id)
	if conn == nil {
		return false
	}
	old, _ := conn.GetSceneInfo()
	conn.SetSceneInfo(mapID, id)
	b.srv.GetSceneManager().MoveToScene(conn.GetChannelID(), old, mapID, conn)
	b.place[id] = [2]int{x, y}
	return true
}

func (b *bench) GetSafePoint(int) (int, int) { return 1, 1 }

func (b *bench) GetGroupByMember(_ context.Context, id int64) (*domaingroup.Group, error) {
	return b.groups[id], nil
}

func (b *bench) GetGuild(_ context.Context, id int64) (*domainguild.Guild, error) {
	g := &domainguild.Guild{ID: id, Name: fmt.Sprint("G", id)}
	for charID, guildID := range b.store.guildOf {
		if guildID == id {
			g.Members = append(g.Members, &domainguild.GuildMember{CharacterID: charID, GuildID: id})
		}
	}
	return g, nil
}

func (b *bench) GetGuildByMember(ctx context.Context, id int64) (*domainguild.Guild, error) {
	if b.store.guildOf[id] == 0 {
		return nil, nil
	}
	return b.GetGuild(ctx, b.store.guildOf[id])
}

func (b *bench) AdjustMemberContribution(ctx context.Context, id int64, normal, _ int64, _ bool) (*domainguild.Guild, *domainchar.Character, error) {
	char := b.chars.Get(id)
	char.GuildContrib += int(normal)
	return nil, char, b.chars.Update(ctx, char)
}

func (b *bench) GrantTitle(_ context.Context, _ int64, titleID int) (apptitle.GrantResult, error) {
	return apptitle.GrantResult{TitleID: titleID}, b.noTitle
}

func (b *bench) IsCharacterInBattle(id int64) bool { return b.active[id] }

func (b *bench) HealFree(_ context.Context, conn *rtmp.Connection, npcID int) error {
	id := conn.GetCharacterID()
	char := b.chars.Get(id)
	char.CurrentHP = 100
	b.healed[id]++
	return b.chars.Update(context.Background(), char)
}

func (b *bench) StartTeamBattle(_ context.Context, a, d []int64, mapID, channelID int) (*combatdomain.Battle, error) {
	if b.noFight != nil {
		return nil, b.noFight
	}
	battle := combatdomain.NewBattle(combatdomain.BattleTypePVP, mapID)
	battle.ID, battle.ChannelID, battle.CurrentRound = fmt.Sprint("b", len(b.battles)), channelID, 3
	for side, team := range map[combatdomain.Side][]int64{combatdomain.SidePlayer: a, combatdomain.SideEnemy: d} {
		for i, id := range team {
			p := combatdomain.NewParticipant(fmt.Sprint(id), "P", side, false)
			p.EntityID, p.EntityType, p.IsAlive, p.Position = id, combatdomain.ParticipantTypeCharacter, true, int(side)*10+i+1
			battle.AddParticipant(p)
			b.active[id] = true
			b.conns[id].SetBattleID(battle.ID)
		}
	}
	b.battles, b.started = append(b.battles, battle), append(b.started, [2][]int64{a, d})
	return battle, nil
}

func (b *bench) finish(winner combatdomain.Side, dead ...int64) {
	b.t.Helper()
	battle := b.battles[len(b.battles)-1]
	for _, id := range dead {
		battle.GetParticipant(fmt.Sprint(id)).IsAlive = false
		char := b.chars.Get(id)
		char.CurrentHP = 0
		_ = b.chars.Update(context.Background(), char)
	}
	b.h.OnPVPEnd(context.Background(), battle, winner)
	for _, p := range battle.Participants {
		delete(b.active, p.EntityID)
		if conn := b.h.conn(p.EntityID); conn != nil {
			conn.ClearBattle()
			b.h.AfterBattle(context.Background(), p.EntityID)
		}
	}
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, now: clock(-24, 0), roll: func(int) int { return 0 }, store: newStore(), groups: map[int64]*domaingroup.Group{}, active: map[int64]bool{},
		healed: map[int64]int{}, place: map[int64][2]int{}, conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}}
	var chars []*domainchar.Character
	for guild := int64(1); guild <= 3; guild++ {
		g := &domaingroup.Group{LeaderID: guild*10 + 1}
		for id := g.LeaderID; id <= g.LeaderID+2; id++ {
			g.Members = append(g.Members, domaingroup.Member{CharID: id})
			b.groups[id], b.store.guildOf[id] = g, guild
			chars = append(chars, &domainchar.Character{ID: id, Name: fmt.Sprint("P", id), Level: 100, CurrentHP: 100})
		}
	}
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	var items []string
	for _, id := range []int{5, 964, 1085, 1191, 1192, 1367, 2085, 4658, 9999} {
		items = append(items, fmt.Sprintf(`{"id":%d,"name":"V%d","type":550,"stack_max":99}`, id, id))
	}
	gd, log := memrepo.GameData(t, map[string][]string{models.TableItemTemplate: items, models.TableNpc: {`{"id":1804,"name":"Ruong","type":25,"res_code":7}`}}), zap.NewNop()
	bag := appitem.NewService(b.items, log)
	bag.SetCharacterRepository(b.chars)
	bag.SetGameDataManager(gd)
	b.srv = rtmp.NewServer(config.RTMPConfig{}, log, nil)
	lines := []Line{{0, "BB 1"}, {1, "BB 2"}, {2, "BB 3"}}
	b.h = NewHandler(Deps{
		War: appguildwar.New(appguildwar.Deps{Store: b.store, Chars: b.chars, Items: bag, Guilds: b, Titles: b, Channels: func() []int { return []int{0, 1, 2} },
			Now: func() time.Time { return b.now }, Roll: func(n int) int { return b.roll(n) }}),
		Chars: b.chars, Items: bag, Groups: b, Guilds: b, Fights: b, Battles: b, Healer: b, Scenes: b, Places: b, Data: gd,
		Lines: func() []Line { return lines }, Server: b.srv})
	for _, c := range chars {
		b.connect(c.ID, domain.HomeMapID, 0)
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

func (b *bench) do(id int64, funcs ...string) {
	for _, f := range funcs {
		if !b.h.Script(b.ctx(id), id, f) {
			b.t.Fatalf("%s not handled", f)
		}
	}
}

func (b *bench) row(id int64) appguildwar.Fighter {
	b.store.mu.Lock()
	defer b.store.mu.Unlock()
	if f := b.store.fighters[warKey][id]; f != nil {
		return *f
	}
	return appguildwar.Fighter{}
}

func (b *bench) mapOf(id int64) int {
	m, _ := b.conns[id].GetSceneInfo()
	return m
}

func (b *bench) paired() {
	b.do(11, registerYes)
	b.do(21, registerYes)
	b.at(clock(0, 0))
}

func (b *bench) war(ids ...int64) {
	b.t.Helper()
	b.paired()
	b.at(clock(19, 45))
	for _, id := range ids {
		b.do(id, enterFunc)
		want(b.t, fmt.Sprint("map of ", id), b.mapOf(id), domain.MapID)
	}
	b.at(clock(20, 0))
}

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}
