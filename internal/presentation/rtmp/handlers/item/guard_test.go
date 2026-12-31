// changeLock answers with the keys the client reads, and guarded gear is not resolved.
package item

import (
	"strings"
	"testing"

	domainitem "mcgame-server/internal/domain/item"
)

func TestChangeLockReplyAndResolve(t *testing.T) {
	gear := fix51Gear(20, 0, nil)
	gear.SlotType, gear.SlotIndex = domainitem.SlotTypeBag, 30
	b := newFix51Bench(t, "ws", gear)
	out := b.reply(b.h.ChangeLock(b.ctx, []interface{}{float64(100)}))
	dto, _ := out["n"].(map[string]interface{})
	flag, _ := dto["flag"].(string)
	if out["i"] != float64(100) || out["isLock"] != 1 || out["sid"] != float64(b.items.Get(100).CalculateSID()) || !strings.Contains(flag, `"isLock":1`) {
		t.Fatalf("reply %v", out)
	}
	if raw, _ := b.h.EquResolve(b.ctx, []interface{}{float64(100), testItemSecondaryPassMD5}); raw != nil || b.items.Get(100) == nil {
		t.Fatal("guarded gear was resolved")
	}
	if out = b.reply(b.h.ChangeLock(b.ctx, []interface{}{float64(100)})); out["isLock"] != 0 {
		t.Fatalf("release %v", out)
	}
	if raw, err := b.h.EquResolve(b.ctx, []interface{}{float64(100), testItemSecondaryPassMD5}); err != nil || raw != true {
		t.Fatalf("released gear cannot be resolved: %v %v", raw, err)
	}
}
