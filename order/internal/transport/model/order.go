package model

import (
	"time"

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
	OrderSearchItem struct {
		UUID       string       `json:"uuid"`
		Name       string       `json:"name"`
		TotalPrice money.Amount `json:"total_price" swaggertype:"number"`
		Status     OrderStatus  `json:"status"`
		CreatedAt  time.Time    `json:"created_at"`
	}

	OrderSearchResponse struct {
		Orders  []OrderSearchItem `json:"orders"`
		HasMore bool              `json:"has_more"`
	}

	ByIDOrderResponse struct {
		UUID       string       `json:"uuid"`
		Name       string       `json:"name"`
		UserUUID   string       `json:"user_uuid"`
		TotalPrice money.Amount `json:"total_price" swaggertype:"number"`
		Status     OrderStatus  `json:"status"`

		Payment    *Payment                 `json:"payment,omitempty"`
		Components []*ByIDComponentResponse `json:"components"`
	}

	CreateOrderRequest struct {
		Name           string   `json:"name" validate:"required" maxLength:"120" example:"Рабочая сборка"`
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
