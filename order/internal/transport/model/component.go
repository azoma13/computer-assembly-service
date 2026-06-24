package model

type CreateComponentResponse struct {
	UUID string `json:"uuid"`
}

type (
	Component struct {
		UUID          string              `json:"uuid"`
		Name          string              `json:"name" validate:"required"`
		Description   string              `json:"description" validate:"required"`
		Price         float64             `json:"price" validate:"required"`
		QuantityStock int64               `json:"quantity_stock" validate:"required"`
		Category      string              `json:"category" validate:"required"`
		Dimensions    Dimensions          `json:"dimensions"`
		Manufacturer  Manufacturer        `json:"manufacturer"`
		Tags          []string            `json:"tags,omitempty"`
		Metadata      map[string]Metadata `json:"metadata,omitempty"`
	}

	Dimensions struct {
		Length float64 `json:"length,omitempty"`
		Width  float64 `json:"width,omitempty"`
		Height float64 `json:"height,omitempty"`
		Weight float64 `json:"wight,omitempty"`
	}

	Manufacturer struct {
		Name    string `json:"name,omitempty"`
		Country string `json:"country,omitempty"`
		Website string `json:"website,omitempty"`
	}

	Metadata struct {
		StringValue *string  `json:"string,omitempty"`
		Int64Value  *int64   `json:"int,omitempty"`
		DoubleValue *float64 `json:"float,omitempty"`
		BoolValue   *bool    `json:"bool,omitempty"`
	}
)
