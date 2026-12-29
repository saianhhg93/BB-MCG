// Test bench of Thi Câu Cá: the real contest, item, buff and shop services over in-memory storage and spy connections.
package fishing

import (
	"context"
	"fmt"
	"sort"
	"strconv"
	"sync"
	"testing"
	"time"

	appbuff "mcgame-server/internal/application/buff"
	appfishing "mcgame-server/internal/application/fishing"
	appitem "mcgame-server/internal/application/item"
	appshop "mcgame-server/internal/application/shop"
	apptitle "mcgame-server/internal/application/title"
	domainchar "mcgame-server/internal/domain/character"
	domain "mcgame-server/internal/domain/fishing"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/config"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"
	"mcgame-server/pkg/gametime"

	"go.uber.org/zap"
)

var sunday = time.Date(2026, 1, 4, 14, 0, 0, 0, gametime.ICT)

type entry struct {
	name    string
	score   int
	at      int
	rank    int
	claimed bool
}

type fakeStore struct {
	mu     sync.Mutex
	rows   map[string]map[int64]*entry
	seq    int
	titles map[int]time.Time
	fail   error
}

func (f *fakeStore) Join(_ context.Context, season string, id int64, name string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.rows[season] == nil {
		f.rows[season] = map[int64]*entry{}
	}
	if f.rows[season][id] == nil {
		f.rows[season][id] = &entry{name: name}
	}
	return f.fail
}

func (f *fakeStore) AddScore(_ context.Context, season string, id int64, points int) (int, bool, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := f.rows[season][id]
	if f.fail != nil || row == nil || row.rank > 0 {
		return 0, false, f.fail
	}
	f.seq++
	row.score, row.at = row.score+points, f.seq
	return row.score, true, nil
}

func (f *fakeStore) Board(_ context.Context, season string, limit int) ([]appfishing.Rank, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.board(season, limit), nil
}

func (f *fakeStore) board(season string, limit int) []appfishing.Rank {
	var ids []int64
	for id, row := range f.rows[season] {
		if row.score > 0 {
			ids = append(ids, id)
		}
	}
	rows := f.rows[season]
	sort.Slice(ids, func(i, j int) bool {
		a, b := rows[ids[i]], rows[ids[j]]
		return a.score > b.score || a.score == b.score && a.at < b.at
	})
	var out []appfishing.Rank
	for i, id := range ids[:min(limit, len(ids))] {
		out = append(out, appfishing.Rank{CharacterID: id, Name: rows[id].name, Score: rows[id].score, Place: i + 1})
	}
	return out
}

func (f *fakeStore) Standing(_ context.Context, season string, id int64) (appfishing.Standing, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	row := f.rows[season][id]
	if row == nil {
		return appfishing.Standing{}, nil
	}
	st := appfishing.Standing{Joined: true, Score: row.score}
	for _, r := range f.board(season, 1000) {
		if r.CharacterID == id {
			st.Place = r.Place
		}
	}
	return st, nil
}

func (f *fakeStore) Settle(_ context.Context, season string) ([]appfishing.Rank, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, row := range f.rows[season] {
		if row.rank > 0 {
			return nil, nil
		}
	}
	all := f.board(season, 1000)
	for _, r := range all {
		f.rows[season][r.CharacterID].rank = r.Place
	}
	return all[:min(3, len(all))], nil
}

func (f *fakeStore) Claim(_ context.Context, id int64, since string) (string, int, error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	for season, rows := range f.rows {
		if row := rows[id]; season >= since && row != nil && !row.claimed && row.rank >= 1 && row.rank <= 3 {
			row.claimed = true
			return season, row.rank, nil
		}
	}
	return "", 0, nil
}

func (f *fakeStore) Unclaim(_ context.Context, season string, id int64) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.rows[season][id].claimed = false
	return nil
}

func (f *fakeStore) GrantTimedTitle(_ context.Context, _ int64, titleID int, expires time.Time) error {
	f.titles[titleID] = expires
	return nil
}

type fakeSkills struct{ level int }

