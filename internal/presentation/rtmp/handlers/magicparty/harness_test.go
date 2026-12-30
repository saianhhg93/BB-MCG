// Test bench of Đại Tiệc Pháp Thuật: the real service and bag over in-memory storage. Characters 1-12 own 1000 gold each. It is Wednesday
// 01/04/2026, 10:00; the dice always show 0, or what the test asks for.
package magicparty

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	appitem "mcgame-server/internal/application/item"
	appmagicparty "mcgame-server/internal/application/magicparty"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domain "mcgame-server/internal/domain/magicparty"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var errTest = errors.New("test")

const today = "2026-04-01"

type saved struct {
	appmagicparty.Row
	day  string
	char int64
	game string
	at   int
}

type fakeStore struct {
	mu     sync.Mutex
	rows   []*saved
	claims map[string]bool
	fail   map[string]error
	clock  int
	limit  int
}

func (f *fakeStore) find(day string, id int64, game string) *saved {
	for _, r := range f.rows {
		if r.day == day && r.char == id && r.game == game {
			return r
		}
	}
	return nil
}

func (f *fakeStore) Load(_ context.Context, day string, id int64, game string) (*appmagicparty.Row, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if r := f.find(day, id, game); r != nil {
		row := r.Row
		return &row, f.fail["load"]
	}
	return nil, f.fail["load"]
}

func (f *fakeStore) Save(_ context.Context, day string, id int64, game string, state []byte) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.fail["save"] != nil {
		return false, f.fail["save"]
	}
	r := f.find(day, id, game)
	if r == nil {
		r = &saved{day: day, char: id, game: game}
		f.rows = append(f.rows, r)
	}
	if r.Over {
		return false, nil
	}
	r.State = state
	return true, nil
}

func (f *fakeStore) Finish(_ context.Context, day string, id int64, game string, points int, over bool) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	r := f.find(day, id, game)
	if f.fail["finish"] != nil || r == nil || r.Over == over {
		return false, f.fail["finish"]
	}
	f.clock++
	r.Points, r.Over, r.at = points, over, f.clock
	return true, nil
}

func (f *fakeStore) Board(_ context.Context, from, to string, limit int) ([]appmagicparty.Entry, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.limit = limit
	sum, last := map[int64]int{}, map[int64]int{}
	for _, r := range f.rows {
		if r.day >= from && r.day <= to && r.Over && r.Points > 0 {
			sum[r.char], last[r.char] = sum[r.char]+r.Points, max(last[r.char], r.at)
		}
	}
	var out []appmagicparty.Entry
	for id, points := range sum {
		out = append(out, appmagicparty.Entry{CharacterID: id, Name: fmt.Sprint("P", id), Points: points})
	}
	slices.SortFunc(out, func(a, b appmagicparty.Entry) int {
		return cmp.Or(cmp.Compare(b.Points, a.Points), cmp.Compare(last[a.CharacterID], last[b.CharacterID]))
	})
	return out[:min(limit, len(out))], f.fail["board"]
}

