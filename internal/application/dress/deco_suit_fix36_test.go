package dress

import (
	"testing"

	"mcgame-server/internal/gamedata/models"
)

func TestBuildSuitProps_CapsAtTwoAndSkipsTypeFive(t *testing.T) {
	shows := []*models.DecoShowTemplate{
		{ID: 9, Name: "Mũ Mộng Ma", SuitID: 1, Position: 1, PropType1: 1, PropNum1: 800},
		{ID: 10, Name: "Giáp Mộng Ma", SuitID: 1, Position: 2, PropType1: 4, PropNum1: 100, PropType2: 5, PropNum2: 100},
		{ID: 11, Name: "Ấn Mộng Ma", SuitID: 1, Position: 3, PropType1: 4, PropNum1: 100, PropType2: 5, PropNum2: 100},
		{ID: 12, Name: "Trận Mộng Ma", SuitID: 1, Position: 4, PropType1: 11, PropNum1: 80},
	}

	props := buildSuitProps(shows)
	if len(props) > 2 {
		t.Fatalf("expected at most 2 suitProps for DecoratePanel suitProp0/suitProp1, got %d: %#v", len(props), props)
	}
	for i, raw := range props {
		m, ok := raw.(map[string]interface{})
		if !ok {
			t.Fatalf("entry %d not map: %T", i, raw)
		}
		if typ, _ := m["t"].(int); typ == 5 {
			t.Fatalf("entry %d must not include skipped prop type 5", i)
		}
	}
}
