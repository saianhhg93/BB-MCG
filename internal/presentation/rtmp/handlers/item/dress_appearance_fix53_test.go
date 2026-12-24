// Unit tests for FIX_53 pushDressState callback ordering, payloads, transform priority, and rapid SetDressHide toggles.
package item

import (
	"testing"
	"time"

	appchar "mcgame-server/internal/application/character"
	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
	"mcgame-server/internal/gamedata/models"

	"go.uber.org/zap"
)

const (
	testBaseRes   = int64(2060100100006)
	testDressRes  = int64(2060100200043)
	testFakeRes   = int64(2060100200099)
	testWeaponRes = int64(2010010000010)
	testTransRes  = int64(2060100999999)
)

func setupDressBench(t *testing.T, withDress, withWeapon, dressHidden bool, dressInfo string) (*fix43Bench, *fix44Transport, *wingHideSettingsStub) {
	t.Helper()
	b := newFix43Bench(t, "rtmp", 0, 1, models.ItemTemplateTemplate{ID: 1, Name: "d", Type: 501, StackMax: 1}, nil)
	b.char.ClassID = 1
	b.char.Gender = 1
	b.char.Ee = "2"
	b.char.Ef = true
	b.char.DressInfo = dressInfo
	hideVal := 0
	if dressHidden {
		hideVal = 1
	}
	b.char.PMProcessData = map[string]interface{}{
		"interfaceData": map[string]interface{}{"dressHide": hideVal},
	}
	b.load(models.TableClass, models.ClassTemplate{ID: 1, ResCodeMale: float64(testBaseRes), ResCodeFemale: float64(testBaseRes)})
	b.load(models.TableEquiptTemplate, models.EquiptTemplateTemplate{ID: 1433, Name: "Dress", Position: 21, ResCodeFemale: float64(testDressRes)})
	b.load(models.TableEquiptTemplate, models.EquiptTemplateTemplate{ID: 1434, Name: "FakeDress", Position: 21, ResCodeFemale: float64(testFakeRes)})
	b.load(models.TableEquiptTemplate, models.EquiptTemplateTemplate{ID: 2001, Name: "Weapon", Position: 3, ResCodeFemale: float64(testWeaponRes)})
	b.load(models.TableDress, models.DressTemplate{ID: 99, EquiptID: 1434})
	if withDress {
		b.repo.items[10] = &domainitem.Item{
			ID:          10,
			CharacterID: b.char.ID,
			TemplateID:  1433,
			SlotType:    domainitem.SlotTypeEquipped,
			SlotIndex:   20,
			StarLevel:   5,
		}
	}
	if withWeapon {
		b.repo.items[11] = &domainitem.Item{
			ID:          11,
			CharacterID: b.char.ID,
			TemplateID:  2001,
			SlotType:    domainitem.SlotTypeEquipped,
			SlotIndex:   2,
			StarLevel:   7,
		}
	}
	charRepo := &wingHideCharRepoStub{char: b.char}
	b.handler.charService = appchar.NewService(charRepo, zap.NewNop())
	settingsRepo := &wingHideSettingsStub{}
	b.handler.SetInterfaceSettingsRepository(settingsRepo)
	return b, transportOf(b), settingsRepo
}

func callMethods(out *fix44Transport) []string {
	out.mu.Lock()
	defer out.mu.Unlock()
	res := make([]string, len(out.calls))
	for i, c := range out.calls {
		res[i] = c.method
	}
	return res
}

