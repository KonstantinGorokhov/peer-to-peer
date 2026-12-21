package p2p_pgstorage

import (
	"context"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/google/uuid"
	"github.com/pkg/errors"
)

func (storage *PGStorage) GetOffersByIDs(ctx context.Context, ids []uuid.UUID) ([]*models.Offer, error) {
	query := storage.getQuery(ids)
	queryText, args, err := query.ToSql()

	if err != nil {
		return nil, errors.Wrap(err, "generate query error")
	}
	rows, err := storage.db.Query(ctx, queryText, args...)
	if err != nil {
		return nil, errors.Wrap(err, "quering error")
	}
	var offers []*models.Offer
	for rows.Next() {
		var o models.Offer
		if err := rows.Scan(&o.ID, &o.SellerID, &o.Price, &o.AvailableAmount, &o.CreatedAt); err != nil {
			return nil, errors.Wrap(err, "failed to scan row")
		}
		offers = append(offers, &o)
	}
	defer rows.Close()

	if err := rows.Err(); err != nil {
		return nil, errors.Wrap(err, "iterate offers")
	}
	return offers, nil
}

func (storage *PGStorage) getQuery(ids []uuid.UUID) squirrel.Sqlizer {
	q := squirrel.Select(
		IDColumnName,
		SellerIDColumnName,
		PriceColumnName,
		AvailableAmountColumnName,
		CreatedAtColumnName,
	).From(offersTableName).Where(squirrel.Eq{IDColumnName: ids}).PlaceholderFormat(squirrel.Dollar)

	return q
}
