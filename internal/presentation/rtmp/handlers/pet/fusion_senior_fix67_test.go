// FIX_67 contract tests: seniorPetJoin decoded from the AMF0 bytes of Flash (ECMA array) and H5 (strict array), the
// callbacks of both outcomes, the state after a relog through the player cache, and petJoin with four material pets.
package pet

import (
	"bytes"
	"context"
	"encoding/binary"
	"math"
	"reflect"
	"strconv"
	"sync"
	"testing"

	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	domainchar "mcgame-server/internal/domain/character"
	domainitem "mcgame-server/internal/domain/item"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/rtmp"

	amf0 "github.com/yutopp/go-amf0"
	"go.uber.org/zap"
)

type fix67Call struct {
	method string
	args   []interface{}
}

type fix67Transport struct {
	petHBTransport
	callMu sync.Mutex
	calls  []fix67Call
}

func (t *fix67Transport) WriteCommand(_ context.Context, m string, a []interface{}) error {
	t.callMu.Lock()
	defer t.callMu.Unlock()
	t.calls = append(t.calls, fix67Call{m, a})
	return nil
}

func (t *fix67Transport) WriteCommandSync(ctx context.Context, m string, a []interface{}) error {
	return t.WriteCommand(ctx, m, a)
}

func (t *fix67Transport) find(method string) []fix67Call {
	t.callMu.Lock()
	defer t.callMu.Unlock()
	var out []fix67Call
	for _, call := range t.calls {
		if call.method == method {
			out = append(out, call)
		}
	}
	return out
}

type fix67ItemStore struct {
	fix41ItemRepo
}

func (r *fix67ItemStore) FindByCharacterID(ctx context.Context, id int64) ([]*domainitem.Item, error) {
	return r.FindByCharacterAndSlotType(ctx, id, domainitem.SlotTypeBag)
}

func (r *fix67ItemStore) Update(_ context.Context, it *domainitem.Item) error {
	r.items[it.ID] = it.Clone()
	return nil
}

type fix67SkillStore struct{ domainskill.Repository }

func (fix67SkillStore) FindByCharacterID(context.Context, int64) ([]*domainskill.CharacterSkill, error) {
	return nil, nil
}

type fix67QuestStore struct{ domainquest.Repository }

func (fix67QuestStore) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

func decodeFusionIDs(t *testing.T, h5 bool, ids []int64) interface{} {
	t.Helper()
	var b bytes.Buffer
	number := func(id int64) {
		b.WriteByte(byte(amf0.MarkerNumber))
		_ = binary.Write(&b, binary.BigEndian, math.Float64bits(float64(id)))
	}
	if h5 {
		b.WriteByte(byte(amf0.MarkerStrictArray))
		_ = binary.Write(&b, binary.BigEndian, uint32(len(ids)))
		for _, id := range ids {
			number(id)
		}
	} else {
		b.WriteByte(byte(amf0.MarkerEcmaArray))
		_ = binary.Write(&b, binary.BigEndian, uint32(len(ids)))
		for i, id := range ids {
			key := strconv.Itoa(i)
			_ = binary.Write(&b, binary.BigEndian, uint16(len(key)))
			b.WriteString(key)
			number(id)
		}
		b.Write([]byte{0, 0, byte(amf0.MarkerObjectEnd)})
	}
	var out interface{}
	if err := amf0.NewDecoder(&b).Decode(&out); err != nil {
		t.Fatal(err)
	}
	return out
}

type fix67Bench struct {
	store  *fix35MemPetRepo
	items  *fix67ItemStore
	cache  *cache.PlayerCache
	tr     *fix67Transport
	conn   *rtmp.Connection
	d      *rtmp.RPCDispatcher
	petIDs []int64
}

func newFix67Bench(t *testing.T, h5 bool, grow float64, subs, pills, roll int) *fix67Bench {
	t.Helper()
	b := &fix67Bench{
		store: &fix35MemPetRepo{pets: map[int64]*domainpet.Pet{}},
		items: &fix67ItemStore{fix41ItemRepo{items: map[int64]*domainitem.Item{}}},
		tr:    &fix67Transport{},
	}
	for i := 0; i <= subs; i++ {
		id := int64(900 - i)
		b.store.pets[id] = &domainpet.Pet{ID: id, CharacterID: 20, TemplateID: 2246, Name: "Pet", Level: 10, GrowRate: grow, Property: map[string]interface{}{}}
		b.petIDs = append(b.petIDs, id)
	}
	b.items.items[70] = &domainitem.Item{ID: 70, CharacterID: 20, TemplateID: 3014, ItemType: domainitem.ItemTypeMaterial, SlotType: domainitem.SlotTypeBag, SlotIndex: 3, StackCount: pills}
	chars := &petHBCharRepo{char: &domainchar.Character{ID: 20}}
	b.cache = cache.NewPlayerCache(chars, b.items, fix67SkillStore{}, b.store, fix67QuestStore{}, nil, zap.NewNop())
	b.relog(t)
	itemRepo := cache.NewCachedItemRepository(b.cache, b.items)
	itemSvc := appitem.NewService(itemRepo, zap.NewNop())
	itemSvc.SetCharacterRepository(chars)
	svc := apppet.NewService(cache.NewCachedPetRepository(b.cache, b.store), zap.NewNop())
	svc.SetCharacterRepository(chars)
	svc.SetItemRepository(itemRepo)
	svc.SetItemService(itemSvc)
	svc.SetFusionRollFunc(func(n int) int { return min(roll, n-1) })
	b.d = rtmp.NewRPCDispatcher(zap.NewNop())
	NewHandler(svc, nil, zap.NewNop()).RegisterHandlers(b.d)
	b.conn = rtmp.NewConnection(1, nil, nil, zap.NewNop())
	if h5 {
		b.conn.SetProtocol("ws")
	}
	b.conn.SetTransport(b.tr)
	b.conn.SetCharacter("20")
	return b
}

