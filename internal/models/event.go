package models

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Event struct {
	ID       uuid.UUID       `json:"id"`
	OrderID  uuid.UUID       `json:"order_id"`
	SellerID uuid.UUID       `json:"seller_id"`
	BuyerID  uuid.UUID       `json:"buyer_id"`
	Amount   decimal.Decimal `json:"amount"`
}

const (
	TopicOrderConfirmed = "order.confirmed"
	TopicOrderCancelled = "order.cancelled"
	TopicTransferDone   = "wallet.transfer.done"
)
