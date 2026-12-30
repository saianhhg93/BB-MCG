// Unit tests for Magic King service: pos 10 swap formation contract, enroll, award, mobai, and practice.
package magicking

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domainpet "mcgame-server/internal/domain/pet"
	domainpk "mcgame-server/internal/domain/pk"
	"mcgame-server/pkg/gametime"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mkTestRepo struct {
	entries map[int64]domainpk.MagicKingEntry
}

func (r *mkTestRepo) UpsertMagicKingEntry(_ context.Context, entry domainpk.MagicKingEntry, delta int) error {
	cur := r.entries[entry.CharacterID]
	entry.WorshipCount = cur.WorshipCount + delta
	r.entries[entry.CharacterID] = entry
	return nil
}
func (r *mkTestRepo) ReleaseMagicKingAward(_ context.Context, _ string, cid int64) error {
	e := r.entries[cid]
	e.AwardClaimed = false
	r.entries[cid] = e
	return nil
}
func (r *mkTestRepo) ListMagicKingEntries(context.Context, string, string) ([]domainpk.MagicKingEntry, error) {
	var out []domainpk.MagicKingEntry
	for _, e := range r.entries {
		out = append(out, e)
	}
	return out, nil
}
func (r *mkTestRepo) GetMagicKingEntry(_ context.Context, _ string, cid int64) (*domainpk.MagicKingEntry, error) {
	e, ok := r.entries[cid]
	if !ok {
		return nil, nil
	}
	return &e, nil
}

type mkCharStore struct {
	c *domainchar.Character
}

func (s *mkCharStore) FindByID(context.Context, int64) (*domainchar.Character, error) { return s.c, nil }
func (s *mkCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.c = c
	return nil
}
func (s *mkCharStore) UpdatePosition(context.Context, int64, domainchar.Position) error { return nil }

type mkPetStore struct {
	pets []*domainpet.Pet
}

func (s *mkPetStore) FindByCharacterID(context.Context, int64) ([]*domainpet.Pet, error) {
	return s.pets, nil
}

func TestMagicKingFormationSwapAndFlow(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "MagicKing", 1, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 88, 120, 50, 300000
	pets := []*domainpet.Pet{
		{ID: 101, CharacterID: 88, Level: 100, IsFollowing: true},
		{ID: 102, CharacterID: 88, Level: 100},
		{ID: 103, CharacterID: 88, Level: 100},
		{ID: 104, CharacterID: 88, Level: 100},
		{ID: 105, CharacterID: 88, Level: 100},
	}
	repo := &mkTestRepo{entries: map[int64]domainpk.MagicKingEntry{}}
	svc := NewService(repo, &mkCharStore{c: c}, &mkPetStore{pets: pets}, nil, zap.NewNop())
	svc.nowFn = func() time.Time { return time.Date(2026, 10, 7, 12, 0, 0, 0, gametime.ICT) }
	ctx := context.Background()

	seats := []domainpk.MagicKingSeat{
		{Pos: 11, PID: 102},
		{Pos: 12, PID: 103},
		{Pos: 16, PID: 104},
		{Pos: 17, PID: 105},
	}
	saveRes := svc.SaveFormation(ctx, 88, seats, true)
	if saveRes["flag"] != true {
		t.Fatalf("SaveFormation failed: %#v", saveRes)
	}
	dataMap := saveRes["data"].(map[string]interface{})
	returnedSeats := dataMap["seats"].([]map[string]interface{})
	foundSwapPos10 := false
	for _, s := range returnedSeats {
		if s["pos"] == MKCharPos && s["pid"] == int64(101) {
			foundSwapPos10 = true
		}
	}
	if !foundSwapPos10 {
		t.Fatalf("expected fightPid=101 at pos=10 when swapped=true, got %#v", returnedSeats)
	}

	if enrollRes := svc.Enroll(ctx, 88); enrollRes["flag"] != true {
		t.Fatalf("Enroll failed: %#v", enrollRes)
	}
	if code, _ := svc.Mobai(ctx, 88, 0); code != MKPracticeFreeMsg || c.MoneyBind != 100000 {
		t.Fatalf("Mobai failed: code=%d MoneyBind=%d", code, c.MoneyBind)
	}
	if pRes, rEvt, eEvt := svc.Practice(ctx, 88); pRes["flag"] != true || rEvt == nil || eEvt == nil {
		t.Fatalf("Practice failed: res=%#v", pRes)
	}
	if qRes, qEvt := svc.PracticeQuit(ctx, 88); qRes["flag"] != true || qEvt["quit"] != true {
		t.Fatalf("PracticeQuit failed: res=%#v evt=%#v", qRes, qEvt)
	}
}
