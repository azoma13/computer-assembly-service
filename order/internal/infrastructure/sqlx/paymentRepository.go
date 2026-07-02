package postgres

import (
	"context"
	"fmt"

	"github.com/jmoiron/sqlx"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

type PaymentRepository struct {
	db *sqlx.DB
}

func NewPaymentRepository(db *sqlx.DB) *PaymentRepository {
	return &PaymentRepository{
		db: db,
	}
}

func (r *PaymentRepository) Create(ctx context.Context, orderUUID string, payment orderDomain.Payment) (int64, error) {
	fn := "internal.infrastructure.sqlx.paymentRepository.Create"

	query := `INSERT INTO payments (
			order_uuid, transaction_uuid, payment_method, payment_at
		) VALUES (
		 	:order_uuid, :transaction_uuid, :payment_method, :payment_at
		) RETURNING id`

	rows, err := r.db.NamedQueryContext(ctx, query, PaymentDomainToDB(payment, orderUUID))
	if err != nil {
		return 0, fmt.Errorf("%s: failed to execute query: %w", fn, err)
	}
	defer rows.Close()

	if rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return 0, fmt.Errorf("%s: failed to scan id: %w", fn, err)
		}
		return id, nil
	}

	return 0, fmt.Errorf("%s: no id returned", fn)
}
