// FIX_68: Hồn Khí and pet rune RPCs through the real dispatcher and services, on Flash and H5. Each change reaches the
// character and the fielded pet at once, leaves the resting pet alone, and is still there after a relog.
package dress

import (
	"context"
	"testing"

	appdress "mcgame-server/internal/application/dress"
	appitem "mcgame-server/internal/application/item"
	apppet "mcgame-server/internal/application/pet"
	apprune "mcgame-server/internal/application/rune"
	appstatfeature "mcgame-server/internal/application/statfeature"
	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainquest "mcgame-server/internal/domain/quest"
	domainskill "mcgame-server/internal/domain/skill"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/infrastructure/cache"
	"mcgame-server/internal/infrastructure/rtmp"
	runehandler "mcgame-server/internal/presentation/rtmp/handlers/rune"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix68Chars struct{ *memrepo.Characters }

func (c fix68Chars) GetCharacter(ctx context.Context, id int64) (*domainchar.Character, error) {
	return c.FindByID(ctx, id)
}

func (fix68Chars) GetAppearanceCodesByClassAndGender(int, int) (string, string, string, string) {
	return "", "", "", ""
}

type fix68Runes struct{ data *gamedata.Manager }

func (r fix68Runes) GetDecoRune(id int) *apprune.RuneTemplate {
	tpl := r.data.GetDecoRune(id)
	if tpl == nil {
		return nil
	}
	return &apprune.RuneTemplate{ID: int(tpl.ID), Kind: int(tpl.Kind), NextID: int(tpl.NextID)}
}

func (fix68Runes) GetRuneChipInfo(int) *apprune.RuneChipInfo { return nil }

type fix68Skills struct{ domainskill.Repository }

func (fix68Skills) FindByCharacterID(context.Context, int64) ([]*domainskill.CharacterSkill, error) {
	return nil, nil
}

type fix68Quests struct{ domainquest.Repository }

func (fix68Quests) FindAllByCharacter(context.Context, int64) ([]*domainquest.QuestProgress, error) {
	return nil, nil
}

type fix68Bench struct {
	wire  *fix57Wire
	conn  *rtmp.Connection
	rpc   *rtmp.RPCDispatcher
	cache *cache.PlayerCache
	pets  *apppet.Service
	items *appitem.Service
	deco  *appdress.DecoHoleService
	runes *apprune.Service
}

func newFix68Bench(t *testing.T, kind string) *fix68Bench {
	t.Helper()
	log := zap.NewNop()
	data := memrepo.DecoGameData(t)
	chars := fix68Chars{memrepo.NewCharacters(&domainchar.Character{ID: 10, Level: 50, Gold: 10_000, DecoSilver: 900_000_000, MoneyBind: 900_000_000_000})}
	features := memrepo.NewStatFeatures()
	itemRepo := memrepo.NewItems()
	store := memrepo.NewPets(
		&domainpet.Pet{ID: 101, CharacterID: 10, Level: 50, GrowRate: 1, Life: 10000, CurrentHP: 100, Property: map[string]interface{}{"state": 1}},
		&domainpet.Pet{ID: 102, CharacterID: 10, Level: 50, GrowRate: 1, Life: 10000, CurrentHP: 100, Property: map[string]interface{}{"state": 3}},
	)
	b := &fix68Bench{wire: &fix57Wire{fix49Wire: fix49Wire{kind: kind}}, rpc: rtmp.NewRPCDispatcher(log)}
	b.cache = cache.NewPlayerCache(chars, itemRepo, fix68Skills{}, store, fix68Quests{}, nil, log)
	b.relog(t)

	stats := appstatfeature.NewService(features, log)
	stats.SetGameDataManager(data)
	b.items = appitem.NewService(itemRepo, log)
	b.items.SetCharacterBonusProvider(stats)
	b.pets = apppet.NewService(cache.NewCachedPetRepository(b.cache, store), log)
	b.pets.SetGameDataManager(data)
	b.pets.SetFeatureBonusProvider(stats)
	b.deco = appdress.NewDecoHoleService(features, chars, data, log)
	b.runes = apprune.NewService(features, log)
	b.runes.SetDecoRuneSlotWriter(b.deco)
	b.runes.SetRuneGameData(fix68Runes{data})

	h := NewHandler(nil, chars, b.items, rtmp.NewSceneManager(), log)
	h.SetDecoHoleService(b.deco)
	h.SetPetService(b.pets)
	h.RegisterHandlers(b.rpc)
	rh := runehandler.NewHandler(b.runes, log)
	rh.SetCharacterService(chars)
	rh.SetItemService(b.items)
	rh.SetPetService(b.pets)
	rh.RegisterHandlers(b.rpc)

	b.conn = rtmp.NewConnection(1, nil, nil, log)
	b.conn.SetProtocol(kind)
	b.conn.SetTransport(b.wire)
	b.conn.SetCharacter("10")
	return b
}

func (b *fix68Bench) relog(t *testing.T) {
	t.Helper()
	if err := b.cache.SaveAndEvict(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
	if _, err := b.cache.LoadPlayer(context.Background(), 10); err != nil {
		t.Fatal(err)
	}
}

func (b *fix68Bench) call(t *testing.T, rpc string, args ...interface{}) {
	t.Helper()
	b.wire.sent = nil
	if reply, err := b.rpc.Dispatch(b.conn, rpc, args); err != nil || reply == nil {
		t.Fatalf("%s: reply %v err %v", rpc, reply, err)
	}
}

func (b *fix68Bench) sheet(t *testing.T, petID int64) [4]int {
	t.Helper()
	list, err := b.pets.GetPetList(context.Background(), 10)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range list {
		if p.ID == petID {
			return fix68Sheet(p.Property)
		}
	}
	t.Fatalf("pet %d missing", petID)
	return [4]int{}
}

func fix68Sheet(prop map[string]interface{}) [4]int {
	var out [4]int
	for i, key := range []string{"finalHp", "finalAttack", "finalMAttack", "finalSpeed"} {
		out[i], _ = prop[key].(int)
	}
	return out
}

func (b *fix68Bench) char() [4]int {
	flat := b.items.AggregateEquipmentStats(context.Background(), 10).Flat
	return [4]int{flat[domainchar.PropMaxHP], flat[domainchar.PropAttack], flat[domainchar.PropMagicAttack], flat[domainchar.PropSpeed]}
}

func (b *fix68Bench) pushed(t *testing.T) [4]int {
	t.Helper()
	sheet, updates, own := [4]int{}, 0, false
	for _, call := range b.wire.sent {
		switch call.method {
		case "onUpdatePet":
			if call.args[0] != float64(101) {
				t.Fatalf("pushed another pet: %v", call.args)
			}
			updates++
		case "onRefreshPetProp":
			payload := call.args[0].(map[string]interface{})
			if payload["id"] != int64(101) {
				t.Fatalf("pushed another pet: %v", payload["id"])
			}
			sheet = fix68Sheet(payload["s"].(map[string]interface{}))
		case "onInitViewProp":
			own = true
		}
	}
	if updates == 0 || !own {
		t.Fatalf("onUpdatePet x%d, own stats %v", updates, own)
	}
	return sheet
}

func fix68Plus(base [4]int, add [4]int) [4]int {
	for i := range base {
		base[i] += add[i]
	}
	return base
}

func TestFIX68_EnhancingAndPetRunesReachTheFieldedPet(t *testing.T) {
	for _, kind := range []string{"rtmp", "ws"} {
		t.Run(kind, func(t *testing.T) {
			ctx := context.Background()
			b := newFix68Bench(t, kind)
			fielded, resting := b.sheet(t, 101), b.sheet(t, 102)
			expect := func(step string, own, pet [4]int) {
				t.Helper()
				if got := b.char(); got != own {
					t.Fatalf("%s: character %v want %v", step, got, own)
				}
				if got, want := b.pushed(t), fix68Plus(fielded, pet); got != want {
					t.Fatalf("%s: pushed pet %v want %v", step, got, want)
				}
				if got := b.sheet(t, 102); got != resting {
					t.Fatalf("%s: resting pet %v want %v", step, got, resting)
				}
			}

			for i := 0; ; i++ {
				b.call(t, "addDecoHoleLevelTenTimes", float64(2))
				state, err := b.deco.GetDecoHoleState(ctx, 10)
				if err != nil || i > 500 {
					t.Fatalf("level 50 not reached: %v", err)
				}
				if state.Positions[2].Hid == 104 {
					break
				}
			}
			light := [4]int{7500, 1875, 1500, 750}
			expect("Thánh Quang Lv50", light, light)

			for {
				b.call(t, "addDecoHoleLevel", float64(1))
				if state, _ := b.deco.GetDecoHoleState(ctx, 10); state.Positions[1].Hid == 5 {
					break
				}
			}
			both := fix68Plus(light, [4]int{27, 7, 5, 3})
			expect("Hoàng Quan Lv1", both, both)

			if err := b.runes.SaveRuneBag(ctx, 10, apprune.RuneBag{PetBag: map[string]apprune.RuneSlot{"0": {N: 1, R: 800}}}); err != nil {
				t.Fatal(err)
			}
			b.call(t, "runeSet", float64(0), float64(2), float64(apprune.BagTypePet), float64(2))
			withRune := fix68Plus(both, [4]int{15000})
			expect("pet rune in", both, withRune)

			full, err := b.pets.GetActivePet(ctx, 10)
			if err != nil {
				t.Fatal(err)
			}
			full.CurrentHP = full.MaxHP
			if err := b.pets.Save(ctx, full); err != nil {
				t.Fatal(err)
			}
			b.relog(t)
			after, err := b.pets.GetActivePet(ctx, 10)
			if err != nil || after.CurrentHP != full.MaxHP || fix68Sheet(after.Property) != fix68Plus(fielded, withRune) {
				t.Fatalf("relog: %d/%d HP, sheet %v, err %v", after.CurrentHP, full.MaxHP, fix68Sheet(after.Property), err)
			}

			b.call(t, "runeRemove", float64(2), float64(-1), float64(apprune.BagTypePet), float64(2))
			expect("pet rune out", both, both)

			b.call(t, "activeDecoShow", float64(2), float64(2))
			shown := fix68Plus(both, [4]int{0, 65, 65})
			expect("appearance", shown, shown)
		})
	}
}
