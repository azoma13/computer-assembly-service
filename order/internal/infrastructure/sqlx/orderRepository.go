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

	const query = `
  SELECT o.uuid, o.name, o.user_uuid, o.component_uuids, o.total_price, o.status,
         o.updated_at, o.created_at, o.revision, o.pending_payment_method,
         p.transaction_uuid AS payment_transaction_uuid, p.payment_method, p.payment_at
  FROM orders o
  LEFT JOIN payments p ON p.order_uuid = o.uuid
  WHERE o.uuid = $1`

	var row orderWithPaymentRow
	if err := r.db.GetContext(ctx, &row, query, uuid); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, orderDomain.ErrOrderNotFound
		}
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	order, err := row.toDomain()
	if err != nil {
		return nil, fmt.Errorf("%s: decode order: %w", fn, err)
	}
	return order, nil
}

func (r *OrderRepository) Create(ctx context.Context, order orderDomain.Order) (string, error) {
	fn := "order.internal.infrastructure.sqlx.orderRepository.Create"

	const query = `
		INSERT INTO orders (uuid, name, user_uuid, component_uuids, total_price, status)
		VALUES ($1, $2, $3, $4, $5, $6)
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
		orderDB.Name,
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

func (r *OrderRepository) List(ctx context.Context, filter orderDomain.OrderFilter) ([]*orderDomain.Order, error) {
	const fn = "order.internal.infrastructure.sqlx.orderRepository.List"
	const query = `
		SELECT uuid, name, user_uuid, total_price, status, created_at
		FROM orders
		WHERE user_uuid = $1 AND strpos(lower(name), lower($2::text)) > 0
		ORDER BY created_at DESC, uuid DESC
		LIMIT $3 OFFSET $4`

	var rows []Order
	if err := r.db.SelectContext(ctx, &rows, query, filter.UserUUID, filter.Name, filter.Limit, filter.Offset); err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	orders := make([]*orderDomain.Order, 0, len(rows))
	for i := range rows {
		order, err := OrderDBToDomain(&rows[i])
		if err != nil {
			return nil, fmt.Errorf("%s: decode order: %w", fn, err)
		}
		orders = append(orders, order)
	}
	return orders, nil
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

	result, err := r.db.ExecContext(ctx, query, order.UUID, pq.StringArray(order.ComponentUUIDs), order.TotalPrice.String(), order.Revision)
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
