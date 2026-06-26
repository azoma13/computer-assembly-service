package postgres

import (
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/jmoiron/sqlx"
)

type Repository struct {
	Order orderDomain.OrderRepository
}

func NewRepository(db *sqlx.DB) *Repository {
	return &Repository{
		Order: NewOrderRepository(db),
	}
}
