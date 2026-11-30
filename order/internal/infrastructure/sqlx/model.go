package postgres

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/azoma13/computer-assembly-service/shared/money"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/lib/pq"
)

type Order struct {
	UUID                 string         `db:"uuid"`
	Name                 string         `db:"name"`
	UserUUID             sql.NullString `db:"user_uuid"`
	ComponentUUIDs       pq.StringArray `db:"component_uuids"`
	TotalPrice           string         `db:"total_price"`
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
		Name: order.Name,
		UserUUID: sql.NullString{
			String: order.UserUUID,
			Valid:  order.UserUUID != "",
		},
		ComponentUUIDs: append(pq.StringArray{}, order.ComponentUUIDs...),
		TotalPrice:     order.TotalPrice.String(),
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

func OrderDBToDomain(orderDB *Order) (*orderDomain.Order, error) {
	total, err := money.Parse(orderDB.TotalPrice)
	if err != nil {
		return nil, err
	}
	return &orderDomain.Order{
		UUID:           orderDB.UUID,
		Name:           orderDB.Name,
		UserUUID:       orderDB.UserUUID.String,
		ComponentUUIDs: orderDB.ComponentUUIDs,
		TotalPrice:     total,
		Status:         orderDomain.OrderStatus(orderDB.Status),
		Revision:       orderDB.Revision,
		PaymentPending: orderDB.PendingPaymentMethod.Valid,
		UpdatedAt:      orderDB.UpdatedAt,
		CreatedAt:      orderDB.CreatedAt,
	}, nil
}

func PaymentDBToDomain(paymentDB Payment) orderDomain.Payment {
	method := orderDomain.PaymentMethod(paymentDB.PaymentMethod)
	return orderDomain.Payment{
		TransactionUUID: paymentDB.TransactionUUID,
		PaymentMethod:   &method,
		PaymentAt:       paymentDB.PaymentAt,
	}
}

type orderWithPaymentRow struct {
	Order
	TransactionUUID sql.NullString `db:"payment_transaction_uuid"`
	PaymentMethod   sql.NullString `db:"payment_method"`
	PaymentAt       sql.NullTime   `db:"payment_at"`
}

func (row *orderWithPaymentRow) toDomain() (*orderDomain.Order, error) {
	order, err := OrderDBToDomain(&row.Order)
	if err != nil {
		return nil, err
	}
	if row.TransactionUUID.Valid {
		if !row.PaymentMethod.Valid || !row.PaymentAt.Valid {
			return nil, fmt.Errorf("incomplete payment for order %s", row.Order.UUID)
		}
		payment := PaymentDBToDomain(Payment{
			TransactionUUID: row.TransactionUUID.String,
			PaymentMethod:   row.PaymentMethod.String,
			PaymentAt:       row.PaymentAt.Time,
		})
		order.Payment = &payment
	}
	return order, nil
}
