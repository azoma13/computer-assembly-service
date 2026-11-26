package model

import (
	"github.com/azoma13/computer-assembly-service/shared/money"
	"github.com/azoma13/computer-assembly-service/shared/response"
)

type OrderStatus string

const (
	OrderStatusExpectPayment OrderStatus = "EXPECT_PAYMENT"
	OrderStatusPaid          OrderStatus = "PAID"
	OrderStatusInProgress    OrderStatus = "IN_PROGRESS"
	OrderStatusCompleted     OrderStatus = "COMPLETED"
	OrderStatusCancelled     OrderStatus = "CANCELLED"
)

type (
	ByIDOrderResponse struct {
		UUID       string       `json:"uuid"`
		UserUUID   string       `json:"user_uuid"`
		TotalPrice money.Amount `json:"total_price" swaggertype:"number"`
		Status     OrderStatus  `json:"status"`

		Payment    *Payment                 `json:"payment,omitempty"`
		Components []*ByIDComponentResponse `json:"components"`
	}

	CreateOrderRequest struct {
		UserUUID       string   `json:"user_uuid"  validate:"required"`
		ComponentUUIDs []string `json:"component_uuids" validate:"required"`
	}

	UpdateOrderRequest struct {
		DeleteComponentUUIDs []string `json:"delete_component_uuids,omitempty"`
		AddComponentUUIDs    []string `json:"add_component_uuids,omitempty"`
	}

	CreateOrderResponse struct {
		UUID string `json:"uuid"`
	}

	PayOrderResponse struct {
		Status  response.StatusResponse `json:"status"`
		Payment Payment                 `json:"payment"`
	}

	PayOrderRequest struct {
		UserUUID string        `json:"user_uuid"`
		Method   PaymentMethod `json:"method"`
	}
)
