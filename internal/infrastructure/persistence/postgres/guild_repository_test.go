// Unit and optional live-DB tests verifying scanGuild reads all 19 columns including buildings JSONB.
package postgres

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type stubGuildScanner struct {
	values []interface{}
}

func (s *stubGuildScanner) Scan(dest ...interface{}) error {
	if len(dest) != len(s.values) {
		return fmt.Errorf("expected %d destination arguments in Scan, not %d", len(s.values), len(dest))
	}
	for i := range dest {
		switch d := dest[i].(type) {
		case *int64:
			*d = s.values[i].(int64)
		case *string:
			*d = s.values[i].(string)
		case *int:
			*d = s.values[i].(int)
		case *bool:
			*d = s.values[i].(bool)
		case **time.Time:
			if v, ok := s.values[i].(*time.Time); ok {
				*d = v
			}
		case *time.Time:
			*d = s.values[i].(time.Time)
		case *[]byte:
			*d = s.values[i].([]byte)
		default:
			return fmt.Errorf("unsupported dest type %T at index %d", dest[i], i)
		}
	}
	return nil
}

func TestScanGuild_All19Columns(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	reset := now.Add(-time.Hour)
	values := []interface{}{
		int64(7), "TestGuild", int64(42), 3, int64(123456), 12, 60,
		5, int64(999999), int64(55555), "Notice", "Desc",
		30, true, 77, &reset, now, now, []byte(`{"1":2,"5":5}`),
	}
	g, err := scanGuild(&stubGuildScanner{values: values})
	if err != nil {
		t.Fatalf("scanGuild failed: %v", err)
	}
	if g.ID != 7 || g.Name != "TestGuild" || g.LeaderID != 42 || g.Level != 3 {
		t.Fatalf("unexpected guild core fields: %+v", g)
	}
	if g.Experience != 123456 || g.Funds != 999999 || g.Population != 12 || g.MaxPopulation != 60 {
		t.Fatalf("unexpected guild numeric fields: %+v", g)
	}
	if g.Buildings[1] != 2 || g.Buildings[5] != 5 || len(g.Buildings) != 2 {
		t.Fatalf("unexpected buildings map: %+v", g.Buildings)
	}

	empty, err := scanGuild(&stubGuildScanner{values: append(values[:18], []byte(`{}`))})
	if err != nil {
		t.Fatalf("scanGuild empty buildings failed: %v", err)
	}
	if empty.Buildings == nil || len(empty.Buildings) != 0 {
		t.Fatalf("expected non-nil empty buildings map, got %#v", empty.Buildings)
	}

	_, err = scanGuild(&stubGuildScanner{values: values[:18]})
	if err == nil {
		t.Fatalf("expected error when scanner provides only 18 columns")
	}

	cols := strings.Split(guildSelectColumns, ",")
	if len(cols) != 19 {
		t.Fatalf("expected 19 guildSelectColumns, got %d", len(cols))
	}
}

func TestGuildRepository_LiveScanGuild1(t *testing.T) {
	dbURL := os.Getenv("MCGAME_TEST_DB_URL")
	if dbURL == "" {
		t.Skip("MCGAME_TEST_DB_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}
	defer pool.Close()

	repo := NewGuildRepository(&Database{pool: pool})
	for name, fn := range map[string]func() (interface{}, error){
		"GetByID":       func() (interface{}, error) { return repo.GetByID(ctx, 1) },
		"GetByName":     func() (interface{}, error) { return repo.GetByName(ctx, "Test") },
		"GetByMemberID": func() (interface{}, error) { return repo.GetByMemberID(ctx, 1) },
	} {
		raw, err := fn()
		if err != nil {
			t.Fatalf("%s failed: %v", name, err)
		}
		if raw == nil {
			t.Fatalf("%s returned nil for guild 1", name)
		}
	}
	g, err := repo.GetByID(ctx, 1)
	if err != nil || g == nil {
		t.Fatalf("GetByID(1) failed: %v", err)
	}
	if g.ID != 1 || g.Name != "Test" || g.Buildings == nil || len(g.Buildings) != 0 {
		t.Fatalf("unexpected live guild 1 state: id=%d name=%q buildings=%#v", g.ID, g.Name, g.Buildings)
	}
}
