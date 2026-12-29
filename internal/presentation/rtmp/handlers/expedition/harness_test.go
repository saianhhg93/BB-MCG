// Test bench of Viễn Chinh Vô Ưu: the real service, bag and attempt store over in-memory storage, with fake battles and connections.
package expedition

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
	appexpedition "mcgame-server/internal/application/expedition"
	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/application/stagerun"
	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	domain "mcgame-server/internal/domain/expedition"
	domaingroup "mcgame-server/internal/domain/group"
	domainmail "mcgame-server/internal/domain/mail"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var (
	opening = time.Date(2026, 3, 6, 12, 0, 0, 0, gametime.ICT)
	errDown = errors.New("db down")
	home    = domain.EventAt(opening).HomeArea()
)

type fakeStore struct {
	mu     sync.Mutex
	holds  map[string][]appexpedition.Hold
	scores map[string]map[int64]map[int]*appexpedition.Score
	claims map[string]bool
	fail   error
}

func (f *fakeStore) Holds(_ context.Context, event string) ([]appexpedition.Hold, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]appexpedition.Hold(nil), f.holds[event]...), f.fail
}

func (f *fakeStore) Capture(_ context.Context, event string, area, fort int, team []appexpedition.Hold, _ time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail != nil {
		return false, f.fail
	}
	first := true
	for _, h := range f.holds[event] {
		if h.Area == area && h.Fort == fort {
			first = false
			if h.LeftAt == nil {
				return false, nil
			}
		}
	}
	for _, h := range team {
		h.First = first
		f.holds[event] = append(f.holds[event], h)
	}
	return true, nil
}

func (f *fakeStore) GiveUp(_ context.Context, event string, area, fort int, id int64, at time.Time) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, h := range f.holds[event] {
		if h.Area == area && h.Fort == fort && h.CharID == id && h.LeftAt == nil && f.fail == nil {
			f.holds[event][i].LeftAt = &at
			return true, nil
		}
	}
	return false, f.fail
}

func (f *fakeStore) AddScore(_ context.Context, event string, area int, ids []int64, won bool) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.scores[event] == nil {
		f.scores[event] = map[int64]map[int]*appexpedition.Score{}
	}
	for _, id := range ids {
		if f.scores[event][id] == nil {
			f.scores[event][id] = map[int]*appexpedition.Score{}
		}
		if f.scores[event][id][area] == nil {
			f.scores[event][id][area] = &appexpedition.Score{Area: area}
		}
		if won {
			f.scores[event][id][area].Wins++
		} else {
			f.scores[event][id][area].Losses++
		}
	}
	return f.fail
}

func (f *fakeStore) Scores(_ context.Context, event string, id int64) ([]appexpedition.Score, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var out []appexpedition.Score
	for _, s := range f.scores[event][id] {
		out = append(out, *s)
	}
	return out, f.fail
}

func (f *fakeStore) Claim(_ context.Context, event string, id int64, kind string) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := fmt.Sprint(event, id, kind)
	if f.fail != nil || f.claims[key] {
		return false, f.fail
	}
	f.claims[key] = true
	return true, nil
}

func (f *fakeStore) Unclaim(_ context.Context, event string, id int64, kind string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	delete(f.claims, fmt.Sprint(event, id, kind))
	return nil
}

type recorder struct {
	mu     sync.Mutex
	stones []string
	mails  []int
	full   bool
}

