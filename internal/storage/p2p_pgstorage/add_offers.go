package p2p_pgstorage

import (
	"context"

	"github.com/KonstantinGorokhov/peer-to-peer/internal/models"
	"github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
	"github.com/samber/lo"
)

func (storage *PGStorage) UpsertOffer(ctx context.Context, offers []*models.Offer) error {
	query := storage.upsertQuery(offers)
	queryText, args, err := query.ToSql()

	if err != nil {
		return errors.Wrap(err, "generate query error")
	}
	_, err = storage.db.Exec(ctx, queryText, args...)
	if err != nil {
		err = errors.Wrap(err, "exec query")
	}
	return err
}

func (storage *PGStorage) upsertQuery(offers []*models.Offer) squirrel.Sqlizer {
	offerInfos := lo.Map(offers, func(info *models.Offer, _ int) *Offer {
		return &Offer{
			ID:              info.ID,
			SellerID:        info.SellerID,
			Price:           info.Price,
			AvailableAmount: info.AvailableAmount,
			CreatedAt:       info.CreatedAt,
		}
	})
	q := squirrel.Insert(offersTableName).Columns(
		IDColumnName,
		SellerIDColumnName,
		PriceColumnName,
		AvailableAmountColumnName,
		CreatedAtColumnName,
	).PlaceholderFormat(squirrel.Dollar)

	for _, info := range offerInfos {
		q = q.Values(info.ID, info.SellerID, info.Price, info.AvailableAmount, info.CreatedAt)
	}

	return q
}
