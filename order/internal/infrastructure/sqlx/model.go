package postgres

import (
	"database/sql"
	"time"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/lib/pq"
)

type Order struct {
	UUID                 string         `db:"uuid"`
	UserUUID             sql.NullString `db:"user_uuid"`
	ComponentUUIDs       pq.StringArray `db:"component_uuids"`
	TotalPrice           float64        `db:"total_price"`
	Status               string         `db:"status"`
	Revision             int64          `db:"revision"`
	PendingPaymentMethod sql.NullString `db:"pending_payment_method"`
	UpdatedAt            *time.Time     `db:"updated_at"`
	CreatedAt            time.Time      `db:"created_at"`
}

type Payment struct {
	ID              int64     `db:"id"`
	OrderUUID       string    `db:"order_uuid"`
	TransactionUUID string    `db:"transaction_uuid"`
	PaymentMethod   string    `db:"payment_method"`
	PaymentAt       time.Time `db:"payment_at"`
}

func OrderDomainToDB(order orderDomain.Order) Order {
	return Order{
		UUID: order.UUID,
		UserUUID: sql.NullString{
			String: order.UserUUID,
			Valid:  order.UserUUID != "",
		},
		ComponentUUIDs: append(pq.StringArray{}, order.ComponentUUIDs...),
		TotalPrice:     order.TotalPrice,
		Status:         string(order.Status),
		UpdatedAt:      order.UpdatedAt,
		CreatedAt:      order.CreatedAt,
	}
}

func PaymentDomainToDB(payment orderDomain.Payment, orderUUID string) Payment {
	method := "UNDEFINED"
	if payment.PaymentMethod != nil {
		method = string(*payment.PaymentMethod)
	}
	return Payment{
		OrderUUID:       orderUUID,
		TransactionUUID: payment.TransactionUUID,
		PaymentMethod:   method,
		PaymentAt:       payment.PaymentAt,
	}
}

func OrderDBToDomain(orderDB *Order) *orderDomain.Order {
	return &orderDomain.Order{
		UUID:           orderDB.UUID,
		UserUUID:       orderDB.UserUUID.String,
		ComponentUUIDs: orderDB.ComponentUUIDs,
		TotalPrice:     orderDB.TotalPrice,
		Status:         orderDomain.OrderStatus(orderDB.Status),
		Revision:       orderDB.Revision,
		PaymentPending: orderDB.PendingPaymentMethod.Valid,
		UpdatedAt:      orderDB.UpdatedAt,
		CreatedAt:      orderDB.CreatedAt,
	}
}

func PaymentDBToDomain(paymentDB Payment) orderDomain.Payment {
	method := orderDomain.PaymentMethod(paymentDB.PaymentMethod)
	return orderDomain.Payment{
		TransactionUUID: paymentDB.TransactionUUID,
		PaymentMethod:   &method,
		PaymentAt:       paymentDB.PaymentAt,
	}
}

func OrderWithPaymentToDomain(orderDB Order, paymentDB *Payment) *orderDomain.Order {
	order := OrderDBToDomain(&orderDB)
	if paymentDB != nil {
		p := PaymentDBToDomain(*paymentDB)
		order.Payment = &p
	}
	return order
}