func (r *recorder) GrantStone(_ context.Context, _ int64, page, level, prop int) (string, map[string]interface{}, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.full {
		return "", nil, errors.New("bag full")
	}
	r.stones = append(r.stones, fmt.Sprint(page, "/", level, "/", prop))
	return "Đá Thử", map[string]interface{}{"a": 1}, nil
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

func (s *spy) saw(text string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return strings.Contains(strings.Join(s.msgs, "\n"), text)
}

func (s *spy) got(method string) dict {
	s.mu.Lock()
	defer s.mu.Unlock()
	out, _ := s.last[method].(map[string]interface{})
	return out
}

type bench struct {
	t      *testing.T
	now    time.Time
	roll   func(int) int
	store  *fakeStore
	rec    *recorder
	groups fakeGroups
	chars  *memrepo.Characters
	items  *memrepo.Items
	h      *Handler
	conns  map[int64]*rtmp.Connection
	spies  map[int64]*spy
	mu     sync.Mutex
	log    []started
	broken error
}

func (b *bench) ResolveStageRoster(ctx context.Context, id int64, _ int) (bool, bool, bool, []*domainchar.Character, error) {
	g := b.groups[id]
	ids := []int64{id}
	if g != nil {
		if g.LeaderID != id {
			return true, false, false, nil, nil
		}
		ids = nil
		for _, m := range g.Members {
			ids = append(ids, m.CharID)
		}
	}
	var out []*domainchar.Character
	for _, one := range ids {
		c, err := b.chars.GetByID(ctx, one)
		if err != nil {
			return false, false, false, nil, err
		}
		out = append(out, c)
	}
	return g != nil, g != nil, false, out, nil
}

func (b *bench) StartStageBattle(_ context.Context, roster []int64, _, _ int, enemies []appcombat.NPCTemplateData, _ bool, boss *combatdomain.BossContext) (*combatdomain.Battle, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.broken != nil {
		return nil, b.broken
	}
	for _, id := range roster {
		b.conns[id].SetBattleID("b")
	}
	b.log = append(b.log, started{roster, enemies, boss})
	return nil, nil
}

func (b *bench) IsCharacterInBattle(id int64) bool { return b.conns[id].IsInBattle() }

func tables() map[string][]string {
	out := map[string][]string{
		models.TableMap: {`{"id":9,"name":"Thành","copy_flag":0}`, `{"id":47,"name":"Phó bản","copy_flag":1}`, `{"id":110,"name":"PvP","copy_flag":0}`},
	}
	for id := 100; id <= 105; id++ {
		out[models.TableItemTemplate] = append(out[models.TableItemTemplate], fmt.Sprintf(`{"id":%d,"name":"V%d","type":550,"stack_max":99}`, id, id))
	}
	for _, id := range []int{4179, 4181, 9999} {
		out[models.TableItemTemplate] = append(out[models.TableItemTemplate], fmt.Sprintf(`{"id":%d,"name":"V%d","type":550,"stack_max":99}`, id, id))
	}
	for id := 1491; id <= 1640; id++ {
		out[models.TableCreature] = append(out[models.TableCreature], fmt.Sprintf(`{"id":%d,"name":"C%d"}`, id, id))
	}
	out[models.TableCreature] = append(out[models.TableCreature], `{"id":2192,"name":"model","life":1000,"apt_stamina":1000,"apt_strength":1000}`)
	plan := func(id, item, count int, rate float64, st string, kind int) {
		out[models.TablePlan] = append(out[models.TablePlan], fmt.Sprintf(`{"id":%d,"ii":%d,"n":%d,"r":%g,"st":"%s","t":%d,"b":1}`, id, item, count, rate, st, kind))
	}
	for kind := 1; kind <= domain.Kinds; kind++ {
		plan(kind*10, 100+kind, kind, 1, fmt.Sprintf("3-140%d", kind+1), 3)
		plan(kind*10+1, 100, 9, 0.5, fmt.Sprintf("3-140%d", kind+1), 3)
	}
	for page := 1; page <= 4; page++ {
		for level := 1; level <= 3; level++ {
			id := page*100 + level
			plan(id, id, 1, 1, fmt.Sprintf("14-%d-%d", level, page), 14)
			out[models.TablePetTalent] = append(out[models.TablePetTalent], fmt.Sprintf(`{"id":%d,"name":"S","prop_type":7,"lv":%d}`, id, level))
		}
	}
	return out
}

func newBench(t *testing.T, group int, solo ...int64) *bench {
	t.Helper()
	b := &bench{t: t, now: opening.Add(time.Minute), roll: func(int) int { return 0 }, rec: &recorder{}, groups: fakeGroups{},
		store: &fakeStore{holds: map[string][]appexpedition.Hold{}, scores: map[string]map[int64]map[int]*appexpedition.Score{}, claims: map[string]bool{}},
		conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}}
	g := &domaingroup.Group{LeaderID: 1}
	for id := int64(1); id <= int64(group); id++ {
		g.Members = append(g.Members, domaingroup.Member{CharID: id})
		b.groups[id] = g
		solo = append(solo, id)
	}
	var chars []*domainchar.Character
	for _, id := range solo {
		chars = append(chars, &domainchar.Character{ID: id, Name: fmt.Sprint("P", id), Level: 100, CurrentHP: 100, Gold: 1000})
	}
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	gd, log := memrepo.GameData(t, tables()), zap.NewNop()
	bag := appitem.NewService(b.items, log)
	bag.SetCharacterRepository(b.chars)
	bag.SetGameDataManager(gd)
	srv := rtmp.NewServer(config.RTMPConfig{}, log, nil)
	b.h = NewHandler(Deps{Chars: b.chars, Items: bag, Groups: b.groups, Battles: b, Data: gd, Server: srv, War: appexpedition.New(appexpedition.Deps{
		Store: b.store, Chars: b.chars, Items: bag, Attempts: stagerun.NewStateStore(memrepo.NewFeatures()), Stones: b.rec, Mail: b.rec, Data: gd,
		Portrait: func(int, int) int64 { return 4130220000324 }, Now: func() time.Time { return b.now }, Roll: func(n int) int { return b.roll(n) },
	})})
	for _, id := range solo {
		conn := rtmp.NewConnection(uint32(id), nil, nil, log)
		b.spies[id] = &spy{last: map[string]interface{}{}}
		conn.SetTransport(b.spies[id])
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(strconv.FormatInt(id, 10))
		conn.SetSceneInfo(9, id)
		srv.RegisterConnection(conn)
		b.conns[id] = conn
	}
	return b
}

