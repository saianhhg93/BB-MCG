// FIX_31B regression tests verifying Flash/H5 payload contracts for HappyFrontLine, JuHuaSuan, MonthWelfare, and Groupon.
package phase6events

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestFIX31B_HappyFrontLineJuHuaSuanMonthWelfareGroupon(t *testing.T) {
	ctx := context.Background()
	svc := NewService(nil, nil, nil, nil, nil, zap.NewNop())

	hfl := svc.InitHappyFrontLineData(ctx, 10)
	data, ok := hfl["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("HappyFrontLine missing data object: %#v", hfl)
	}
	for _, poolKey := range []string{"hadNotJiShuGrid", "hadNotOuShuGrid"} {
		pool, ok := data[poolKey].(map[string]interface{})
		if !ok || len(pool) == 0 {
			t.Fatalf("HappyFrontLine %s missing or empty: %#v", poolKey, data[poolKey])
		}
		for k, v := range pool {
			pos := intFromAny(v, 0)
			if pos < 1 || pos > 25 {
				t.Fatalf("HappyFrontLine %s[%s]=%v out of grid position range 1..25", poolKey, k, v)
			}
		}
	}

	jhs := svc.InitJuHuaSuanData(ctx, 10)
	jhsConf, ok := jhs["jhsConf"].(map[string]interface{})
	if !ok || jhsConf["iInfo"] == nil || jhsConf["close"] == nil || jhsConf["end"] == nil {
		t.Fatalf("JuHuaSuan missing jhsConf fields: %#v", jhs)
	}
	jhsData, ok := jhs["jhsData"].(map[string]interface{})
	if !ok || jhsData["item1"] == nil {
		t.Fatalf("JuHuaSuan missing jhsData.item1: %#v", jhs)
	}

	mw := svc.InitMonthWelfarePanelData(ctx, 10)
	mwData, ok := mw["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("MonthWelfare missing data object: %#v", mw)
	}
	zk, ok := mwData["zk"].(map[string]interface{})
	if !ok || zk["XY"] == nil || zk["JP"] == nil || zk["CZ"] == nil {
		t.Fatalf("MonthWelfare missing data.zk.{XY,JP,CZ}: %#v", mwData)
	}
	if _, ok := mw["conf"].(map[string]interface{}); !ok {
		t.Fatalf("MonthWelfare missing conf: %#v", mw)
	}
	if zp, ok := mw["zpitem"].(map[string]interface{}); !ok || len(zp) != 10 {
		t.Fatalf("MonthWelfare zpitem expected 10 entries: %#v", mw["zpitem"])
	}

	conf, stat := svc.GetGrouponInfo(ctx, 10)
	if conf["itemConf"] == nil || conf["descript"] == nil || conf["state"] == nil || conf["version"] == nil {
		t.Fatalf("Groupon conf missing required fields: %#v", conf)
	}
	if _, ok := stat["champ"].(map[string]interface{}); !ok {
		t.Fatalf("Groupon stat missing champ: %#v", stat)
	}
	selfStat, ok := stat["10"].(map[string]interface{})
	if !ok || selfStat["sendStat"] == nil {
		t.Fatalf("Groupon stat missing self sendStat: %#v", stat)
	}
}
