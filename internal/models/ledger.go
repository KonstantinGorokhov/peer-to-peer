package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Ledger struct {
	ID        int64
	OrderID   uuid.UUID
	UserID    uuid.UUID
	Operation string
	Amount    decimal.Decimal
	CreatedAt time.Time
}

const (
	OperationLock        = "LOCK"
	OperationUnlock      = "UNLOCK"
	OperationTransferOut = "TRANSFER_OUT"
	OperationTransferIn  = "TRANSFER_IN"
)
