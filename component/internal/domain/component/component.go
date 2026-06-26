package component

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Component struct {
	ID            bson.ObjectID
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
	CreatedAt     time.Time
	UpdatedAt     *time.Time
}

type Category string

const (
	CategoryUnspecified Category = "UNSPECIFIED"
	CategoryMotherboard Category = "MOTHERBOARD"
	CategoryCPU         Category = "CPU"
	CategoryCPUCooler   Category = "CPU_COOLER"
	CategoryPSU         Category = "PSU"
	CategorySSD         Category = "SSD"
	CategoryHHD         Category = "HHD"
	CategoryRAM         Category = "RAM"
	CategoryVideoCard   Category = "VIDEO_CARD"
	CategoryCase        Category = "CASE"
)

type Dimensions struct {
	Length float64 // Длина в см
	Width  float64 // Ширина в см
	Height float64 // Высота в см
	Weight float64 // Вес в кг
}

type Manufacturer struct {
	Name    string // Название
	Country string // Страна производства
	Website string // Сайт производителя
}

type Metadata struct {
	StringValue *string
	Int64Value  *int64
	DoubleValue *float64
	BoolValue   *bool
}

type FilterComponents struct {
	Page                  int64
	PerPage               int64
	Search                string
	Uuids                 []string
	Names                 []string
	MinPrice              float64
	MaxPrice              float64
	MinQuantityStock      int64
	Categories            []Category
	ManufacturerCountries []string
	Tags                  []string
}
