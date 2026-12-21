package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Offer struct {
	ID              uuid.UUID
	SellerID        uuid.UUID
	Price           decimal.Decimal
	AvailableAmount decimal.Decimal
	CreatedAt       time.Time
}