func (f *fakeStore) Claim(_ context.Context, board, from string, id int64, taken bool) (bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	key := fmt.Sprint(board, from, "/", id)
	if f.fail["claim"] != nil || f.claims[key] == taken {
		return false, f.fail["claim"]
	}
	f.claims[key] = taken
	return true, nil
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

type bench struct {
	t      *testing.T
	now    time.Time
	dice   func(int) int
	store  *fakeStore
	chars  *memrepo.Characters
	items  *memrepo.Items
	h      *Handler
	routes *rtmp.RPCDispatcher
	conns  map[int64]*rtmp.Connection
	spies  map[int64]*spy
}

func newBench(t *testing.T) *bench {
	t.Helper()
	b := &bench{t: t, now: time.Date(2026, 4, 1, 10, 0, 0, 0, gametime.ICT), dice: func(int) int { return 0 }, items: memrepo.NewItems(),
		conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}, store: &fakeStore{claims: map[string]bool{}, fail: map[string]error{}}}
	var chars []*domainchar.Character
	for id := int64(1); id <= 12; id++ {
		chars = append(chars, &domainchar.Character{ID: id, Name: fmt.Sprint("P", id), Level: 50, Gold: 1000, GoldBind: 1000, AnniversaryPoint: 7})
		conn := rtmp.NewConnection(uint32(id), nil, nil, zap.NewNop())
		b.spies[id], b.conns[id] = &spy{last: map[string]interface{}{}}, conn
		conn.SetTransport(b.spies[id])
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(strconv.FormatInt(id, 10))
		conn.SetSceneInfo(9, id)
	}
	b.chars = memrepo.NewCharacters(chars...)
	var templates []string
	for id := 5739; id <= 5758; id++ {
		templates = append(templates, fmt.Sprintf(`{"id":%d,"name":"Tui","type":550,"stack_max":99}`, id))
	}
	gd := memrepo.GameData(t, map[string][]string{models.TableItemTemplate: templates,
		models.TableNpc: {`{"id":1944,"name":"Sứ Giả Sinh Nhật","type":1,"shop_id":112,"pos_x":3060,"pos_y":1200,"res_code":2060090000001}`}})
	bag := appitem.NewService(b.items, zap.NewNop())
	bag.SetCharacterRepository(b.chars)
	bag.SetGameDataManager(gd)
	b.h = NewHandler(Deps{Bag: bag, Data: gd, Party: appmagicparty.New(appmagicparty.Deps{Store: b.store, Items: bag,
		Now: func() time.Time { return b.now }, Roll: func(n int) int { return b.dice(n) }})})
	b.routes = rtmp.NewRPCDispatcher(zap.NewNop())
	b.h.RegisterHandlers(b.routes)
	return b
}

func (b *bench) ask(id int64, method string, args ...interface{}) interface{} {
	b.t.Helper()
	res, err := b.routes.Dispatch(b.conns[id], method, args)
	if err != nil {
		b.t.Fatal(method, err)
	}
	return res
}

func (b *bench) data(method string, args ...interface{}) map[string]interface{} {
	b.t.Helper()
	res, ok := b.ask(1, method, args...).(map[string]interface{})
	if !ok {
		b.t.Fatal(method, " without data")
	}
	return res
}

func (b *bench) gold() int64 { return b.chars.Get(1).Gold }
func (b *bench) points() int { return b.chars.Get(1).AnniversaryPoint }

func (b *bench) said(text string) {
	b.t.Helper()
	if b.spies[1].count(text) == 0 {
		b.t.Fatalf("not told %q: %v", text, b.spies[1].msgs)
	}
}

func (b *bench) won(day string, id int64, points int) {
	ctx := context.Background()
	for _, game := range []string{domain.Farm, domain.Scale, domain.Cube} {
		if b.store.find(day, id, game) == nil {
			_, _ = b.store.Save(ctx, day, id, game, []byte("{}"))
			_, _ = b.store.Finish(ctx, day, id, game, points, true)
			return
		}
	}
}

func (b *bench) bag(id int64) string {
	list, _ := b.items.FindByCharacterID(context.Background(), id)
	out := ""
	for _, it := range list {
		out += fmt.Sprint(it.TemplateID, "x", it.StackCount, "/", it.IsBound, " ")
	}
	return out
}

func (b *bench) fillBag(id int64) {
	for slot := 0; slot < 400; slot++ {
		_ = b.items.Create(context.Background(), &domainitem.Item{CharacterID: id, TemplateID: 5750, ItemType: domainitem.ItemTypeConsumable, SlotType: domainitem.SlotTypeBag, SlotIndex: slot, StackCount: 99})
	}
}

func want[T comparable](t *testing.T, what string, got, expected T) {
	t.Helper()
	if got != expected {
		t.Fatalf("%s: got %v, want %v", what, got, expected)
	}
}
