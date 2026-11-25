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

	ComponentPatch struct {
		Name          *string
		Description   *string
		Price         *float64
		QuantityStock *int64
		Category      *Category
		Dimensions    *Dimensions
		Manufacturer  *Manufacturer
		Tags          *[]string
		Metadata      *map[string]Metadata
	}
)

func (p ComponentPatch) Apply(component *Component) []string {
	var fields []string

	applyField(p.Name, &component.Name, "name", &fields)
	applyField(p.Description, &component.Description, "description", &fields)
	applyField(p.Price, &component.Price, "price", &fields)
	applyField(p.QuantityStock, &component.QuantityStock, "quantity_stock", &fields)
	applyField(p.Category, &component.Category, "category", &fields)
	applyField(p.Dimensions, &component.Dimensions, "dimensions", &fields)
	applyField(p.Manufacturer, &component.Manufacturer, "manufacturer", &fields)
	applyField(p.Tags, &component.Tags, "tags", &fields)
	applyField(p.Metadata, &component.Metadata, "metadata", &fields)

	return fields
}

func applyField[T any](value *T, target *T, name string, fields *[]string) {
	if value != nil {
		*target = *value
		*fields = append(*fields, name)
	}
}
