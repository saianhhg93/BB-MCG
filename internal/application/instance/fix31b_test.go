// FIX_31B regression test verifying Dota tower entries are {now, max} objects and rank is a map.
package instance

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestFIX31B_DotaBuildPanelDataTowerObjects(t *testing.T) {
	svc := NewService(nil, nil, nil, zap.NewNop())
	data := svc.DotaBuildPanelData(context.Background(), 10)
	if _, ok := data["rank"].(map[string]interface{}); !ok {
		t.Fatalf("expected Dota rank to be map, got %T", data["rank"])
	}
	towers, ok := data["tower"].(map[string]interface{})
	if !ok || len(towers) != 12 {
		t.Fatalf("expected 12 Dota towers, got %#v", data["tower"])
	}
	for k, v := range towers {
		obj, ok := v.(map[string]interface{})
		if !ok || obj["now"] == nil || obj["max"] == nil {
			t.Fatalf("tower %s must be {now, max} object, got %T %#v", k, v, v)
		}
	}
}
