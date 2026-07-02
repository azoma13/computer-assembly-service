package order

import "context"

type OrderRepository interface {
	ByID(ctx context.Context, uuid string) (*Order, error)
	Create(ctx context.Context, order Order) (string, error)
	Delete(cxt context.Context, uuid string) error
	List(ctx context.Context, orderFilter OrderFilter) ([]*Order, error)
	Update(ctx context.Context, order Order) error
}

type PaymentRepository interface {
	Create(ctx context.Context, orderUUID string, payment Payment) (int64, error)
}
