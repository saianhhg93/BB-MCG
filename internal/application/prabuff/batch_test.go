// Unit tests for addPracticeExpBatch currency-to-clicks calculation and critMulit response formatting.
package prabuff

import (
	"context"
	"math/rand"
	"testing"

	domainchar "mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

func TestAddPracticeExpBatch_GoldAndElementClicks(t *testing.T) {
	ctx := context.Background()

	repoGold := newFakeRepo()
	charGold := &domainchar.Character{ID: 1, Gold: 100}
	svcGold := NewService(repoGold, &fakeCharRepo{chars: map[int64]*domainchar.Character{1: charGold}}, zap.NewNop())
	svcGold.rng = rand.New(rand.NewSource(1))

	resGold, err := svcGold.AddPracticeExpBatch(ctx, 1, 1, true, 35)
	if err != nil {
		t.Fatalf("AddPracticeExpBatch(gold) error = %v", err)
	}
	if charGold.Gold != 65 {
		t.Fatalf("Gold after 5 clicks (35 gold) = %d, want 65", charGold.Gold)
	}
	if _, hasTypoKey := resGold["critMulit"]; !hasTypoKey {
		t.Fatalf("expected critMulit key in response, got %#v", resGold)
	}
	if expVal, _ := resGold["exp"].(int); expVal <= 0 {
		t.Fatalf("expected positive exp after 5 clicks, got %v", resGold["exp"])
	}

	repoElem := newFakeRepo()
	charElem := &domainchar.Character{ID: 2, ElementPoint: 100}
	svcElem := NewService(repoElem, &fakeCharRepo{chars: map[int64]*domainchar.Character{2: charElem}}, zap.NewNop())
	svcElem.rng = rand.New(rand.NewSource(1))

	resElem, err := svcElem.AddPracticeExpBatch(ctx, 2, 1, false, 40)
	if err != nil {
		t.Fatalf("AddPracticeExpBatch(element) error = %v", err)
	}
	if charElem.ElementPoint != 60 {
		t.Fatalf("ElementPoint after 4 clicks (40 element) = %d, want 60", charElem.ElementPoint)
	}
	if expVal, _ := resElem["exp"].(int); expVal <= 0 {
		t.Fatalf("expected positive exp after 4 clicks, got %v", resElem["exp"])
	}
}
