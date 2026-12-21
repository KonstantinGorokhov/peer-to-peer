package p2p_pgstorage

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pkg/errors"
)

type PGStorage struct {
	db *pgxpool.Pool
}

func NewPGStorage(connString string) (*PGStorage, error) {

	config, err := pgxpool.ParseConfig(connString)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка парсинга конфига")
	}

	db, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, errors.Wrap(err, "ошибка подключения")
	}
	storage := &PGStorage{
		db: db,
	}
	err = storage.initTables()
	if err != nil {
		return nil, err
	}

	return storage, nil
}

func (storage *PGStorage) initTables() error {
	offersSQL := fmt.Sprintf(`
        CREATE SCHEMA IF NOT EXISTS p2p;

        CREATE TABLE IF NOT EXISTS %s (
            %s UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            %s UUID NOT NULL,
            %s NUMERIC NOT NULL CHECK (price > 0),
            %s NUMERIC NOT NULL CHECK (available_amount >= 0),
            %s TIMESTAMPTZ NOT NULL DEFAULT NOW()
        );`,
		offersTableName,
		IDColumnName,
		SellerIDColumnName,
		PriceColumnName,
		AvailableAmountColumnName,
		CreatedAtColumnName,
	)

	ordersSQL := fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            %s UUID NOT NULL REFERENCES %s(id),
            %s UUID NOT NULL,
            %s NUMERIC NOT NULL CHECK (amount > 0),
            %s NUMERIC NOT NULL CHECK (fiat_amount > 0),
            %s TEXT NOT NULL DEFAULT 'CREATED'
                CHECK (status IN (
                    'CREATED',
                    'CONFIRMED',
                    'COMPLETED',
                    'CANCELLED'
                )),
            %s TIMESTAMPTZ NOT NULL DEFAULT NOW()
        );`,
		ordersTableName,
		IDColumnName,
		OfferIDColumnName,
		offersTableName,
		BuyerIDColumnName,
		AmountColumnName,
		FiatAmountColumnName,
		StatusColumnName,
		CreatedAtColumnName,
	)

	outboxSQL := fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s UUID PRIMARY KEY DEFAULT gen_random_uuid(),
            %s TEXT NOT NULL,
            %s JSONB NOT NULL,
            %s TIMESTAMPTZ NOT NULL DEFAULT NOW(),
            %s TIMESTAMPTZ
        );`,
		outboxTableName,
		IDColumnName,
		TopicColumnName,
		PayloadColumnName,
		CreatedAtColumnName,
		PublishedAtColumnName,
	)

	_, err := storage.db.Exec(
		context.Background(),
		offersSQL+ordersSQL+outboxSQL,
	)
	if err != nil {
		return errors.Wrap(err, "initialize p2p tables")
	}

	return nil
}