func TestPushDressStateOrders(t *testing.T) {
	t.Run("visible dress", func(t *testing.T) {
		b, out, _ := setupDressBench(t, true, true, false, "")
		resetCalls(out)
		b.handler.pushDressState(b.ctx, b.char, 0)
		got := callMethods(out)
		if len(got) != 2 || got[0] != "onEquipOn" || got[1] != "onSetRes" {
			t.Fatalf("got methods %v, want [onEquipOn onSetRes]", got)
		}
		on := out.calls[0].args[0].(map[string]interface{})
		if on["dressFlag"] != true || on["resCode"] != testDressRes || on["star"] != 5 {
			t.Fatalf("unexpected onEquipOn payload: %#v", on)
		}
		sr := out.calls[1].args[0].(map[string]interface{})
		if sr["res"] != testDressRes {
			t.Fatalf("unexpected onSetRes payload: %#v", sr)
		}
	})

	t.Run("fake dress visible", func(t *testing.T) {
		b, out, _ := setupDressBench(t, true, false, false, `{"fakeDressId":99}`)
		resetCalls(out)
		b.handler.pushDressState(b.ctx, b.char, 0)
		on := out.calls[0].args[0].(map[string]interface{})
		sr := out.calls[1].args[0].(map[string]interface{})
		if on["resCode"] != testFakeRes || sr["res"] != testFakeRes {
			t.Fatalf("expected fake res %d, got on=%#v sr=%#v", testFakeRes, on, sr)
		}
	})

	t.Run("hidden with weapon", func(t *testing.T) {
		b, out, _ := setupDressBench(t, true, true, true, "")
		resetCalls(out)
		b.handler.pushDressState(b.ctx, b.char, 0)
		got := callMethods(out)
		if len(got) != 3 || got[0] != "onEquipOff" || got[1] != "onSetRes" || got[2] != "onEquipOn" {
			t.Fatalf("got methods %v, want [onEquipOff onSetRes onEquipOn]", got)
		}
		off := out.calls[0].args[0].(map[string]interface{})
		if off["dressFlag"] != true || off["resCode"] != testDressRes || off["colorCode"] != 0 {
			t.Fatalf("unexpected onEquipOff payload: %#v", off)
		}
		sr := out.calls[1].args[0].(map[string]interface{})
		if sr["res"] != testBaseRes {
			t.Fatalf("unexpected onSetRes payload: %#v", sr)
		}
		wp := out.calls[2].args[0].(map[string]interface{})
		if wp["dressFlag"] != false || wp["resCode"] != testWeaponRes || wp["star"] != 7 {
			t.Fatalf("unexpected weapon onEquipOn payload: %#v", wp)
		}
	})

	t.Run("unequipped without weapon", func(t *testing.T) {
		b, out, _ := setupDressBench(t, false, false, false, "")
		resetCalls(out)
		b.handler.pushDressState(b.ctx, b.char, 0)
		got := callMethods(out)
		if len(got) != 1 || got[0] != "onSetRes" {
			t.Fatalf("got methods %v, want [onSetRes]", got)
		}
	})

	t.Run("unequipped with offResCode and weapon", func(t *testing.T) {
		b, out, _ := setupDressBench(t, false, true, false, "")
		resetCalls(out)
		b.handler.pushDressState(b.ctx, b.char, testDressRes)
		got := callMethods(out)
		if len(got) != 3 || got[0] != "onEquipOff" || got[1] != "onSetRes" || got[2] != "onEquipOn" {
			t.Fatalf("got methods %v, want [onEquipOff onSetRes onEquipOn]", got)
		}
	})

	t.Run("active transform", func(t *testing.T) {
		b, out, _ := setupDressBench(t, true, true, false, "")
		b.char.PMProcessData["pm13Transform"] = map[string]interface{}{
			"resCode":   float64(testTransRes),
			"expiresAt": float64(time.Now().Add(time.Hour).Unix()),
		}
		resetCalls(out)
		b.handler.pushDressState(b.ctx, b.char, 0)
		got := callMethods(out)
		if len(got) != 1 || got[0] != "onSetRes" {
			t.Fatalf("got methods %v, want [onSetRes]", got)
		}
		if sr := out.calls[0].args[0].(map[string]interface{}); sr["res"] != testTransRes {
			t.Fatalf("got res=%v, want %d", sr["res"], testTransRes)
		}
	})
}

func TestSetDressHideRapidToggle(t *testing.T) {
	b, out, settingsRepo := setupDressBench(t, true, true, false, "")
	for _, want := range []bool{true, false, true, false} {
		resetCalls(out)
		res, err := b.handler.SetDressHide(b.ctx, []interface{}{want})
		if err != nil || res != want {
			t.Fatalf("SetDressHide(%v) = (%v, %v)", want, res, err)
		}
	}
	if appitem.DressHiddenFromCharacter(b.char) {
		t.Fatal("final dressHide in char should be false")
	}
	if settingsRepo.data[b.char.ID]["dressHide"] != 0 {
		t.Fatalf("final persisted dressHide = %v, want 0", settingsRepo.data[b.char.ID]["dressHide"])
	}
	got := callMethods(out)
	if len(got) != 2 || got[0] != "onEquipOn" || got[1] != "onSetRes" {
		t.Fatalf("final callbacks = %v, want [onEquipOn onSetRes]", got)
	}
}
