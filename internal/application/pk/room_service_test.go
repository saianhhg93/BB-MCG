// Unit tests for PVP Room lobby, F02 currency grants (threePvpPnt, cbM), and SQLi-safe rank search.
package pk

import (
	"context"
	"strings"
	"testing"

	domainchar "mcgame-server/internal/domain/character"
	domainpk "mcgame-server/internal/domain/pk"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type pkTestRoomRepo struct {
	rows        []domainpk.PVPRankingEntry
	lastFilter  string
}

func (r *pkTestRoomRepo) UpsertPVPRanking(_ context.Context, e domainpk.PVPRankingEntry) (int, error) {
	for i := range r.rows {
		if r.rows[i].CharacterID == e.CharacterID && r.rows[i].Mode == e.Mode {
			r.rows[i].Points += e.Points
			return r.rows[i].Points, nil
		}
	}
	r.rows = append(r.rows, e)
	return e.Points, nil
}

func (r *pkTestRoomRepo) ListPVPRankingsSafe(_ context.Context, _, mode, nameFilter string, _ int) ([]domainpk.PVPRankingEntry, error) {
	r.lastFilter = nameFilter
	var out []domainpk.PVPRankingEntry
	for _, row := range r.rows {
		if row.Mode != mode {
			continue
		}
		if nameFilter != "" && !strings.Contains(strings.ToLower(row.CharName), strings.ToLower(nameFilter)) {
			continue
		}
		out = append(out, row)
	}
	return out, nil
}

type pkTestCharStore struct {
	chars map[int64]*domainchar.Character
}

func (s *pkTestCharStore) FindByID(_ context.Context, id int64) (*domainchar.Character, error) {
	return s.chars[id], nil
}
func (s *pkTestCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.chars[c.ID] = c
	return nil
}
func (s *pkTestCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}

func TestPVPRoomAndF02Currencies(t *testing.T) {
	c1 := domainchar.NewCharacter(uuid.New(), "ArenaLead", 1, 0)
	c1.ID, c1.Level = 1, 80
	c2 := domainchar.NewCharacter(uuid.New(), "ArenaMate", 2, 0)
	c2.ID, c2.Level = 2, 82

	repo := &pkTestRoomRepo{}
	svc := NewRoomService(repo, &pkTestCharStore{chars: map[int64]*domainchar.Character{1: c1, 2: c2}}, zap.NewNop())

	roomDTO, ok := svc.CreateRoom(context.Background(), 1)
	if !ok || roomDTO["id"] != 1 {
		t.Fatalf("CreateRoom failed: %#v", roomDTO)
	}
	if _, _, okPass := svc.UpdatePass(1, "1234"); !okPass {
		t.Fatalf("UpdatePass failed")
	}
	if _, _, badJoin := svc.JoinRoom(context.Background(), 2, 1, "9999"); badJoin {
		t.Fatalf("expected wrong password join to fail")
	}
	if _, _, goodJoin := svc.JoinRoom(context.Background(), 2, 1, "1234"); !goodJoin {
		t.Fatalf("expected right password join to succeed")
	}
	if isLead, _, _, _, _, toggled := svc.ToggleReadyOrStart(context.Background(), 2); isLead || !toggled {
		t.Fatalf("member ready toggle failed")
	}
	if isLead, _, _, qState, _, started := svc.ToggleReadyOrStart(context.Background(), 1); !isLead || !started || qState != 2 {
		t.Fatalf("leader start queue failed: qState=%d started=%v", qState, started)
	}
	if c1.ThreePvpPoint != 0 {
		t.Fatalf("queue toggle must not grant threePvpPnt before battle, got %d", c1.ThreePvpPoint)
	}
	svc.GrantThreePVPCompletion(context.Background(), 1)
	if c1.ThreePvpPoint != ThreePVPAwardTokens {
		t.Fatalf("expected %d threePvpPnt granted on completion, got %d", ThreePVPAwardTokens, c1.ThreePvpPoint)
	}

	svc.GrantCrossBattleKill(context.Background(), 1, 50)
	if c1.AchillesMedal != CrossBattleMedalGrant {
		t.Fatalf("expected %d cbM granted, got %d", CrossBattleMedalGrant, c1.AchillesMedal)
	}
	sqliRank := svc.ListCrossBattleRank(context.Background(), "'; DROP TABLE player.pvp_rankings; --")
	if len(sqliRank) != 0 || repo.lastFilter == "" {
		t.Fatalf("SQLi filter should safely return empty list, got %#v", sqliRank)
	}
}
