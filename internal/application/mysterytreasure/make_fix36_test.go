package mysterytreasure

import (
	"testing"

	domainitem "mcgame-server/internal/domain/item"
)

func TestItemMatchesQuality_Fix36(t *testing.T) {
	if !itemMatchesQuality(&domainitem.Item{ColorCode: 2}, 2) {
		t.Fatal("expected exact ColorCode match")
	}
	if !itemMatchesQuality(&domainitem.Item{ColorCode: 0}, 0) {
		t.Fatal("expected quality 0 match")
	}
	if !itemMatchesQuality(&domainitem.Item{ColorCode: -1}, 0) {
		t.Fatal("expected template default -1 to match quality 0")
	}
	if !itemMatchesQuality(&domainitem.Item{ColorCode: 0, Properties: map[string]interface{}{"color": float64(2)}}, 2) {
		t.Fatal("expected Properties[color] fallback to match quality 2")
	}
	if itemMatchesQuality(&domainitem.Item{ColorCode: 1}, 2) {
		t.Fatal("did not expect ColorCode 1 to match quality 2")
	}
}
