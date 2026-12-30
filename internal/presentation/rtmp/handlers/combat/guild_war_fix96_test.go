// The fields of Bang Hội Chiến and Đoạt Bảo Kỳ Binh know neither random PK nor revival on the spot, and the end of a battle between players is told once,
// when nobody counts as fighting any more.
package combat

import (
	"context"
	"fmt"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	combatdomain "mcgame-server/internal/domain/combat"
	"mcgame-server/internal/infrastructure/rtmp"
)

func TestFix96_NoRevivalOnTheField(t *testing.T) {
	for mapID, barred := range map[int]bool{54: true, 101: true, 9: false} {
		char := &domainchar.Character{ID: 1, MaxHP: 100, MaxMP: 50, Gold: 1000}
		h := fix40NewHandler(&fix40CharRepo{chars: map[int64]*domainchar.Character{1: char}}, &fix40ItemRepo{})
		ctx := fix40NewContext(&fix40CallbackRecorder{})
		ctx.Connection.SetSceneInfo(mapID, 1)
		for name, relive := range map[string]func(*rtmp.RPCContext, []interface{}) (interface{}, error){
			"gold": h.BBGoldRelive, "normal": h.BBNormalRelive, "free": h.FreeRelive, "item": h.ReliveUseItem,
		} {
			res, err := relive(ctx, nil)
			if err != nil {
				t.Fatal(err)
			}
			if got := fmt.Sprint(res) == "map[error:event_field success:false]"; got != barred {
				t.Fatalf("%s on map %d: %v", name, mapID, res)
			}
		}
	}
}

func TestFix96_NoRandomPKOnTheField(t *testing.T) {
	battle := makeR1PvPBattle("b", []int64{7}, []int64{8}, combatdomain.SidePlayer)
	h, _, _ := newR1PvPHandler(battle, []int64{7, 8})
	h.sceneManager = rtmp.NewSceneManager()
	for mapID, text := range map[int]string{54: "Không thể PK ngẫu nhiên trong đấu trường sự kiện.", 101: "Không thể PK ngẫu nhiên trong đấu trường sự kiện.", 9: "Hiện không có đối thủ khả dụng trong bản đồ."} {
		ctx, screen := newR1RPCContext("7", "")
		ctx.Connection.SetSceneInfo(mapID, 7)
		if _, err := h.AutoBattleByRandom(ctx, nil); err != nil {
			t.Fatal(err)
		}
		if got := fmt.Sprint(screen.calls); got != "[{onSystemMidMsg ["+text+"]}]" {
			t.Fatal(got)
		}
	}
}

func TestFix96_TheEndOfPlayerBattlesIsObserved(t *testing.T) {
	battle := makeR1PvPBattle("b", []int64{7}, []int64{8}, combatdomain.SidePlayer)
	battle.State = combatdomain.BattleStateActive
	h, _, _ := newR1PvPHandler(battle, []int64{7, 8})
	seen := ""
	h.combatService.SetPVPEndObserver(func(_ context.Context, b *combatdomain.Battle, winner combatdomain.Side) {
		seen += fmt.Sprint(b.ID, winner, h.IsCharacterInBattle(7))
	})
	h.combatService.EndBattle(context.Background(), battle, combatdomain.SideEnemy)
	if want := fmt.Sprint("b", combatdomain.SideEnemy, false); seen != want {
		t.Fatalf("got %q, want %q", seen, want)
	}
	pve := combatdomain.NewBattle(combatdomain.BattleTypePVE, 9)
	h.combatService.EndBattle(context.Background(), pve, combatdomain.SideEnemy)
	if len(seen) > len("b1 false") {
		t.Fatal("monster battles are not told")
	}
}
