package order

import (
	"time"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

type OrderStatus string

const (
	OrderStatusExpectPayment OrderStatus = "EXPECT_PAYMENT"
	OrderStatusPaid          OrderStatus = "PAID"
	OrderStatusInProgress    OrderStatus = "IN_PROGRESS"
	OrderStatusCompleted     OrderStatus = "COMPLETED"
	OrderStatusCancelled     OrderStatus = "CANCELLED"
)

type PaymentMethod string

const (
	PaymentMethodUndefined PaymentMethod = "UNDEFINED"
	PaymentMethodCash      PaymentMethod = "CASH"
	PaymentMethodCard      PaymentMethod = "CARD"
	PaymentMethodSbp       PaymentMethod = "SBP"
)

type PaymentStatus string

type (
	Order struct {
		UUID           string
		UserUUID       string
		ComponentUUIDs []string
		TotalPrice     float64
		Status         OrderStatus
		Revision       int64
		PaymentPending bool
		UpdatedAt      *time.Time
		CreatedAt      time.Time

		Payment    *Payment
		Components []*componentDomain.Component
	}

	Payment struct {
		TransactionUUID string
		PaymentMethod   *PaymentMethod
		PaymentAt       time.Time
	}

	OrderFilter struct{}

	UpdateOrder struct {
		DeleteComponentUUIDs []string
		AddComponentUUIDs    []string
	}
)
