package monsterheart

import (
	"context"
	"testing"

	"go.uber.org/zap"
)

func TestCategoryFromHeartTypeAndAddToBag(t *testing.T) {
	if got := CategoryFromHeartType(5); got != "mo" {
		t.Fatalf("CategoryFromHeartType(5) = %q, want mo", got)
	}
	if got := CategoryFromHeartType(99); got != "te" {
		t.Fatalf("CategoryFromHeartType(99) = %q, want te", got)
	}

	svc := NewService(nil, zap.NewNop())
	wire, err := svc.AddHeartToBag(context.Background(), 1, 5, 1647, 1)
	if err != nil {
		t.Fatalf("AddHeartToBag error = %v", err)
	}
	bag, ok := wire["bag"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected bag in wire, got %#v", wire)
	}
	moBag, ok := bag["mo"].(map[string]interface{})
	if !ok || moBag["1647"] == nil {
		t.Fatalf("expected heart 1647 in mo bag, got %#v", moBag)
	}
}

func TestState_DefaultBoxLevelsAndNonNilCollections(t *testing.T) {
	st := NewState()
	enc := st.Encode()
	data, ok := enc["data"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected data map, got %T", enc["data"])
	}
	levs, ok := data["heartBoxLev"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected heartBoxLev map, got %T", data["heartBoxLev"])
	}
	for _, k := range []string{"1", "2", "3", "4", "5"} {
		if levs[k] != 1 {
			t.Fatalf("heartBoxLev[%s] = %v, want 1", k, levs[k])
		}
	}

	legacy := DecodeState(map[string]interface{}{
		"data": map[string]interface{}{
			"heartBoxLev": map[string]interface{}{
				"1": float64(0),
				"2": float64(3),
				"3": float64(9),
			},
		},
	})
	if legacy.HeartBoxLev[1] != 1 || legacy.HeartBoxLev[2] != 3 || legacy.HeartBoxLev[3] != 6 {
		t.Fatalf("unexpected decoded heartBoxLev: %+v", legacy.HeartBoxLev)
	}

	bag, ok := enc["bag"].(map[string]interface{})
	if !ok {
		t.Fatalf("expected bag map, got %T", enc["bag"])
	}
	for _, cat := range []string{"ren", "shou", "zhi", "mo", "ji", "lon", "te"} {
		if _, ok := bag[cat].(map[string]interface{}); !ok {
			t.Fatalf("expected non-nil bag[%q]", cat)
		}
	}
}
