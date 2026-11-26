package model

import "github.com/azoma13/computer-assembly-service/shared/money"

type (
	ByIDComponentResponse struct {
		UUID          string              `json:"uuid"`
		Name          string              `json:"name"`
		Description   string              `json:"description"`
		Price         money.Amount        `json:"price" swaggertype:"number"`
		QuantityStock int64               `json:"quantity_stock"`
		Category      string              `json:"category"`
		Dimensions    Dimensions          `json:"dimensions"`
		Manufacturer  Manufacturer        `json:"manufacturer"`
		Tags          []string            `json:"tags,omitempty"`
		Metadata      map[string]Metadata `json:"metadata,omitempty"`
	}

	CreateComponentRequest struct {
		Name          string              `json:"name" validate:"required,min=3,max=254"`
		Description   string              `json:"description" validate:"required,min=3,max=2048"`
		Price         money.Amount        `json:"price" validate:"required,gt=0,lte=10000000000" swaggertype:"number" minimum:"0.01" maximum:"100000000"`
		QuantityStock *int64              `json:"quantity_stock" validate:"required,gte=0,lte=1000"`
		Category      string              `json:"category" validate:"required"`
		Dimensions    *Dimensions         `json:"dimensions,omitempty" validate:"omitempty"`
		Manufacturer  *Manufacturer       `json:"manufacturer" validate:"required"`
		Tags          []string            `json:"tags,omitempty"`
		Metadata      map[string]Metadata `json:"metadata,omitempty"`
	}

	UpdateComponentRequest struct {
		Name          *string              `json:"name,omitempty" validate:"omitempty,min=3,max=254"`
		Description   *string              `json:"description,omitempty" validate:"omitempty,min=3,max=2048"`
		Price         *money.Amount        `json:"price,omitempty" validate:"omitempty,gt=0,lte=10000000000" swaggertype:"number" minimum:"0.01" maximum:"100000000"`
		QuantityStock *int64               `json:"quantity_stock,omitempty" validate:"omitempty,gte=0,lte=1000"`
		Category      *string              `json:"category,omitempty"`
		Dimensions    *Dimensions          `json:"dimensions,omitempty"`
		Manufacturer  *Manufacturer        `json:"manufacturer,omitempty"`
		Tags          *[]string            `json:"tags,omitempty"`
		Metadata      *map[string]Metadata `json:"metadata,omitempty"`
	}

	CreateComponentResponse struct {
		UUID string `json:"uuid"`
	}

	Dimensions struct {
		Length float64 `json:"length,omitempty" validate:"gt=0,lt=300"`
		Width  float64 `json:"width,omitempty" validate:"gt=0,lt=300"`
		Height float64 `json:"height,omitempty" validate:"gt=0,lt=300"`
		Weight float64 `json:"weight,omitempty" validate:"gt=0,lt=40"`
	}

	Manufacturer struct {
		Name    string `json:"name" validate:"required,min=3,max=254"`
		Country string `json:"country,omitempty" validate:"max=100"`
		Website string `json:"website,omitempty" validate:"max=254"`
	}

	Metadata struct {
		StringValue *string  `json:"string,omitempty"`
		Int64Value  *int64   `json:"int,omitempty"`
		DoubleValue *float64 `json:"float,omitempty"`
		BoolValue   *bool    `json:"bool,omitempty"`
	}
)
