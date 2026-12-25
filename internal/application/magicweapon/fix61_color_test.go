// FIX_61 Part A tests: main artifact display colors change at levels 4, 7, 10, and 13 (0-3 white, 4-6 green, 7-9 blue,
// 10-12 purple, 13-20 orange).
package magicweapon

import (
	"testing"

	domainitem "mcgame-server/internal/domain/item"
	domainmw "mcgame-server/internal/domain/magicweapon"
)

func TestFIX61_DisplayColorBreakpoints(t *testing.T) {
	cases := []struct {
		level int
		want  int
	}{
		{0, 0},
		{3, 0},
		{4, 1},
		{6, 1},
		{7, 2},
		{9, 2},
		{10, 3},
		{12, 3},
		{13, 4},
		{20, 4},
	}
	for _, tc := range cases {
		if got := domainmw.DisplayColorAt(tc.level); got != tc.want {
			t.Errorf("DisplayColorAt(%d) = %d, want %d", tc.level, got, tc.want)
		}
	}
}

func TestFIX61_UpgradeChangesColorAtThreeToFour(t *testing.T) {
	gear := artifactOf(10, 700, 0, 500, 50)
	f := newForge(t, 10_000_000, gear)

	for level := 1; level <= 4; level++ {
		out, err := f.svc.Upgrade(f.ctx, 1, 10)
		if err != nil {
			t.Fatalf("upgrade to level %d: %v", level, err)
		}
		wantColor := 0
		if level == 4 {
			wantColor = 1
		}
		wantCode := domainitem.EquipmentColorCodeFromDisplayColor(wantColor)
		if out.Gear.ColorCode != wantCode || domainmw.PropInt(out.Gear, "color") != wantColor {
			t.Fatalf("level %d: colorCode=%d color=%d, want %d / %d", level, out.Gear.ColorCode, domainmw.PropInt(out.Gear, "color"), wantCode, wantColor)
		}
	}
}
