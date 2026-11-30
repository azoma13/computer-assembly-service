package order

import (
	"time"

	"github.com/azoma13/computer-assembly-service/shared/money"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

const MaxTotalPrice money.Amount = 999_999_999_999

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
		Name           string
		UserUUID       string
		ComponentUUIDs []string
		TotalPrice     money.Amount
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

	OrderFilter struct {
		UserUUID string
		Name     string
		Limit    int
		Offset   int64
	}

	UpdateOrder struct {
		DeleteComponentUUIDs []string
		AddComponentUUIDs    []string
	}
)
