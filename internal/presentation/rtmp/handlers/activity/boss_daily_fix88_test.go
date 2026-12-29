// FIX_88 Part C handler tests: bossDailyGetData returns literal total=10 both with service and default payload.
package activity

import (
	"context"
	"testing"
	"time"

	appactivity "mcgame-server/internal/application/activity"
	domainchar "mcgame-server/internal/domain/character"
	"mcgame-server/internal/infrastructure/rtmp"
	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestFix88C_BossDailyGetData_TotalIs10WithServiceAndDefault(t *testing.T) {
	defaultHandler := NewHandler(nil, zap.NewNop())
	defRes, err := defaultHandler.BossDailyGetData(&rtmp.RPCContext{Context: context.Background(), ConnID: 1, CharacterID: "42"}, nil)
	if err != nil {
		t.Fatalf("default BossDailyGetData err = %v", err)
	}
	if defMap := defRes.(map[string]interface{}); defMap["total"] != 10 {
		t.Fatalf("default payload.total = %v, want 10", defMap["total"])
	}

	charRepo := memrepo.NewCharacters(&domainchar.Character{ID: 42, Name: "Tester"})
	svc := appactivity.NewBossDailyService(charRepo, zap.NewNop())
	svc.SetNowFunc(func() time.Time { return time.Date(2026, 8, 10, 12, 0, 0, 0, time.UTC) })
	wiredHandler := NewHandler(nil, zap.NewNop())
	wiredHandler.SetBossDailyService(svc)

	wiredRes, err := wiredHandler.BossDailyGetData(&rtmp.RPCContext{Context: context.Background(), ConnID: 2, CharacterID: "42"}, nil)
	if err != nil {
		t.Fatalf("wired BossDailyGetData err = %v", err)
	}
	if wiredMap := wiredRes.(map[string]interface{}); wiredMap["total"] != 10 {
		t.Fatalf("wired payload.total = %v, want 10", wiredMap["total"])
	}
}
