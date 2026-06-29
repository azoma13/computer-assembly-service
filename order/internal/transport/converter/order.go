package converter

import (
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
)

func DomainOrderToResponseByID(order *orderDomain.Order) model.ByIDOrderResponse {
	var payment *model.Payment
	if order.Payment != nil {
		payment = &model.Payment{
			TransactionUUID: order.Payment.TransactionUUID,
			Method:          (*model.PaymentMethod)(order.Payment.PaymentMethod),
			PaymentAt:       order.Payment.PaymentAt,
		}
	}

	var components []*model.ByIDComponentResponse
	if order.Components != nil {
		for i := range order.Components {
			comp := DomainComponentToResponseByID(order.Components[i])
			components = append(components, &comp)
		}
	}

	return model.ByIDOrderResponse{
		UUID:       order.UUID,
		UserUUID:   order.UserUUID,
		TotalPrice: order.TotalPrice,
		Status:     model.OrderStatus(order.Status),

		Payment:    payment,
		Components: components,
	}
}

func CreateOrderRequestToDomain(order *model.CreateOrderRequest) orderDomain.Order {
	return orderDomain.Order{
		UserUUID:       order.UserUUID,
		ComponentUUIDs: order.ComponentUUIDs,
	}
}
