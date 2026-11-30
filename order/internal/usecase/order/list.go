package order

import (
	"context"
	"fmt"
	"math"

	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
)

const searchPageSize = 20

func (uc *OrderUseCase) ExecuteList(ctx context.Context, userUUID, name string, page int64) ([]*orderDomain.Order, bool, error) {
	userID, err := parseUUID(userUUID, "user")
	if err != nil {
		return nil, false, err
	}
	name, err = orderDomain.NormalizeName(name)
	if err != nil {
		return nil, false, err
	}
	if page < 1 || page > math.MaxInt32 {
		return nil, false, fmt.Errorf("%w: invalid page", orderDomain.ErrInvalidOrder)
	}
	orders, err := uc.orderRepo.List(ctx, orderDomain.OrderFilter{
		UserUUID: userID,
		Name:     name,
		Limit:    searchPageSize + 1,
		Offset:   (page - 1) * searchPageSize,
	})
	if err != nil {
		return nil, false, err
	}
	if len(orders) > searchPageSize {
		return orders[:searchPageSize], true, nil
	}
	return orders, false, nil
}