func (b *fix67Bench) relog(t *testing.T) {
	t.Helper()
	if err := b.cache.SaveAndEvict(context.Background(), 20); err != nil {
		t.Fatal(err)
	}
	if _, err := b.cache.LoadPlayer(context.Background(), 20); err != nil {
		t.Fatal(err)
	}
}

func (b *fix67Bench) assertDeletedPets(t *testing.T) {
	t.Helper()
	var deleted []int64
	for _, call := range b.tr.find("onDelPet") {
		deleted = append(deleted, int64(call.args[0].(float64)))
	}
	if !reflect.DeepEqual(deleted, b.petIDs[1:]) {
		t.Fatalf("onDelPet=%v want %v", deleted, b.petIDs[1:])
	}
}

func TestFIX67_SeniorPetJoinFlashAndH5(t *testing.T) {
	cases := []struct {
		name              string
		grow              float64
		subs, pills, roll int
		success           bool
		left              int
	}{
		{"blue success", 1.5, 10, 5, 99, true, 4},
		{"purple success uses the stack up", 1.9, 16, 32, 99, true, 0},
		{"purple failure", 1.9, 12, 30, 99, false, 6},
	}
	for _, h5 := range []bool{false, true} {
		for _, tc := range cases {
			t.Run(tc.name+" h5="+strconv.FormatBool(h5), func(t *testing.T) {
				b := newFix67Bench(t, h5, tc.grow, tc.subs, tc.pills, tc.roll)
				raw, err := b.d.Dispatch(b.conn, "seniorPetJoin", []interface{}{decodeFusionIDs(t, h5, b.petIDs)})
				res, _ := raw.(map[string]interface{})
				if err != nil || res["flag"] != tc.success || res["pid"] != b.petIDs[0] {
					t.Fatalf("res=%v err=%v calls=%v", raw, err, b.tr.calls)
				}
				b.assertDeletedPets(t)
				method, want := "onUpChaSlotStackNum", []interface{}{float64(70), float64(tc.left)}
				if tc.left == 0 {
					method, want = "onDelCharactorSlot", []interface{}{float64(70)}
				}
				if calls := b.tr.find(method); len(calls) != 1 || !reflect.DeepEqual(calls[0].args[:len(want)], want) {
					t.Fatalf("%s=%v want %v", method, calls, want)
				}
				if got := len(b.tr.find("onUpdatePet")) > 0; got != tc.success {
					t.Fatalf("onUpdatePet sent=%v success=%v", got, tc.success)
				}
				if len(b.tr.find("onSystemMidMsgOrNote")) != 1 {
					t.Fatal("result message missing")
				}
				b.relog(t)
				color := domainpet.ColorByGrowRate(tc.grow)
				if tc.success {
					color++
				}
				data := b.cache.GetPlayer(20)
				if pets := data.GetPets(); len(pets) != 1 || pets[0].ID != b.petIDs[0] || domainpet.ColorByGrowRate(pets[0].GrowRate) != color {
					t.Fatalf("after relog pets=%+v want colour %d", pets, color)
				}
				if it := data.GetItem(70); (it == nil) != (tc.left == 0) || it != nil && it.StackCount != tc.left {
					t.Fatalf("after relog pill=%+v want %d", it, tc.left)
				}
			})
		}
	}
}

func TestFIX67_SeniorPetJoinRefusalAnswersNull(t *testing.T) {
	for _, h5 := range []bool{false, true} {
		b := newFix67Bench(t, h5, 1.9, 4, 7, 0)
		for name, arg := range map[string]interface{}{
			"too few pills": decodeFusionIDs(t, h5, b.petIDs),
			"empty list":    decodeFusionIDs(t, h5, nil),
			"broken id":     []interface{}{float64(900), "x", float64(898), float64(897), float64(896)},
		} {
			b.tr.calls = nil
			res, err := b.d.Dispatch(b.conn, "seniorPetJoin", []interface{}{arg})
			if err != nil || res != nil || len(b.tr.calls) != 1 || b.tr.calls[0].method != "onSystemMidMsg" {
				t.Fatalf("h5=%v %s: res=%v err=%v calls=%v", h5, name, res, err, b.tr.calls)
			}
		}
		if data := b.cache.GetPlayer(20); len(data.GetPets()) != 5 || data.GetItem(70).StackCount != 7 {
			t.Fatalf("h5=%v refusal changed the player", h5)
		}
	}
}

func TestFIX67_NormalPetJoinStillTakesFourPetsAndNoPill(t *testing.T) {
	for _, h5 := range []bool{false, true} {
		for _, roll := range []int{0, 99} {
			b := newFix67Bench(t, h5, 1.5, 4, 5, roll)
			args := make([]interface{}, 0, 5)
			for _, id := range b.petIDs {
				args = append(args, float64(id))
			}
			raw, err := b.d.Dispatch(b.conn, "petJoin", args)
			res, _ := raw.(map[string]interface{})
			if err != nil || res["flag"] != (roll == 0) {
				t.Fatalf("h5=%v roll=%d res=%v err=%v", h5, roll, raw, err)
			}
			b.assertDeletedPets(t)
			b.relog(t)
			if data := b.cache.GetPlayer(20); len(data.GetPets()) != 1 || data.GetItem(70).StackCount != 5 {
				t.Fatalf("h5=%v roll=%d pets or pills wrong", h5, roll)
			}
		}
	}
}
