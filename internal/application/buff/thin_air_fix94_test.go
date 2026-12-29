// FIX_94: Thiếu Dưỡng Khí is a marker and changes no stat, even if its template row lists one.
package buff

import (
	"context"
	"testing"
	"time"

	"mcgame-server/internal/testsupport/memrepo"

	"go.uber.org/zap"
)

func TestThinAirChangesNoStats(t *testing.T) {
	gd := memrepo.GameData(t, map[string][]string{"TBL_BUFF": {`{"id":1175,"name":"Thiếu Dưỡng Khí","percent_flag":1,"prop1":1,"prop_num1":1}`}})
	svc := NewService(memrepo.NewBuffs(), gd, zap.NewNop())
	if _, err := svc.AddOrRefresh(context.Background(), 1, AddRequest{BuffID: 1175, BuffType: 1, Duration: time.Hour}); err != nil {
		t.Fatal(err)
	}
	got := svc.AggregateCharacterStatBonuses(context.Background(), 1)
	if len(got.Flat) != 0 || len(got.Percent) != 0 {
		t.Fatalf("stats changed: %+v", got)
	}
}
