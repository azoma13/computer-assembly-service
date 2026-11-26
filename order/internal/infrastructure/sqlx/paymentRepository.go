package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	domain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/jmoiron/sqlx"
)

type PaymentRepository struct {
	db *sqlx.DB
}

func NewPaymentRepository(db *sqlx.DB) *PaymentRepository {
	return &PaymentRepository{db: db}
}

type orderPaymentState struct {
	UserUUID       sql.NullString     `db:"user_uuid"`
	Status         domain.OrderStatus `db:"status"`
	PendingMethod  sql.NullString     `db:"pending_payment_method"`
	ComponentCount int                `db:"component_count"`
}

func lockOrderForPayment(ctx context.Context, tx *sqlx.Tx, id string) (orderPaymentState, error) {
	const query = `SELECT user_uuid, status, pending_payment_method, cardinality(component_uuids) AS component_count FROM orders WHERE uuid = $1 FOR UPDATE`
	var state orderPaymentState
	if err := tx.GetContext(ctx, &state, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return state, domain.ErrOrderNotFound
		}
		return state, fmt.Errorf("lock order for payment: %w", err)
	}
	return state, nil
}

func findPayment(ctx context.Context, tx *sqlx.Tx, id string, method domain.PaymentMethod) (*domain.Payment, error) {
	const query = `SELECT transaction_uuid, payment_method, payment_at FROM payments WHERE order_uuid = $1`
	var row Payment
	if err := tx.GetContext(ctx, &row, query, id); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("read stored payment: %w", err)
	}
	if row.PaymentMethod != string(method) {
		return nil, domain.ErrOrderConflict
	}
	payment := PaymentDBToDomain(row)
	return &payment, nil
}

func (r *PaymentRepository) PreparePayment(ctx context.Context, id, userID string, method domain.PaymentMethod) (*domain.Payment, error) {
	const fn = "internal.infrastructure.sqlx.paymentRepository.PreparePayment"
	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return nil, fmt.Errorf("%s: begin payment reservation: %w", fn, err)
	}
	defer tx.Rollback()

	state, err := lockOrderForPayment(ctx, tx, id)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	if state.UserUUID.Valid && state.UserUUID.String != userID {
		return nil, domain.ErrOrderNotFound
	}
	stored, err := findPayment(ctx, tx, id, method)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	switch {
	case stored != nil:
		// Repair an older payment whose INSERT committed before its status update failed.
		if state.Status == domain.OrderStatusExpectPayment {
			if err := markOrderPaid(ctx, tx, id); err != nil {
				return nil, fmt.Errorf("%s: %w", fn, err)
			}
		}
	case state.Status != domain.OrderStatusExpectPayment:
		return nil, domain.ErrOrderConflict
	case state.ComponentCount == 0:
		return nil, domain.ErrOrderConflict
	case state.PendingMethod.Valid:
		if state.PendingMethod.String != string(method) {
			return nil, domain.ErrOrderConflict
		}
	default:
		const query = `UPDATE orders SET pending_payment_method = $2, revision = revision + 1 WHERE uuid = $1`
		if _, err := tx.ExecContext(ctx, query, id, method); err != nil {
			return nil, fmt.Errorf("%s: reserve order for payment: %w", fn, err)
		}
	}
	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf("%s: commit payment reservation: %w", fn, err)
	}
	return stored, nil
}

func (r *PaymentRepository) CompletePayment(ctx context.Context, id string, method domain.PaymentMethod, payment domain.Payment) (domain.Payment, bool, error) {
	const fn = "internal.infrastructure.sqlx.paymentRepository.CompletePayment"
	tx, err := r.db.BeginTxx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return domain.Payment{}, false, fmt.Errorf("%s: begin payment completion: %w", fn, err)
	}
	defer tx.Rollback()

	state, err := lockOrderForPayment(ctx, tx, id)
	if err != nil {
		return domain.Payment{}, false, fmt.Errorf("%s: %w", fn, err)
	}
	stored, err := findPayment(ctx, tx, id, method)
	if err != nil {
		return domain.Payment{}, false, fmt.Errorf("%s: %w", fn, err)
	}
	if stored != nil {
		return *stored, false, nil
	}

	if state.Status != domain.OrderStatusExpectPayment || !state.PendingMethod.Valid || state.PendingMethod.String != string(method) {
		return domain.Payment{}, false, domain.ErrOrderConflict
	}

	payment.PaymentMethod = &method
	saved, err := r.create(ctx, tx, id, payment)
	if err != nil {
		return domain.Payment{}, false, fmt.Errorf("%s: %w", fn, err)
	}
	if err := markOrderPaid(ctx, tx, id); err != nil {
		return domain.Payment{}, false, fmt.Errorf("%s: %w", fn, err)
	}
	if err := tx.Commit(); err != nil {
		return domain.Payment{}, false, fmt.Errorf("%s: commit payment completion: %w", fn, err)
	}
	return saved, true, nil
}

func (r *PaymentRepository) create(ctx context.Context, tx *sqlx.Tx, orderUUID string, payment domain.Payment) (domain.Payment, error) {
	const query = `
  INSERT INTO payments (order_uuid, transaction_uuid, payment_method, payment_at)
  VALUES (:order_uuid, :transaction_uuid, :payment_method, :payment_at)
  RETURNING transaction_uuid, payment_method, payment_at`

	boundQuery, args, err := tx.BindNamed(query, PaymentDomainToDB(payment, orderUUID))
	if err != nil {
		return domain.Payment{}, fmt.Errorf("bind payment insert: %w", err)
	}

	var row Payment
	if err := tx.GetContext(ctx, &row, boundQuery, args...); err != nil {
		return domain.Payment{}, fmt.Errorf("insert payment: %w", err)
	}
	return PaymentDBToDomain(row), nil
}

func markOrderPaid(ctx context.Context, tx *sqlx.Tx, id string) error {
	const query = `
  UPDATE orders SET status = 'PAID', pending_payment_method = NULL, revision = revision + 1
  WHERE uuid = $1 AND status = 'EXPECT_PAYMENT'`
	result, err := tx.ExecContext(ctx, query, id)
	if err != nil {
		return fmt.Errorf("mark order paid: %w", err)
	}
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("get affected payment rows: %w", err)
	}
	if affected != 1 {
		return domain.ErrOrderConflict
	}
	return nil
}
