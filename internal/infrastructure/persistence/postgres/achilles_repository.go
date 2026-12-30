// Trận Chiến Achilles rows of one Saturday: the wins of every fighter, and how often each player attacked each other player.
package postgres

import (
	"context"

	appachilles "mcgame-server/internal/application/achilles"
	domain "mcgame-server/internal/domain/achilles"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type AchillesRepository struct {
	db *Database
}

func NewAchillesRepository(db *Database) *AchillesRepository { return &AchillesRepository{db: db} }

func scanAchillesFighter(row pgx.CollectableRow) (appachilles.Fighter, error) {
	var f appachilles.Fighter
	err := row.Scan(&f.CharacterID, &f.Name, &f.Level, &f.SpikeWins, &f.Total)
	return f, err
}

func (r *AchillesRepository) Win(ctx context.Context, contest string, charID int64, bySpike bool) (appachilles.Fighter, error) {
	rows, err := r.db.pool.Query(ctx, "select * from player.achilles_win($1::text::date, $2, $3, $4)", contest, charID, bySpike, domain.SpikeWinsCap)
	if err != nil {
		return appachilles.Fighter{}, pkgerrors.Wrap(err, "failed to count achilles win")
	}
	f, err := pgx.CollectExactlyOneRow(rows, scanAchillesFighter)
	if err != nil {
		return appachilles.Fighter{}, pkgerrors.Wrap(err, "failed to read achilles win")
	}
	return f, nil
}

func (r *AchillesRepository) Board(ctx context.Context, contest string) ([]appachilles.Fighter, error) {
	rows, err := r.db.pool.Query(ctx, "select * from player.achilles_board($1::text::date, $2)", contest, domain.SpikeWinsCap)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to query achilles board")
	}
	out, err := pgx.CollectRows(rows, scanAchillesFighter)
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read achilles board")
	}
	return out, nil
}

func (r *AchillesRepository) Attack(ctx context.Context, contest string, attackerID, targetID int64, limit int) (ok bool, err error) {
	if err = r.db.pool.QueryRow(ctx, "select player.achilles_attack($1::text::date, $2, $3, $4)", contest, attackerID, targetID, limit).Scan(&ok); err != nil {
		return false, pkgerrors.Wrap(err, "failed to claim achilles attack")
	}
	return ok, nil
}

func (r *AchillesRepository) TakeBack(ctx context.Context, contest string, attackerID, targetID int64) error {
	if _, err := r.db.pool.Exec(ctx, "select player.achilles_take_back($1::text::date, $2, $3)", contest, attackerID, targetID); err != nil {
		return pkgerrors.Wrap(err, "failed to take back achilles attack")
	}
	return nil
}
