// Test bench of Đoạt Bảo Kỳ Binh: the real hunt, item and buff services over in-memory storage, with fake battles, pets and connections.
// Characters 1-8 are level 50, 9 and 10 level 70, 11 level 39. Sides alternate Đỏ, Xanh, Đỏ... in the order of entering.
package treasurehunt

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
	apphunt "mcgame-server/internal/application/treasurehunt"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domaingroup "mcgame-server/internal/domain/group"
	domainmail "mcgame-server/internal/domain/mail"
	domainpet "mcgame-server/internal/domain/pet"
	domain "mcgame-server/internal/domain/treasurehunt"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var saturday = time.Date(2026, 3, 28, 0, 0, 0, 0, gametime.ICT)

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

type staged struct {
	roster  []int64
	enemies []appcombat.NPCTemplateData
	boss    *combatdomain.BossContext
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
	stages  []staged
	duels   []*combatdomain.Battle
	noFight error
	noMail  error
	noPet   error
	noRoom  bool
	pets    []string
	mail    []string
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
func (b *bench) GetGroupByMember(_ context.Context, id int64) (*domaingroup.Group, error) {
	return b.groups[id], nil
}
func (b *bench) IsCharacterInBattle(id int64) bool { return b.active[id] }
func (b *bench) HealFree(_ context.Context, conn *rtmp.Connection, _ int) error {
	char := b.chars.Get(conn.GetCharacterID())
	char.CurrentHP = 100
	return b.chars.Update(context.Background(), char)
}
func (b *bench) HasPetCapacity(context.Context, int64, int) (bool, error) { return !b.noRoom, nil }
func (b *bench) ContractPetsWithQuality(_ context.Context, id int64, ids []int, quality int) ([]*domainpet.Pet, error) {
	if b.noPet != nil {
		return nil, b.noPet
	}
	b.pets = append(b.pets, fmt.Sprint(id, ids, quality))
	return []*domainpet.Pet{{ID: 5, Name: "Camy"}}, nil
}
func (b *bench) SendSystemMail(_ context.Context, id int64, _, _ string, money int64, _ int, _ []domainmail.Attachment) (*domainmail.Mail, error) {
	if b.noMail != nil {
		return nil, b.noMail
	}
	b.mail = append(b.mail, fmt.Sprint(id, ":", money))
	return nil, nil
}

func (b *bench) engage(battleID string, ids []int64) {
	for _, id := range ids {
		b.active[id] = true
		b.conns[id].SetBattleID(battleID)
	}
}

func (b *bench) release(ids []int64, dead ...int64) {
	for _, id := range dead {
		char := b.chars.Get(id)
		char.CurrentHP = 0
		_ = b.chars.Update(context.Background(), char)
	}
	for _, id := range ids {
		delete(b.active, id)
		if conn := b.h.conn(id); conn != nil {
			conn.ClearBattle()
			b.h.AfterBattle(context.Background(), id)
		}
	}
}

func (b *bench) StartStageBattle(_ context.Context, roster []int64, _, _ int, enemies []appcombat.NPCTemplateData, _ bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error) {
	if b.noFight != nil {
		return nil, b.noFight
	}
	b.engage("s", roster)
	b.stages = append(b.stages, staged{roster, enemies, boss})
	return combatdomain.NewBattle(combatdomain.BattleTypePVE, domain.MapID), nil
}

func (b *bench) endStage(won bool, dead ...int64) {
	s := b.stages[len(b.stages)-1]
	b.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{StageKey: s.boss.StageKey, StageFloor: s.boss.StageFloor, BossNID: s.boss.BossNID,
		SpawnSlot: s.boss.SpawnSlot, PlayerIDs: s.roster, Won: won, EndedAt: b.now})
	b.release(s.roster, dead...)
}

func (b *bench) StartTeamBattle(_ context.Context, red, blue []int64, mapID, channelID int) (*combatdomain.Battle, error) {
	if b.noFight != nil {
		return nil, b.noFight
	}
	battle := combatdomain.NewBattle(combatdomain.BattleTypePVP, mapID)
	battle.ID, battle.ChannelID, battle.CurrentRound = fmt.Sprint("b", len(b.duels)), channelID, 3
	for side, team := range map[combatdomain.Side][]int64{combatdomain.SidePlayer: red, combatdomain.SideEnemy: blue} {
		for i, id := range team {
			p := combatdomain.NewParticipant(fmt.Sprint(id), "P", side, false)
			p.EntityID, p.EntityType, p.IsAlive, p.Position = id, combatdomain.ParticipantTypeCharacter, true, int(side)*10+i+1
			battle.AddParticipant(p)
		}
		b.engage(battle.ID, team)
	}
	b.duels = append(b.duels, battle)
	return battle, nil
}

func (b *bench) sides(at int) string {
	out := [2][]int64{}
	for _, side := range []combatdomain.Side{combatdomain.SidePlayer, combatdomain.SideEnemy} {
		for i := 1; i <= 5; i++ {
			for _, p := range b.duels[at].Participants {
				if p.Side == side && p.Position == int(side)*10+i {
					out[int(side)-int(combatdomain.SidePlayer)] = append(out[int(side)-int(combatdomain.SidePlayer)], p.EntityID)
				}
			}
		}
	}
	return fmt.Sprint(out)
}

