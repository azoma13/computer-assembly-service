package converter

import (
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
)

func DomainOrderToResponseByID(order *orderDomain.Order) model.ByIDOrderResponse {
	var payment *model.Payment
	if order.Payment != nil {
		result := PaymentToResponse(*order.Payment)
		payment = &result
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
		Name:       order.Name,
		UserUUID:   order.UserUUID,
		TotalPrice: order.TotalPrice,
		Status:     model.OrderStatus(order.Status),

		Payment:    payment,
		Components: components,
	}
}

func CreateOrderRequestToDomain(order *model.CreateOrderRequest) orderDomain.Order {
	return orderDomain.Order{
		Name:           order.Name,
		UserUUID:       order.UserUUID,
		ComponentUUIDs: order.ComponentUUIDs,
	}
}

func PaymentToResponse(payment orderDomain.Payment) model.Payment {
	return model.Payment{
		TransactionUUID: payment.TransactionUUID,
		Method:          (*model.PaymentMethod)(payment.PaymentMethod),
		PaymentAt:       payment.PaymentAt,
	}
}
