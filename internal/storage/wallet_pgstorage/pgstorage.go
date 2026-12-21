package wallet_pgstorage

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

func (s *PGStorage) initTables() error {
	balancesSQL := fmt.Sprintf(`
        CREATE SCHEMA IF NOT EXISTS wallet;

        CREATE TABLE IF NOT EXISTS %s (
            %s UUID PRIMARY KEY,
            %s NUMERIC NOT NULL DEFAULT 0 CHECK (available >= 0),
            %s NUMERIC NOT NULL DEFAULT 0 CHECK (locked >= 0)
        );`,
		balancesTableName,
		UserIDColumnName,
		AvailableColumnName,
		LockedColumnName,
	)

	ledgerSQL := fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s BIGSERIAL PRIMARY KEY,
            %s UUID NOT NULL,
            %s UUID NOT NULL REFERENCES %s(user_id),
            %s TEXT NOT NULL CHECK (operation IN (
                'LOCK',
                'UNLOCK',
                'TRANSFER_OUT',
                'TRANSFER_IN'
            )),
            %s NUMERIC NOT NULL CHECK (amount > 0),
            %s TIMESTAMPTZ NOT NULL DEFAULT NOW(),

            UNIQUE (order_id, user_id, operation)
        );`,
		ledgerTableName,
		IDColumnName,
		OrderIDColumnName,
		UserIDColumnName,
		balancesTableName,
		OperationColumnName,
		AmountColumnName,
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

	processedEventsSQL := fmt.Sprintf(`
        CREATE TABLE IF NOT EXISTS %s (
            %s UUID PRIMARY KEY,
            %s TIMESTAMPTZ NOT NULL DEFAULT NOW()
        );`,
		processedEventsTableName,
		EventIDColumnName,
		ProcessedAtColumnName,
	)

	_, err := s.db.Exec(
		context.Background(),
		balancesSQL+ledgerSQL+outboxSQL+processedEventsSQL,
	)
	if err != nil {
		return errors.Wrap(err, "initialize wallet tables")
	}

	return nil
}
