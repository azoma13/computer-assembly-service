package model

import "time"

type PaymentMethod string

const (
	PaymentMethodUndefined PaymentMethod = "UNDEFINED"
	PaymentMethodCash      PaymentMethod = "CASH"
	PaymentMethodCard      PaymentMethod = "CARD"
	PaymentMethodSbp       PaymentMethod = "SBP"
)

type Payment struct {
	TransactionUUID string         `json:"transaction_uuid"`
	Method          *PaymentMethod `json:"method"`
	PaymentAt       time.Time      `json:"payment_at"`
}
