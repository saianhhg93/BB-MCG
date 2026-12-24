// FIX_49 regression tests of the row a map sends for a character: wing, Hồn Khí and pet form must be in it, because both
// clients build the character from this row after a login or a map change.
package scene

import (
	"context"
	"testing"

	appitem "mcgame-server/internal/application/item"
	"mcgame-server/internal/domain/character"

	"go.uber.org/zap"
)

type fix49Look struct{}

func (fix49Look) BuildCharacterAppearance(context.Context, int64, int) appitem.CharacterAppearance {
	return appitem.CharacterAppearance{WingResCode: 2070390001002}
}

func (fix49Look) ApplyDressStateToAppearance(look appitem.CharacterAppearance, _ int, _ string, _ bool) appitem.CharacterAppearance {
	return look
}

func (fix49Look) ApplyCharacterElementState(context.Context, *character.Character) {}

type fix49State struct{ deco map[string]interface{} }

func (s fix49State) VisualState(context.Context, int64) (map[string]interface{}, int) {
	return s.deco, 8001
}

func TestFix49_MapRowCarriesWingDecoAndForm(t *testing.T) {
	svc := NewService(nil, nil, nil, nil, zap.NewNop())
	svc.SetAppearanceProvider(fix49Look{})
	char := &character.Character{ID: 7, Name: "Test"}

	row := svc.GetCharacterForClient(char)
	if deco, ok := row["decoInfo"].(map[string]interface{}); !ok || deco == nil || row["prsUseId"] != 0 {
		t.Fatalf("without a provider: %v %v", row["decoInfo"], row["prsUseId"])
	}
	svc.SetVisualStateProvider(fix49State{})
	if deco := svc.GetCharacterForClient(char)["decoInfo"].(map[string]interface{}); deco == nil {
		t.Fatal("a failed load must still send an empty map")
	}

	svc.SetVisualStateProvider(fix49State{map[string]interface{}{"1": 1, "2": 2, "3": 3, "4": 4}})
	row = svc.GetCharacterForClient(char)
	if deco := row["decoInfo"].(map[string]interface{}); len(deco) != 4 || row["prsUseId"] != 8001 {
		t.Fatalf("decoInfo %v form %v", deco, row["prsUseId"])
	}
	if wing, ok := row["wingResCode"].(int64); !ok || wing != 2070390001002 {
		t.Fatalf("wingResCode = %T %v", row["wingResCode"], row["wingResCode"])
	}
}
