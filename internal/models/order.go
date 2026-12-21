package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Order struct {
	ID         uuid.UUID
	OfferID    uuid.UUID
	BuyerID    uuid.UUID
	Amount     decimal.Decimal
	FiatAmount decimal.Decimal
	Status     string
	CreatedAt  time.Time
}

const (
	OrderStatusCreated   = "CREATED"
	OrderStatusConfirmed = "CONFIRMED"
	OrderStatusCompleted = "COMPLETED"
	OrderStatusCancelled = "CANCELLED"
)
