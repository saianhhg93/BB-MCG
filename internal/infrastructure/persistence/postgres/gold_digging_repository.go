// Đào Kim Ma Lực: the list of goods and the shelf of each character.
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	domain "mcgame-server/internal/domain/golddigging"
	pkgerrors "mcgame-server/pkg/errors"

	"github.com/jackc/pgx/v5"
)

type GoldDiggingRepository struct {
	db *Database
}

func NewGoldDiggingRepository(db *Database) *GoldDiggingRepository {
	return &GoldDiggingRepository{db: db}
}

func (r *GoldDiggingRepository) Goods(ctx context.Context) ([]domain.Good, error) {
	rows, err := r.db.pool.Query(ctx, "select item_id, name, amount, price, weight from data.gold_digging_goods()")
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read gold digging goods")
	}
	goods, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (good domain.Good, err error) {
		err = row.Scan(&good.ItemID, &good.Name, &good.Amount, &good.Price, &good.Weight)
		return good, err
	})
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read gold digging goods")
	}
	return goods, nil
}

func (r *GoldDiggingRepository) Shelf(ctx context.Context, charID int64) (*domain.Shelf, error) {
	var shelf domain.Shelf
	var slots []byte
	err := r.db.pool.QueryRow(ctx, "select day, free_used, slots from player.gold_digging_shelf($1)", charID).Scan(&shelf.Day, &shelf.FreeUsed, &slots)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err == nil {
		err = json.Unmarshal(slots, &shelf.Slots)
	}
	if err != nil {
		return nil, pkgerrors.Wrap(err, "failed to read gold digging shelf")
	}
	return &shelf, nil
}

func (r *GoldDiggingRepository) SaveShelf(ctx context.Context, charID int64, shelf *domain.Shelf) error {
	slots, err := json.Marshal(shelf.Slots)
	if err == nil {
		_, err = r.db.pool.Exec(ctx, "select player.save_gold_digging_shelf($1, $2, $3, $4::jsonb)", charID, shelf.Day, shelf.FreeUsed, string(slots))
	}
	if err != nil {
		return pkgerrors.Wrap(err, "failed to save gold digging shelf")
	}
	return nil
}