func (b *bench) ctx(id int64) *rtmp.RPCContext {
	return &rtmp.RPCContext{Context: context.Background(), ConnID: uint32(id), CharacterID: strconv.FormatInt(id, 10), Connection: b.conns[id]}
}

func (b *bench) attack(id int64, area, fort int, boss bool) bool {
	b.t.Helper()
	before := len(b.log)
	if _, err := b.h.Fight(b.ctx(id), []interface{}{float64(area), float64(fort), true, boss}); err != nil {
		b.t.Fatal(err)
	}
	return len(b.log) > before
}

func (b *bench) end(at int, won bool) {
	b.t.Helper()
	last := b.log[at]
	b.h.OnStageBattleEnd(context.Background(), appcombat.StageBattleResult{StageKey: last.boss.StageKey, StageFloor: last.boss.StageFloor,
		BossNID: last.boss.BossNID, SpawnSlot: last.boss.SpawnSlot, PlayerIDs: last.roster, Won: won, EndedAt: b.now})
	for _, id := range last.roster {
		b.conns[id].ClearBattle()
		b.h.AfterBattle(context.Background(), id)
	}
}

func (b *bench) win(id int64, area, fort int, boss bool) {
	b.t.Helper()
	if !b.attack(id, area, fort, boss) {
		b.t.Fatalf("no battle at %d/%d: %v", area, fort, b.spies[id].msgs)
	}
	b.end(len(b.log)-1, true)
}

func (b *bench) hold(id int64, area, from, to int) {
	event := domain.EventAt(b.now).Key()
	for fort := from; fort <= to; fort++ {
		_, _ = b.store.Capture(context.Background(), event, area, fort, []appexpedition.Hold{{Area: area, Fort: fort, CharID: id, Name: "X", Leader: true, TakenAt: b.now}}, b.now)
	}
}

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}

func (b *bench) set(id int64, edit func(c *domainchar.Character)) {
	b.t.Helper()
	c := b.chars.Get(id)
	edit(c)
	if err := b.chars.Update(context.Background(), c); err != nil {
		b.t.Fatal(err)
	}
}
