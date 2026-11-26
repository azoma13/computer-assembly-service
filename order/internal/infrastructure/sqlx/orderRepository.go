package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jmoiron/sqlx"
	"github.com/lib/pq"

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

func (r *OrderRepository) ByID(ctx context.Context, uuid string) (*orderDomain.Order, error) {
	fn := "order.internal.infrastructure.sqlx.orderRepository.ByID"

	const query = `SELECT uuid, user_uuid, component_uuids, total_price, status, updated_at, created_at, revision, pending_payment_method FROM orders WHERE uuid = $1`

	var order Order
	if err := r.db.QueryRowxContext(ctx, query, uuid).StructScan(&order); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return &orderDomain.Order{}, orderDomain.ErrOrderNotFound
		}
		return &orderDomain.Order{}, fmt.Errorf("%s: %w", fn, err)
	}

	return OrderDBToDomain(&order), nil
}

func (r *OrderRepository) Create(ctx context.Context, order orderDomain.Order) (string, error) {
	fn := "order.internal.infrastructure.sqlx.orderRepository.Create"

	const query = `
		INSERT INTO orders (uuid, user_uuid, component_uuids, total_price, status) 
		VALUES ($1, $2, $3, $4, $5) 
		RETURNING uuid`

	if order.Status == "" {
		order.Status = orderDomain.OrderStatusExpectPayment
	}
	orderDB := OrderDomainToDB(order)

	var uuid string
	if err := r.db.QueryRowContext(
		ctx,
		query,
		orderDB.UUID,
		orderDB.UserUUID,
		orderDB.ComponentUUIDs,
		orderDB.TotalPrice,
		orderDB.Status,
	).Scan(&uuid); err != nil {
		return "", fmt.Errorf("%s: %w", fn, err)
	}

	return uuid, nil
}

func (r *OrderRepository) Delete(ctx context.Context, uuid string) error {
	fn := "order.internal.infrastructure.sqlx.orderRepository.Delete"

	const query = `
		DELETE FROM orders AS o
		WHERE o.uuid = $1
		  AND o.status = 'EXPECT_PAYMENT'
		  AND o.pending_payment_method IS NULL
		  AND NOT EXISTS (SELECT 1 FROM payments p WHERE p.order_uuid = o.uuid)`
	result, err := r.db.ExecContext(ctx, query, uuid)
	if err != nil {
		return fmt.Errorf("%s: failed to delete order: %w", fn, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: failed to delete order: %w", fn, err)
	}

	if rows == 1 {
		return nil
	}

	var exists bool
	if err := r.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM orders WHERE uuid = $1)`, uuid); err != nil {
		return fmt.Errorf("check whether order exists: %w", err)
	}
	if !exists {
		return orderDomain.ErrOrderNotFound
	}
	return orderDomain.ErrOrderConflict
}

func (r *OrderRepository) List(ctx context.Context, filterOrder orderDomain.OrderFilter) ([]*orderDomain.Order, error) {
	return nil, nil
}

func (r *OrderRepository) UpdateComponents(ctx context.Context, order orderDomain.Order) error {
	fn := "order.internal.infrastructure.sqlx.orderRepository.UpdateComponents"

	const query = `
		UPDATE orders AS o
		SET component_uuids = $2, total_price = $3, revision = revision + 1
		WHERE o.uuid = $1 AND o.revision = $4
		  AND o.status = 'EXPECT_PAYMENT'
		  AND o.pending_payment_method IS NULL
		  AND NOT EXISTS (SELECT 1 FROM payments p WHERE p.order_uuid = o.uuid)`

	result, err := r.db.ExecContext(ctx, query, order.UUID, pq.StringArray(order.ComponentUUIDs), order.TotalPrice, order.Revision)
	if err != nil {
		return fmt.Errorf("%s: failed to update order: %w", fn, err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("%s: failed to get rows affected: %w", fn, err)
	}
	if rows == 1 {
		return nil
	}

	var exists bool
	if err := r.db.GetContext(ctx, &exists, `SELECT EXISTS(SELECT 1 FROM orders WHERE uuid = $1)`, order.UUID); err != nil {
		return fmt.Errorf("%s: check whether order exists: %w", fn, err)
	}
	if !exists {
		return orderDomain.ErrOrderNotFound
	}

	return orderDomain.ErrOrderConflict
}