func (f *fakeSkills) GetLifeSkillLevel(context.Context, int64, int) (int, error) { return f.level, nil }

type fakeTitles struct{}

func (fakeTitles) GrantTitle(_ context.Context, _ int64, id int) (apptitle.GrantResult, error) {
	return apptitle.GrantResult{TitleID: id, Titles: strconv.Itoa(id)}, nil
}

type fakeAchievements struct {
	mu   sync.Mutex
	done []int64
}

func (f *fakeAchievements) AdvanceOne(_ context.Context, _, id int64, _ int) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.done = append(f.done, id)
	return nil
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

type fakeScenes struct{ b *bench }

func (f fakeScenes) TransportPlayer(id int64, mapID, _, _ int) bool {
	conn := f.b.conns[id]
	old, _ := conn.GetSceneInfo()
	conn.SetSceneInfo(mapID, id)
	f.b.srv.GetSceneManager().MoveToScene(1, old, mapID, conn)
	return true
}

func (fakeScenes) GetSafePoint(int) (int, int) { return 920, 3730 }

type bench struct {
	t      *testing.T
	now    time.Time
	roll   func(int) int
	store  *fakeStore
	chars  *memrepo.Characters
	items  *memrepo.Items
	buffs  *appbuff.Service
	bag    *appitem.Service
	shop   appshop.ShopService
	skills *fakeSkills
	achs   *fakeAchievements
	svc    *appfishing.Service
	h      *Handler
	srv    *rtmp.Server
	conns  map[int64]*rtmp.Connection
	spies  map[int64]*spy
}

func gameTables() map[string][]string {
	items := []string{`{"id":2360,"name":"Mồi thường","type":515,"stack_max":99}`}
	for id := domain.FirstFish; id <= domain.LampID; id++ {
		kind, lasts := 515, 60
		if id <= domain.LastFish {
			kind = 508
		} else if id < domain.FirstBait {
			kind, lasts = 550, -1
		} else if id == domain.LampID {
			lasts = -1
		}
		items = append(items, fmt.Sprintf(`{"id":%d,"name":"V%d","type":%d,"t":%d,"price":10,"stack_max":99999}`, id, id, kind, lasts))
	}
	buffs := []string{`{"id":2092,"buff":1,"level":1,"code_name":"B"}`, `{"id":2401,"buff":1,"level":1,"code_name":"T"}`}
	slots := []string{`{"id":3956,"sid":90,"type":19,"item_id":1697,"p_type1":15,"p_num1":0,"is_enabled":true}`}
	for i, price := range []int{0, 30, 80, 160, 200} {
		buffs = append(buffs, fmt.Sprintf(`{"id":%d,"buff":1,"level":%d,"code_name":"B"}`, 2087+i, 2+i))
		slots = append(slots, fmt.Sprintf(`{"id":%d,"sid":90,"type":29,"item_id":%d,"p_type1":15,"p_num1":%d,"is_enabled":true}`, 3957+i, 2982+i, price))
	}
	slots = append(slots, `{"id":2001658,"sid":65,"type":29,"item_id":2981,"gold":1,"is_enabled":true}`)
	return map[string][]string{
		models.TableItemTemplate: items, models.TableBuff: buffs, models.TableShopSlot: slots,
		models.TableShop:           {`{"id":90,"is_enabled":true}`, `{"id":65,"is_enabled":true}`},
		models.TableEquiptTemplate: {`{"id":1697,"name":"Cần","type":1201,"kind":12,"position":13,"t":60,"stack_max":1}`},
		models.TableNpc:            {`{"id":1573,"name":"Đàn cá 1","type":21,"res_code":5}`},
	}
}

