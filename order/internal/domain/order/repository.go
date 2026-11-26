package order

import "context"

type OrderRepository interface {
	ByID(ctx context.Context, uuid string) (*Order, error)
	Create(ctx context.Context, order Order) (string, error)
	Delete(ctx context.Context, uuid string) error
	// List возвращает список заказов, соответствующих фильтру.
	List(ctx context.Context, orderFilter OrderFilter) ([]*Order, error)
	// UpdateComponents обновляет компоненты заказа в базе данных.
	UpdateComponents(ctx context.Context, order Order) error
}

// PaymentRepository интерфейс для работы с платежами в контексте заказов. Он определяет методы для подготовки и завершения платежей.
type PaymentRepository interface {
	// PreparePayment резервирует заказ и возвращает сохраненный платеж при повторной попытке.
	PreparePayment(ctx context.Context, orderUUID, userUUID string, method PaymentMethod) (*Payment, error)
	// CompletePayment сообщает, был ли этот вызов успешным и создал ли он новый платеж.
	CompletePayment(ctx context.Context, orderUUID string, method PaymentMethod, payment Payment) (saved Payment, created bool, err error)
}