func (b *bench) endDuel(at int, winner combatdomain.Side, dead ...int64) {
	battle := b.duels[at]
	for _, id := range dead {
		battle.GetParticipant(fmt.Sprint(id)).IsAlive = false
	}
	b.h.OnPVPEnd(context.Background(), battle, winner)
	var ids []int64
	for _, p := range battle.Participants {
		ids = append(ids, p.EntityID)
	}
	b.release(ids, dead...)
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, now: clock(19, 0, 0), roll: func(int) int { return 0 }, groups: map[int64]*domaingroup.Group{}, active: map[int64]bool{},
		store: &fakeStore{entries: map[string]map[int64]*apphunt.Entry{}, brackets: map[string]map[int]*apphunt.Standing{}},
		conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}}
	var chars []*domainchar.Character
	for id := int64(1); id <= 11; id++ {
		level := 50
		if id > 8 {
			level = 70
		}
		if id == 11 {
			level = 39
		}
		chars = append(chars, &domainchar.Character{ID: id, Name: fmt.Sprint("P", id), Level: level, CurrentHP: 100, Money: 1_000_000, MoneyBind: 7})
	}
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	gd, log := memrepo.GameData(t, map[string][]string{
		models.TableItemTemplate:   {`{"id":24,"name":"Kim","type":601,"stack_max":99}`, `{"id":5,"name":"Thang","type":504,"stack_max":99}`, `{"id":3996,"name":"Linh","type":521,"stack_max":99}`, `{"id":9999,"name":"Rac","type":550,"stack_max":1}`},
		models.TableEquiptTemplate: {`{"id":521,"name":"Nhan","kind":4,"req_level":9}`},
		models.TableCreature:       {`{"id":66,"name":"Truc Tinh","life":100}`, `{"id":1088,"name":"Camy"}`, `{"id":2192,"name":"model","life":1000,"apt_stamina":1000,"apt_strength":1000}`},
		models.TableNpc:            {`{"id":37,"name":"Do","type":19,"res_code":4}`, `{"id":38,"name":"Xanh","type":19,"res_code":5}`, `{"id":47,"name":"Su Gia","type":1,"res_code":6}`, `{"id":138,"name":"Kho","type":24,"res_code":7}`},
		models.TablePlan: {`{"id":1,"b":0,"ii":24,"n":1,"q":11,"r":0.5,"st":"5-2","t":5,"ti":29}`, `{"id":2,"b":1,"ii":5,"n":20,"r":0.03,"st":"5-2","t":5,"ti":29}`,
			`{"id":3,"b":1,"ii":521,"n":1,"q":16,"r":0.0003,"st":"5-2","t":5,"ti":19}`, `{"id":4,"b":1,"ii":1088,"n":1,"q":16,"r":0.008,"st":"5-2","t":5,"ti":12}`,
			`{"id":5,"b":0,"ii":3996,"n":1,"r":0.0005,"st":"5-2","t":5,"ti":29}`, `{"id":6,"b":0,"ii":24,"n":1,"r":0,"st":"5-2","t":5,"ti":29}`,
			`{"id":7,"b":0,"ii":777,"n":1,"r":0.9,"st":"5-2","t":5,"ti":29}`, `{"id":8,"b":0,"ii":9999,"n":1,"r":0.9,"st":"5-3","t":5,"ti":29}`},
	}), zap.NewNop()
	bag := appitem.NewService(b.items, log)
	bag.SetCharacterRepository(b.chars)
	bag.SetGameDataManager(gd)
	b.srv = rtmp.NewServer(config.RTMPConfig{}, log, nil)
	b.h = NewHandler(Deps{
		Hunt: apphunt.New(apphunt.Deps{Store: b.store, Chars: b.chars, Items: bag, Pets: b, Mail: b, Data: gd,
			Now: func() time.Time { return b.now }, Roll: func(n int) int { return b.roll(n) }}),
		Chars: b.chars, Items: bag, Buffs: appbuff.NewService(memrepo.NewBuffs(), nil, log), Groups: b, Duels: b, Battles: b, Healer: b, Scenes: b, Places: b, Data: gd,
		Lines: func() []Line { return []Line{{0, "BB 1"}, {1, "BB 2"}, {2, "BB 3"}} }, Server: b.srv})
	for _, c := range chars {
		channel := 0
		if c.ID == 9 || c.ID == 10 {
			channel = 1
		}
		b.connect(c.ID, domain.HomeMapID, channel)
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

func (b *bench) join(ids ...int64) {
	b.t.Helper()
	for _, id := range ids {
		b.do(id, enterYes)
		want(b.t, fmt.Sprint("map of ", id), b.mapOf(id), domain.MapID)
	}
}

func (b *bench) group(ids ...int64) {
	g := &domaingroup.Group{LeaderID: ids[0]}
	for _, id := range ids {
		g.Members = append(g.Members, domaingroup.Member{CharID: id})
		b.groups[id] = g
	}
}

func (b *bench) entry(id int64) apphunt.Entry { return *b.store.entries["2026-03-28"][id] }

func (b *bench) bracket(n int) *apphunt.Standing { return b.store.brackets["2026-03-28"][n] }

func (b *bench) mapOf(id int64) int {
	m, _ := b.conns[id].GetSceneInfo()
	return m
}

func (b *bench) list(channel int) map[string]interface{} {
	out := map[string]interface{}{}
	b.h.AddTo(out, domain.MapID, channel)
	return out
}

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}

var errTest = errors.New("test")
