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
