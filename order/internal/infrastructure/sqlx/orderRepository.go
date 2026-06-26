package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

type OrderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) *OrderRepository {
	return &OrderRepository{
		db: db,
	}
}

func (r *OrderRepository) ByID(ctx context.Context, uuid string) (orderDomain.Order, error) {
	return orderDomain.Order{}, nil
}

func (r *OrderRepository) Create(ctx context.Context, order orderDomain.Order) (string, error) {
	return "", nil
}

func (r *OrderRepository) Delete(ctx context.Context, uuid string) error {
	fn := "order.internal.infrastructure.sqlx.orderRepository.Delete"

	query := `DELETE FROM orders WHERE uuid = $1`
	result, err := r.db.ExecContext(ctx, query, uuid)
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}
	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}
	if rows == 0 {
		return orderDomain.ErrOrderNotFound
	}
	return nil
}

func (r *OrderRepository) List(ctx context.Context, filterOrder orderDomain.OrderFilter) ([]*orderDomain.Order, error) {
	return nil, nil
}

func (r *OrderRepository) Update(ctx context.Context, order orderDomain.Order) error {
	return nil
}
