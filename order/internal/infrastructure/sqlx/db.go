package postgres

import (
	"github.com/jmoiron/sqlx"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

type Repository struct {
	Order   orderDomain.OrderRepository
	Payment orderDomain.PaymentRepository
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Order:   NewOrderRepository(db),
		Payment: NewPaymentRepository(db),
	}
}