func newBench(t *testing.T, ids ...int64) *bench {
	t.Helper()
	b := &bench{t: t, now: sunday.Add(time.Minute), roll: func(int) int { return 0 }, skills: &fakeSkills{level: 1}, achs: &fakeAchievements{},
		store: &fakeStore{rows: map[string]map[int64]*entry{}, titles: map[int]time.Time{}},
		conns: map[int64]*rtmp.Connection{}, spies: map[int64]*spy{}}
	var chars []*domainchar.Character
	for _, id := range ids {
		chars = append(chars, &domainchar.Character{ID: id, Name: fmt.Sprint("P", id), Level: 60, Gold: 1000, GoldBind: 1000, MoneyBind: 1000, Money: 1000})
	}
	b.chars, b.items = memrepo.NewCharacters(chars...), memrepo.NewItems()
	gd, log := memrepo.GameData(t, gameTables()), zap.NewNop()
	b.buffs = appbuff.NewService(memrepo.NewBuffs(), gd, log)
	b.bag = appitem.NewService(b.items, log)
	b.bag.SetCharacterRepository(b.chars)
	b.bag.SetGameDataManager(gd)
	b.bag.SetBuffService(b.buffs)
	b.svc = appfishing.NewService(appfishing.Deps{Store: b.store, Chars: b.chars, Items: b.bag, Buffs: b.buffs, Skills: b.skills, Titles: fakeTitles{},
		Achievements: b.achs, Data: gd, Now: func() time.Time { return b.now }, Roll: func(n int) int { return b.roll(n) }})
	b.bag.SetFishingContestGate(b.svc)
	b.shop = appshop.NewService()
	b.shop.SetCharacterRepository(b.chars)
	b.shop.SetGameDataManager(gd)
	b.shop.SetItemService(b.bag)
	b.shop.SetFishingContestDesk(b.svc)
	b.srv = rtmp.NewServer(config.RTMPConfig{}, log, nil)
	scenes := fakeScenes{b}
	b.h = NewHandler(Deps{Contest: b.svc, Items: b.bag, Scenes: scenes, Places: scenes, Data: gd, Server: b.srv,
		OpenShop: func(*rtmp.RPCContext, int) error { return nil }})
	for _, id := range ids {
		conn := rtmp.NewConnection(uint32(id), nil, nil, log)
		b.spies[id] = &spy{}
		conn.SetTransport(b.spies[id])
		conn.SetChannelID(1)
		conn.SetSession("s", "a", "u")
		conn.SetCharacter(strconv.FormatInt(id, 10))
		conn.SetSceneInfo(domain.HomeMapID, id)
		b.srv.GetSceneManager().AddToScene(1, domain.HomeMapID, conn)
		b.srv.RegisterConnection(conn)
		b.conns[id] = conn
	}
	return b
}

func (b *bench) ctx(id int64) *rtmp.RPCContext {
	return &rtmp.RPCContext{Context: context.Background(), ConnID: uint32(id), CharacterID: strconv.FormatInt(id, 10), Connection: b.conns[id]}
}

func (b *bench) script(id int64, name string) { b.h.Script(b.ctx(id), id, name) }

func (b *bench) put(id int64, templateID, count int) *domainitem.Item {
	b.t.Helper()
	kind := domainitem.ItemTypeConsumable
	if templateID == domain.RodID {
		kind = domainitem.ItemTypeEquipment
	}
	it, err := b.bag.AddItemWithBindAndColor(context.Background(), id, templateID, kind, count, true, 0)
	if err != nil {
		b.t.Fatal(err)
	}
	it = b.items.Get(it.ID)
	it.Properties = map[string]interface{}{"t": strconv.FormatInt(b.now.Add(time.Hour).UnixMilli(), 10)}
	b.items.Put(it)
	return it
}

func (b *bench) wearRod(id int64) {
	rod := b.put(id, domain.RodID, 1)
	rod.SlotType, rod.SlotIndex = domainitem.SlotTypeEquipped, 13
	b.items.Put(rod)
}

func (b *bench) use(id int64, it *domainitem.Item) (map[string]interface{}, error) {
	char := b.chars.Get(id)
	_, res, err := b.bag.UseItem(context.Background(), char, it.ID, nil)
	if err == nil {
		err = b.chars.Update(context.Background(), char)
	}
	return res, err
}

func (b *bench) score(id int64) int {
	st, _ := b.svc.Standing(context.Background(), id)
	return st.Score
}

func (s *spy) Kind() string { return "rtmp" }
