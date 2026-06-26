package component

import "time"

type Category string

const (
	CategoryUnspecified Category = "Не указано"
	CategoryMotherboard Category = "Материнская плата"
	CategoryCpu         Category = "Процессор"
	CategoryCpuCooler   Category = "Кулер для процессора"
	CategoryPsu         Category = "Блок питания"
	CategorySsd         Category = "SSD"
	CategoryHhd         Category = "HDD"
	CategoryRam         Category = "Оперативная память"
	CategoryVideoCard   Category = "Видеокарта"
	CategoryCase        Category = "Корпус"
)

type (
	Component struct {
		UUID          string
		Name          string
		Description   string
		Price         float64
		QuantityStock int64
		Category      Category
		Dimensions    Dimensions
		Manufacturer  Manufacturer
		Tags          []string
		Metadata      map[string]Metadata
		UpdatedAt     *time.Time
		CreatedAt     time.Time
	}

	Dimensions struct {
		Length float64
		Width  float64
		Height float64
		Weight float64
	}

	Manufacturer struct {
		Name    string
		Country string
		Website string
	}

	Metadata struct {
		StringValue *string
		Int64Value  *int64
		DoubleValue *float64
		BoolValue   *bool
	}

	FilterComponent struct {
		Page                  int64
		PerPage               int64
		Search                string
		UUIDs                 []string
		Names                 []string
		MinPrice              float64
		MaxPrice              float64
		MinQuantityStock      int64
		Categories            []Category
		ManufacturerCountries []string
		Tags                  []string
	}
)
