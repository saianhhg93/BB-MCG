package npc

import (
	"testing"
)

func TestClassicInstancesAndCorridorConstants_Fix36(t *testing.T) {
	if len(classicInstances) != 7 {
		t.Fatalf("expected 7 classic instances, got %d", len(classicInstances))
	}
	seen := make(map[string]bool)
	for _, spec := range classicInstances {
		if seen[spec.Key] {
			t.Fatalf("duplicate classic instance key %s", spec.Key)
		}
		seen[spec.Key] = true
		if spec.TicketID <= 0 || spec.TargetMap <= 0 || spec.MinLevel <= 0 {
			t.Fatalf("invalid classic instance spec: %+v", spec)
		}
	}
	if len(corridorFallbackCreatures) == 0 {
		t.Fatal("expected non-empty corridor fallback creatures")
	}
}
