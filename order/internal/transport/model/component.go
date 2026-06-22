package model

type (
	ByIDComponentResponse struct {
		UUID          string              `json:"uuid"`
		Name          string              `json:"name"`
		Description   string              `json:"description"`
		Price         float64             `json:"price"`
		QuantityStock int64               `json:"quantity_stock"`
		Category      string              `json:"category"`
		Dimensions    Dimensions          `json:"dimensions"`
		Manufacturer  Manufacturer        `json:"manufacturer"`
		Tags          []string            `json:"tags"`
		Metadata      map[string]Metadata `json:"metadata"`
	}

	Dimensions struct {
		Length float64 `json:"length"`
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
		Weight float64 `json:"wight"`
	}

	Manufacturer struct {
		Name    string `json:"name"`
		Country string `json:"country"`
		Website string `json:"website"`
	}

	Metadata struct {
		StringValue *string  `json:"string"`
		Int64Value  *int64   `json:"int"`
		DoubleValue *float64 `json:"float"`
		BoolValue   *bool    `json:"bool"`
	}
)
