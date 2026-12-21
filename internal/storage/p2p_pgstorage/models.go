package p2p_pgstorage

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Offer struct {
	ID              uuid.UUID       `db:"id"`
	SellerID        uuid.UUID       `db:"seller_id"`
	Price           decimal.Decimal `db:"price"`
	AvailableAmount decimal.Decimal `db:"available_amount"`
	CreatedAt       time.Time       `db:"created_at"`
}

type Order struct {
	ID         uuid.UUID       `db:"id"`
	OfferID    uuid.UUID       `db:"offer_id"`
	BuyerID    uuid.UUID       `db:"buyer_id"`
	Amount     decimal.Decimal `db:"amount"`
	FiatAmount decimal.Decimal `db:"fiat_amount"`
	Status     string          `db:"status"`
	CreatedAt  time.Time       `db:"created_at"`
}

type Outbox struct {
	ID          uuid.UUID       `db:"id"`
	Topic       string          `db:"topic"`
	Payload     json.RawMessage `db:"payload"`
	CreatedAt   time.Time       `db:"created_at"`
	PublishedAt *time.Time      `db:"published_at"`
}

const (
	offersTableName = "p2p.offers"
	ordersTableName = "p2p.orders"
	outboxTableName = "p2p.outbox"

	IDColumnName              = "id"
	SellerIDColumnName        = "seller_id"
	BuyerIDColumnName         = "buyer_id"
	OfferIDColumnName         = "offer_id"
	PriceColumnName           = "price"
	AvailableAmountColumnName = "available_amount"
	AmountColumnName          = "amount"
	FiatAmountColumnName      = "fiat_amount"
	StatusColumnName          = "status"
	CreatedAtColumnName       = "created_at"
	TopicColumnName           = "topic"
	PayloadColumnName         = "payload"
	PublishedAtColumnName     = "published_at"
)
