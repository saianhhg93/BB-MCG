// FIX_57 regression tests on Flash and H5: all 66 Mật Bảo scrolls teach their recipe through useItem and useMultiItem,
// and the rune and Bí Ngân bags of the shipped seed fill the rune bag and the currencies.
package item

import (
	"context"
	"fmt"
	"testing"

	appmystre "mcgame-server/internal/application/mysterytreasure"
	apprune "mcgame-server/internal/application/rune"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/testsupport/giftseed"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

type fix57Runes struct{}

func (fix57Runes) GetDecoRune(id int) *apprune.RuneTemplate {
	kind := 1
	if id > 760 {
		kind = 2
	}
	return &apprune.RuneTemplate{ID: id, Kind: kind}
}
func (fix57Runes) GetRuneChipInfo(int) *apprune.RuneChipInfo { return nil }

type fix57Recipes struct{}

func (fix57Recipes) MysGetRecipe(id int) *models.MystreRecipeTemplate {
	if id < 1 || id > 66 {
		return nil
	}
	return &models.MystreRecipeTemplate{ID: int64(id)}
}
func (fix57Recipes) MysListMystreByKindLevel(int, int) []*models.MystreTemplate { return nil }

func newFix57Bench(t *testing.T, protocol string, tpl models.ItemTemplateTemplate, stack int, rows []models.ItemAwardTemplate) (*fix43Bench, *fix44Transport, *apprune.Service) {
	t.Helper()
	b := newFix43Bench(t, protocol, 0, stack, tpl, rows)
	out := &fix44Transport{kind: protocol}
	b.ctx.Connection.SetTransport(out)
	b.handler.sendCallbackFn = nil
	runes := apprune.NewService(memrepo.NewFeatures(), zap.NewNop())
	runes.SetRuneGameData(fix57Runes{})
	b.handler.itemService.SetRuneGranter(runes)
	return b, out, runes
}

func TestFix57_EveryScrollTeachesItsRecipe(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for id := 5042; id <= 5107; id++ {
			for _, multi := range []bool{false, true} {
				tpl := models.ItemTemplateTemplate{ID: int64(id), Name: "Công thức", Type: 516, ReqLevel: 50}
				b, out, _ := newFix57Bench(t, protocol, tpl, 3, nil)
				mys := appmystre.NewService(memrepo.NewFeatures(), zap.NewNop())
				mys.SetGameData(fix57Recipes{})
				b.handler.mysteryTreasureService = mys
				if multi {
					if _, err := b.handler.UseMultiItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(3)}); err != nil {
						t.Fatal(err)
					}
				} else {
					if result := b.use(); result["success"] != true {
						t.Fatalf("scroll %d: %v", id, result)
					}
				}
				st, err := mys.Load(context.Background(), 1)
				key := fmt.Sprint(id - 5041)
				if err != nil || len(st.LearnedRec) != 1 || st.LearnedRec[key] == 0 || b.boxLeft() != 2 {
					t.Fatalf("scroll %d multi=%v: learned %v, left %d, err %v", id, multi, st.LearnedRec, b.boxLeft(), err)
				}
				pushes := out.all("updateMysTreMakeData")
				if len(pushes) != 1 || pushes[0][0].(map[string]interface{})["learnedRec"].(map[string]interface{})[key] == nil {
					t.Fatalf("scroll %d multi=%v: push %v", id, multi, pushes)
				}
			}
		}
	})
}

func TestFix57_RuneBagsFillTheRuneBag(t *testing.T) {
	want := map[int]int{5132: 21, 5144: 741, 5145: 781, 5157: 1501, 5158: 31, 5183: 1511, 5184: 421, 5195: 1461, 5207: 1471}
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for box := 5132; box <= 5210; box++ {
			if box == 5208 {
				continue
			}
			rows := giftseed.Rows(t, giftseed.RuneBags, box)
			b, out, runes := newFix57Bench(t, protocol, models.ItemTemplateTemplate{ID: int64(box), Name: "Túi", Type: 550}, 1, rows)
			if result := b.use(); result["success"] != true || b.boxLeft() != 0 {
				t.Fatalf("box %d: %v left %d", box, result, b.boxLeft())
			}
			bag, _ := runes.GetRuneBag(context.Background(), 1)
			got := 0
			for _, slot := range bag.ChaBag {
				got = slot.R
			}
			for _, slot := range bag.PetBag {
				got = slot.R
			}
			if len(bag.ChaBag)+len(bag.PetBag) != 1 || (want[box] != 0 && got != want[box]) {
				t.Fatalf("box %d: bag %+v", box, bag)
			}
			toast := out.all("onAddDecoItem")
			if len(out.all("onRuneBagUpdate")) != 1 || len(toast) != 1 || toast[0][0].(map[string]interface{})["id"] != got {
				t.Fatalf("box %d: toast %v", box, toast)
			}
		}
	})
}

func TestFix57_ChoiceBoxesAndCurrencies(t *testing.T) {
	forFlashAndH5(t, func(t *testing.T, protocol string) {
		for box, lines := range map[int]int{5211: 2, 5212: 4, 5213: 2, 5214: 4, 5280: 13} {
			rows := giftseed.Rows(t, giftseed.RuneBags, box)
			b, out, runes := newFix57Bench(t, protocol, models.ItemTemplateTemplate{ID: int64(box), Name: "Rương", Type: 550}, 1, rows)
			b.use()
			panel := out.all("itemMultitoSel")
			if len(panel) != 1 || len(panel[0][0].(map[string]interface{})["packItemList"].([]interface{})) != lines || b.boxLeft() != 1 {
				t.Fatalf("box %d: panel %v", box, panel)
			}
			b.pick(1)
			bag, _ := runes.GetRuneBag(context.Background(), 1)
			if len(bag.ChaBag) != 1 || bag.ChaBag["0"].R != int(rows[1].AwardID) || b.boxLeft() != 0 {
				t.Fatalf("box %d: bag %+v", box, bag)
			}
		}
		for box, want := range map[int]int{5238: 20, 5239: 50, 5240: 100, 5241: 200, 5242: 500, 5243: 1000} {
			b, _, _ := newFix57Bench(t, protocol, models.ItemTemplateTemplate{ID: int64(box), Name: "Túi", Type: 550}, 1, giftseed.Rows(t, giftseed.RuneBags, box))
			b.use()
			if b.char.DecoSilver != want {
				t.Fatalf("box %d: decoSilver %d, want %d", box, b.char.DecoSilver, want)
			}
		}
		b, _, _ := newFix57Bench(t, protocol, models.ItemTemplateTemplate{ID: 5216, Name: "Mảnh", Type: 550}, 3, giftseed.Rows(t, giftseed.RuneBags, 5216))
		if _, err := b.handler.UseMultiItem(b.ctx, []interface{}{float64(1), float64(-1), float64(fix43BoxItemID), float64(3)}); err != nil || b.char.RuneExp != 150 {
			t.Fatalf("rune exp %d, err %v", b.char.RuneExp, err)
		}
	})
}
