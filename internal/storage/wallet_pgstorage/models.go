package wallet_pgstorage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Balance struct {
	UserID    uuid.UUID       `db:"user_id"`
	Available decimal.Decimal `db:"available"`
	Locked    decimal.Decimal `db:"locked"`
}

type Ledger struct {
	ID        int64           `db:"id"`
	OrderID   uuid.UUID       `db:"order_id"`
	UserID    uuid.UUID       `db:"user_id"`
	Operation string          `db:"operation"`
	Amount    decimal.Decimal `db:"amount"`
	CreatedAt time.Time       `db:"created_at"`
}

type Outbox struct {
	ID          uuid.UUID       `db:"id"`
	Topic       string          `db:"topic"`
	Payload     json.RawMessage `db:"payload"`
	CreatedAt   time.Time       `db:"created_at"`
	PublishedAt *time.Time      `db:"published_at"`
}

type ProcessedEvent struct {
	EventID     uuid.UUID `db:"event_id"`
	ProcessedAt time.Time `db:"processed_at"`
}

const (
	balancesTableName        = "wallet.balances"
	ledgerTableName          = "wallet.ledger"
	outboxTableName          = "wallet.outbox"
	processedEventsTableName = "wallet.processed_events"

	IDColumnName          = "id"
	UserIDColumnName      = "user_id"
	OrderIDColumnName     = "order_id"
	AvailableColumnName   = "available"
	LockedColumnName      = "locked"
	OperationColumnName   = "operation"
	AmountColumnName      = "amount"
	CreatedAtColumnName   = "created_at"
	TopicColumnName       = "topic"
	PayloadColumnName     = "payload"
	PublishedAtColumnName = "published_at"
	EventIDColumnName     = "event_id"
	ProcessedAtColumnName = "processed_at"
)
