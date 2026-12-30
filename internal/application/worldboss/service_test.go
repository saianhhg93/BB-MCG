// Unit tests for World Boss service: inspire buffs, gold revive, battle check, ranks, and awards.
package worldboss

import (
	"context"
	"testing"
	"time"

	domainchar "mcgame-server/internal/domain/character"
	domaincombat "mcgame-server/internal/domain/combat"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type wbTestRepo struct {
	rows map[int64]domaincombat.WorldBossProgress
}

func (r *wbTestRepo) UpsertWorldBossProgress(_ context.Context, d time.Time, entry domaincombat.WorldBossProgress) (*domaincombat.WorldBossProgress, error) {
	cur := r.rows[entry.CharacterID]
	cur.EventDate = d
	cur.CharacterID = entry.CharacterID
	cur.CharName = entry.CharName
	cur.ClassID = entry.ClassID
	cur.Damage += entry.Damage
	if entry.StrongLevel > cur.StrongLevel {
		cur.StrongLevel = entry.StrongLevel
	}
	cur.AutoBattle = entry.AutoBattle
	cur.AwardClaimed = cur.AwardClaimed || entry.AwardClaimed
	r.rows[entry.CharacterID] = cur
	cp := cur
	return &cp, nil
}

func (r *wbTestRepo) ReleaseWorldBossAward(_ context.Context, _ time.Time, charID int64) error {
	cur := r.rows[charID]
	cur.AwardClaimed = false
	r.rows[charID] = cur
	return nil
}

func (r *wbTestRepo) ListWorldBossRanks(context.Context, time.Time, int) ([]domaincombat.WorldBossProgress, error) {
	var out []domaincombat.WorldBossProgress
	for _, row := range r.rows {
		out = append(out, row)
	}
	return out, nil
}

type wbCharStore struct {
	c *domainchar.Character
}

func (s *wbCharStore) FindByID(context.Context, int64) (*domainchar.Character, error) { return s.c, nil }
func (s *wbCharStore) Update(_ context.Context, c *domainchar.Character) error {
	s.c = c
	return nil
}

func TestWorldBossFlow(t *testing.T) {
	c := domainchar.NewCharacter(uuid.New(), "BossSlayer", 2, 0)
	c.ID, c.Level, c.Gold, c.MoneyBind = 8, 90, 100, 500000
	repo := &wbTestRepo{rows: map[int64]domaincombat.WorldBossProgress{}}
	svc := NewService(repo, &wbCharStore{c: c}, nil, zap.NewNop())
	svc.rngFn = func(int) int { return 0 }

	_, newLv, ok, _, _, err := svc.StrongBattle(context.Background(), 8, 2)
	if err != nil || !ok || newLv != 1 || c.MoneyBind != 250000 {
		t.Fatalf("Silver inspire failed: lv=%d ok=%v mb=%d err=%v", newLv, ok, c.MoneyBind, err)
	}
	_, hp, updated, ranks, err := svc.ReliveNow(context.Background(), 8)
	if err != nil || c.Gold != 90 || hp >= WorldBossMaxHP || updated == nil || len(ranks) != 1 {
		t.Fatalf("ReliveNow failed: gold=%d hp=%d err=%v", c.Gold, hp, err)
	}
	_, res, err := svc.TakeAward(context.Background(), 8)
	if err != nil || res["hurt"].(int64) <= 0 {
		t.Fatalf("TakeAward failed: %#v err=%v", res, err)
	}
}
