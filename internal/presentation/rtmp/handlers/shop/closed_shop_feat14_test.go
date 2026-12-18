// Unit tests verifying closed shops and disabled items return friendly onRedMsg and safe payloads without client errors.
package shop

import (
	"context"
	"encoding/json"
	"testing"

	appshop "mcgame-server/internal/application/shop"
	"mcgame-server/internal/gamedata"
	"mcgame-server/internal/gamedata/models"
	"mcgame-server/internal/infrastructure/rtmp"

	"go.uber.org/zap"
)

func mustBuildClosedShopTestManager(t *testing.T) *gamedata.Manager {
	t.Helper()
	mgr := gamedata.NewManager(nil, zap.NewNop())
	loadTbl := func(tbl string, rows ...string) {
		raw := make([]json.RawMessage, 0, len(rows))
		for _, r := range rows {
			raw = append(raw, json.RawMessage(r))
		}
		if err := mgr.GetCache().LoadTable(tbl, raw); err != nil {
			t.Fatalf("LoadTable(%s): %v", tbl, err)
		}
	}
	loadTbl(models.TableShop,
		`{"id":12,"name":"Closed NPC Shop","type":1,"is_enabled":false}`,
		`{"id":35,"name":"Closed Gold Shop","type":1,"is_enabled":false}`,
		`{"id":99,"name":"Closed VIP Shop","type":1,"is_enabled":false}`,
	)
	loadTbl(models.TableShopSlot,
		`{"id":2000001,"sid":35,"item_id":298,"type":29,"gold":10,"money":0,"point":0,"gt":1,"sale":0,"amount":-1,"quality":0,"r":1,"position":1,"st":1,"is_enabled":true}`,
	)
	return mgr
}

func TestClosedShopHandlers_SafePayloadsAndOnRedMsg(t *testing.T) {
	mgr := mustBuildClosedShopTestManager(t)
	svc := appshop.NewService()
	svc.SetGameDataManager(mgr)
	h := NewHandler(zap.NewNop(), svc)
	h.SetGameDataManager(mgr)

	tr := &captureShopTransport{kind: "rtmp"}
	conn := rtmp.NewConnection(1, nil, nil, zap.NewNop())
	conn.SetTransport(tr)
	ctx := &rtmp.RPCContext{
		Context:     context.Background(),
		ConnID:      1,
		CharacterID: "10",
		Connection:  conn,
	}

	res, err := h.ClickShop(ctx, []interface{}{float64(12)})
	if err != nil || res != 0 {
		t.Fatalf("ClickShop closed: res=%v err=%v", res, err)
	}
	if len(tr.callbacks) != 1 || tr.callbacks[0] != "onRedMsg" {
		t.Fatalf("ClickShop closed callbacks = %v, want [onRedMsg] (no onOpenShop)", tr.callbacks)
	}

	tr.callbacks = nil
	res, err = h.OpenShopDirect(ctx, []interface{}{float64(12)})
	if err != nil || res != 0 {
		t.Fatalf("OpenShopDirect closed: res=%v err=%v", res, err)
	}
	if len(tr.callbacks) != 1 || tr.callbacks[0] != "onRedMsg" {
		t.Fatalf("OpenShopDirect closed callbacks = %v, want [onRedMsg]", tr.callbacks)
	}

	tr.callbacks = nil
	vipRes, err := h.GetVipShopConfig(ctx, nil)
	if err != nil {
		t.Fatalf("GetVipShopConfig err = %v, want nil error for closed VIP shop", err)
	}
	vipMap := vipRes.(map[string]interface{})
	if vipMap["flag"] != false {
		t.Fatalf("GetVipShopConfig closed flag = %v, want false", vipMap["flag"])
	}
	if len(tr.callbacks) == 0 || tr.callbacks[0] != "onRedMsg" {
		t.Fatalf("GetVipShopConfig closed callbacks = %v, want onRedMsg", tr.callbacks)
	}

	tr.callbacks = nil
	exRes, err := h.ExchangeItem(ctx, []interface{}{"1", float64(1)})
	if err != nil || exRes != nil {
		t.Fatalf("ExchangeItem unavailable: res=%v err=%v, want (nil, nil)", exRes, err)
	}
	if len(tr.callbacks) == 0 || tr.callbacks[0] != "onRedMsg" {
		t.Fatalf("ExchangeItem callbacks = %v, want onRedMsg", tr.callbacks)
	}

	entries := buildSystemShopConfigEntries(mgr)
	if len(entries) != 1 || entries[0] != "0;obj.id=2000001;obj.sid=35;obj.st=5;" {
		t.Fatalf("disabled gold shop config entries = %v, want [st=5]", entries)
	}
}
