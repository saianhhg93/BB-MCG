// Unit tests verifying F03 dual-key emission for petPK/petArenaActPoint and paPnt/petArenaPoint.
package petarena

import (
	"context"
	"testing"

	apppetarena "mcgame-server/internal/application/petarena"
	domainchar "mcgame-server/internal/domain/character"
	domainarena "mcgame-server/internal/domain/petarena"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type dualEmitArenaRepo struct{}

func (r *dualEmitArenaRepo) GetRanking(context.Context, int64, int) (*domainarena.ArenaRanking, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) GetOrCreateRanking(context.Context, int64, int) (*domainarena.ArenaRanking, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) SaveRanking(context.Context, *domainarena.ArenaRanking) error { return nil }
func (r *dualEmitArenaRepo) GetTopRankings(context.Context, int, int, int) ([]*domainarena.ArenaRanking, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) GetRank(context.Context, int64, int) (int, error) { return 1, nil }
func (r *dualEmitArenaRepo) SaveBattle(context.Context, *domainarena.ArenaBattle) error {
	return nil
}
func (r *dualEmitArenaRepo) GetBattle(context.Context, int64) (*domainarena.ArenaBattle, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) GetBattleHistory(context.Context, int64, int) ([]*domainarena.ArenaBattle, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) GetReward(context.Context, int64, int) (*domainarena.ArenaReward, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) SaveReward(context.Context, *domainarena.ArenaReward) error { return nil }
func (r *dualEmitArenaRepo) FindOpponents(context.Context, int64, int, int, int) ([]*domainarena.ArenaRanking, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) GetFightConfig(context.Context, int64, string) (*domainarena.FightConfig, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) SaveFightConfig(context.Context, *domainarena.FightConfig) error {
	return nil
}
func (r *dualEmitArenaRepo) GetEntry(context.Context, int64, int) (*domainarena.Entry, error) {
	return nil, nil
}
func (r *dualEmitArenaRepo) SaveEntry(context.Context, *domainarena.Entry) error { return nil }
func (r *dualEmitArenaRepo) ListEntries(context.Context, int, int) ([]*domainarena.Entry, error) {
	return nil, nil
}

type dualEmitCharRepo struct {
	char *domainchar.Character
}

func (r *dualEmitCharRepo) FindByID(context.Context, int64) (*domainchar.Character, error) {
	return r.char, nil
}
func (r *dualEmitCharRepo) FindByAccountID(context.Context, uuid.UUID) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *dualEmitCharRepo) FindByMapID(context.Context, int) ([]*domainchar.Character, error) {
	return nil, nil
}
func (r *dualEmitCharRepo) FindByName(context.Context, string) (*domainchar.Character, error) {
	return nil, nil
}
func (r *dualEmitCharRepo) Create(context.Context, *domainchar.Character) error { return nil }
func (r *dualEmitCharRepo) Update(_ context.Context, c *domainchar.Character) error {
	r.char = c
	return nil
}
func (r *dualEmitCharRepo) Delete(context.Context, int64) error                 { return nil }
func (r *dualEmitCharRepo) ExistsByName(context.Context, string) (bool, error)  { return false, nil }
func (r *dualEmitCharRepo) UpdatePosition(context.Context, int64, domainchar.Position) error {
	return nil
}
func (r *dualEmitCharRepo) UpdateStats(context.Context, int64, int, int, int) error { return nil }

func TestPetArenaDualEmitKeys(t *testing.T) {
	char := domainchar.NewCharacter(uuid.New(), "arena_hero", 1, 0)
	char.ID = 55
	char.PetArenaPoint = 10
	char.PetArenaActPoint = 25

	dto := char.ToDTO()
	if dto["paPnt"] != 10 || dto["petArenaPoint"] != 10 {
		t.Fatalf("ToDTO paPnt/petArenaPoint mismatch: paPnt=%v petArenaPoint=%v", dto["paPnt"], dto["petArenaPoint"])
	}
	if dto["petPK"] != 25 || dto["petArenaActPoint"] != 25 {
		t.Fatalf("ToDTO petPK/petArenaActPoint mismatch: petPK=%v petArenaActPoint=%v", dto["petPK"], dto["petArenaActPoint"])
	}

	arenaSvc := apppetarena.NewService(&dualEmitArenaRepo{}, nil, zap.NewNop())
	arenaSvc.SetCharacterRepository(&dualEmitCharRepo{char: char})

	r1, err := arenaSvc.AwardFightCurrencies(context.Background(), 55, true, false)
	if err != nil || r1.ArenaPointsGain != 20 || r1.ActPointsGain != 0 {
		t.Fatalf("normal PetArenaFight reward mismatch: %+v err=%v", r1, err)
	}
	if char.PetArenaPoint != 30 || char.PetArenaActPoint != 25 {
		t.Fatalf("unexpected points after normal fight: pa=%d act=%d", char.PetArenaPoint, char.PetArenaActPoint)
	}

	r2, err := arenaSvc.AwardFightCurrencies(context.Background(), 55, true, true)
	if err != nil || r2.ArenaPointsGain != 20 || r2.ActPointsGain != 15 {
		t.Fatalf("activity PetArenaFightActivity reward mismatch: %+v err=%v", r2, err)
	}
	if char.PetArenaPoint != 50 || char.PetArenaActPoint != 40 {
		t.Fatalf("unexpected points after activity fight: pa=%d act=%d", char.PetArenaPoint, char.PetArenaActPoint)
	}
}
