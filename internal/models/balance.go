package models

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Balance struct {
	UserID    uuid.UUID
	Available decimal.Decimal
	Locked    decimal.Decimal
}

type Reservation struct {
	OrderID uuid.UUID
	UserID  uuid.UUID
	Amount  decimal.Decimal
}
