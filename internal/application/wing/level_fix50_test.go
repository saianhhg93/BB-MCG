// FIX_50: wing level up, the look it unlocks, and the payload of the level panel.
package wing

import (
	"context"
	"encoding/json"
	"testing"

	appitem "mcgame-server/internal/application/item"
	domainitem "mcgame-server/internal/domain/item"
)

func (w *fix50World) reloadedLook(tid int) int64 {
	raw, err := json.Marshal(w.repo.items[1].Properties)
	if err != nil {
		w.t.Fatal(err)
	}
	var stored map[string]interface{}
	if err := json.Unmarshal(raw, &stored); err != nil {
		w.t.Fatal(err)
	}
	return appitem.WingAppearanceResCode(stored, w.svc.gameData.GetEquipment(tid))
}

func TestFix50_LevelUpChangesTheLook(t *testing.T) {
	ctx := context.Background()
	for tid, forms := range map[int][3]int64{
		1675: {2070390001001, 2070390007003, 2070390060003},
		1676: {2070390004001, 2070390008003, 2070390041003},
		1677: {2070390003001, 2070390006003, 2070390035003},
		1678: {2070390002001, 2070390009003, 2070390047003},
		1911: {2070390033003, 2070390033003, 2070390033003},
	} {
		w := newFix50World(t)
		w.wing(tid, 4, nil)
		w.stack(10, wingFeatherFeedTID, 1000, false)
		for level := 1; level <= 10; level++ {
			before := w.total(wingFeatherFeedTID)
			out, err := w.svc.NewWingAdvanced(ctx, 30, false, levelUpFast)
			if err != nil || out.Response["level"] != level {
				t.Fatalf("wing %d level %d: %+v %v", tid, level, out, err)
			}
			if spent := before - w.total(wingFeatherFeedTID); spent != level*10 {
				t.Fatalf("level %d spent %d", level, spent)
			}
			want, changed := forms[0], (level == 5 || level == 10) && forms[1] != forms[0]
			if level >= 5 {
				want = forms[1]
			}
			if level == 10 {
				want = forms[2]
			}
			if (out.LookCode > 0) != changed || w.reloadedLook(tid) != want || out.Response["curRescode"] != want {
				t.Fatalf("wing %d level %d shows %d (pushed %d), want %d", tid, level, w.reloadedLook(tid), out.LookCode, want)
			}
			if !domainitem.WingLookExists(want) {
				t.Fatalf("%d has no model", want)
			}
		}
		if w.total(wingFeatherFeedTID) != 450 {
			t.Fatalf("%d feed left", w.total(wingFeatherFeedTID))
		}
		if out, _ := w.svc.ChangeWingRes(ctx, 30, 0); out.LookCode != forms[0] || w.reloadedLook(tid) != forms[0] {
			t.Fatalf("back to the old look: %+v", out)
		}
	}
}

func TestFix50_LevelUpKeepsPaidDyeAndPurpleLook(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		color int
		flag  string
		want  int64
	}{
		{3, `{"level":4,"curExp":490}`, 2070390004001},
		{4, `{"level":4,"curExp":490,"curRescode":2070390033003,"dyeRescode":2070390033003}`, wingRMBDyeResCode},
		{4, `{"level":4,"curExp":490,"curRescode":2070390004002}`, 2070390008003},
	} {
		w := newFix50World(t)
		w.wing(1676, tc.color, map[string]interface{}{"flag": tc.flag})
		w.stack(10, wingFeatherFeedTID, 1, false)
		out, err := w.svc.NewWingAdvanced(ctx, 30, false, 1)
		if err != nil || out.Response["level"] != 5 || w.reloadedLook(1676) != tc.want {
			t.Fatalf("%+v: %+v, look %d, %v", tc, out, w.reloadedLook(1676), err)
		}
	}
}

func TestFix50_FormsNeedTheirLevelAndAnOrangeWing(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		color, form int
		flag        string
		want        int64
	}{
		{4, 1, `{"level":4}`, 0}, {4, 1, `{"level":5}`, 2070390008003}, {4, 2, `{"level":9}`, 0}, {4, 2, `{"level":10}`, 2070390041003},
		{3, 1, `{"level":10}`, 0}, {4, 3, `{"level":10}`, 0}, {4, 3, `{"dyeRescode":2070390033003}`, wingRMBDyeResCode}, {4, -1, `{}`, 0}, {4, 4, `{"level":10}`, 0},
	} {
		w := newFix50World(t)
		w.wing(1676, tc.color, map[string]interface{}{"flag": tc.flag})
		out, err := w.svc.ChangeWingRes(ctx, 30, tc.form)
		if err != nil || out.LookCode != tc.want || (out.Response["flag"] == true) != (tc.want > 0) {
			t.Fatalf("%+v got %+v %v", tc, out, err)
		}
	}
}

func TestFix50_LevelPanelCarriesWhatBothClientsRead(t *testing.T) {
	ctx := context.Background()
	w := newFix50World(t)
	low, _ := domainitem.WingStatRange(300, 4, wingAdvanceMultiplier(5))
	w.wing(1676, 4, map[string]interface{}{"flag": `{"level":5,"curExp":20}`, "mainPropNum1": low})
	w.stack(10, wingFeatherFeedTID, 7, false)
	w.stack(11, wingCritCharmTID, 3, false)
	panel, err := w.svc.ShowNewWingPro(ctx, 30)
	if err != nil || panel["eid"] != int64(1) || panel["num1"] != 7 || panel["num2"] != 3 || panel["nextExp"] != 600 {
		t.Fatalf("%v %v", panel, err)
	}
	for key, want := range map[string]int{"curAdd": 34, "nextAdd": 45, "basicPro": 690} {
		if got := panel[key].(map[string]interface{})["mainPropNum1"]; got != want {
			t.Fatalf("%s = %v, want %d", key, got, want)
		}
	}
	if forms := panel["arr"].([]int64); len(forms) != 3 || forms[1] != 2070390008003 {
		t.Fatalf("forms %v", forms)
	}
	delete(w.repo.items, 1)
	panel, _ = w.svc.ShowNewWingPro(ctx, 30)
	for _, key := range []string{"curAdd", "nextAdd", "basicPro"} {
		if _, ok := panel[key].(map[string]interface{}); !ok {
			t.Fatalf("no wing worn: %s missing, Flash reads it without a check", key)
		}
	}
}

func TestFix50_SeniorFusionUsesTheClientTable(t *testing.T) {
	for _, tc := range []struct{ color, subs, want int }{{2, 4, 50}, {2, 7, 65}, {2, 10, 100}, {3, 4, 30}, {3, 10, 54}, {3, 16, 100}} {
		if got, ok := seniorFusionRate(tc.color, tc.subs); !ok || got != tc.want {
			t.Fatalf("%+v got %d", tc, got)
		}
	}
	for _, tc := range [][2]int{{2, 3}, {2, 11}, {3, 17}, {4, 4}} {
		if _, ok := seniorFusionRate(tc[0], tc[1]); ok {
			t.Fatalf("%v accepted", tc)
		}
	}
}
