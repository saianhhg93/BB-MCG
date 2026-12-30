// Config-to-seed expiry sync test for Cổ Đồng (item 3901).
package zombielair

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

func TestSeed3901MatchesConfigEndAt(t *testing.T) {
	seedPath := filepath.Join("..", "..", "..", "supabase", "seeds", "zzz_fix102_zombie_lair.sql")
	raw, err := os.ReadFile(seedPath)
	if err != nil {
		t.Fatalf("read seed %s: %v", seedPath, err)
	}
	text := strings.ToLower(string(raw))
	if got := strings.Count(text, "update "); got != 1 {
		t.Fatalf("expected exactly 1 update statement, got %d", got)
	}
	if !strings.Contains(text, "where id = 3901") {
		t.Fatalf("seed must target where id = 3901: %s", text)
	}
	re := regexp.MustCompile(`set\s+t\s*=\s*(\d+)`)
	m := re.FindStringSubmatch(text)
	if len(m) != 2 {
		t.Fatalf("could not parse set t = <stamp> from seed: %s", text)
	}
	gotStamp, err := strconv.ParseInt(m[1], 10, 64)
	if err != nil {
		t.Fatalf("parse stamp %q: %v", m[1], err)
	}
	wantStamp := CoinExpiryStamp(DefaultConfig().EndAt)
	if gotStamp != wantStamp {
		t.Fatalf("seed 3901 expiry=%d, config EndAt implies %d", gotStamp, wantStamp)
	}
}
