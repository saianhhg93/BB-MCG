// FIX_115 Track B R1 tests ensuring handlers use SendExpAndLevelUpWithRefresh instead of bare SendExpAndLevelUpCallbacks.
package utils

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
)

func TestR1_NoBareSendExpAndLevelUpCallbacksInHandlers(t *testing.T) {
	handlersRoot := filepath.Join("..", "handlers")
	allowlist := map[string]bool{
		filepath.ToSlash(filepath.Join("chat", "say.go")):               true,
		filepath.ToSlash(filepath.Join("npc", "tet_envoy.go")):          true,
		filepath.ToSlash(filepath.Join("combat", "skill_callbacks.go")): true,
	}

	var violations []string
	err := filepath.WalkDir(handlersRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		rel, relErr := filepath.Rel(handlersRoot, path)
		if relErr != nil {
			return relErr
		}
		relSlash := filepath.ToSlash(rel)
		if allowlist[relSlash] {
			return nil
		}
		data, readErr := os.ReadFile(path)
		if readErr != nil {
			return readErr
		}
		if strings.Contains(string(data), "SendExpAndLevelUpCallbacks(") {
			violations = append(violations, relSlash)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk handlers: %v", err)
	}
	if len(violations) > 0 {
		t.Fatalf("handlers calling bare SendExpAndLevelUpCallbacks: %v", violations)
	}
}

func TestR1_SendExpAndLevelUpWithRefresh_PreservesEquipmentStatsAndElement(t *testing.T) {
	bonuses := domainchar.NewEquipmentStatBonuses()
	bonuses.AddFlat(domainchar.PropAttack, 500)
	bonuses.AddFlat(domainchar.PropMaxHP, 900)
	spy := &spyStatRefreshService{
		bonuses: bonuses,
		setEe:   "6",
		setEn:   5,
		setEf:   false,
	}
	char := &domainchar.Character{
		ID:       10,
		Name:     "hero",
		Level:    20,
		Strength: 10,
		Ee:       "0",
	}
	sender := &expTestSender{}
	SendExpAndLevelUpWithRefresh(context.Background(), sender, spy, char, 100, true)

	if char.Ee != "0" {
		t.Fatalf("caller char mutated: ee=%q", char.Ee)
	}
	var upp, vp map[string]interface{}
	for _, call := range sender.calls {
		if call.method == "onUPP" {
			upp, _ = call.args[0].(map[string]interface{})
		}
		if call.method == "onInitViewProp" {
			vp, _ = call.args[0].(map[string]interface{})
		}
	}
	if upp == nil || vp == nil {
		t.Fatalf("missing callbacks: onUPP=%v onInitViewProp=%v", upp != nil, vp != nil)
	}
	if vp["finalAttack"].(int) < 500 {
		t.Fatalf("onInitViewProp finalAttack = %v, want >= 500", vp["finalAttack"])
	}
	if vp["finalHp"].(int) < 900 {
		t.Fatalf("onInitViewProp finalHp = %v, want >= 900", vp["finalHp"])
	}
	if vp["ee"] != "6" || upp["ee"] != "6" {
		t.Fatalf("ee mismatch: onUPP=%v onInitViewProp=%v, want \"6\"", upp["ee"], vp["ee"])
	}
}
