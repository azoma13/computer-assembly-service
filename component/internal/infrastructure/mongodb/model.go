package mongodb

import (
	"time"

	"github.com/azoma13/computer-assembly-service/shared/money"

	"go.mongodb.org/mongo-driver/v2/bson"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
)

type Component struct {
	ID            bson.ObjectID       `bson:"_id,omitempty"`
	UUID          string              `bson:"uuid"`
	Name          string              `bson:"name"`
	Description   string              `bson:"description"`
	Price         money.Amount        `bson:"price_minor"`
	QuantityStock int64               `bson:"quantity_stock"`
	Category      Category            `bson:"category"`
	Dimensions    Dimensions          `bson:"dimensions"`
	Manufacturer  Manufacturer        `bson:"manufacturer"`
	Tags          []string            `bson:"tags"`
	Metadata      map[string]Metadata `bson:"metadata"`
	CreatedAt     time.Time           `bson:"created_at"`
	UpdatedAt     *time.Time          `bson:"updated_at,omitempty"`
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

type ComponentFilter struct {
	Uuids                 []string
	Names                 []string
	Categories            []Category
	ManufacturerCountries []string
	Tags                  []string
}

func ComponentToModel(component Component) componentDomain.Component {
	return componentDomain.Component{
		UUID:          component.UUID,
		Name:          component.Name,
		QuantityStock: component.QuantityStock,
		Price:         component.Price,
		CreatedAt:     component.CreatedAt,
		UpdatedAt:     component.UpdatedAt,
		Category:      componentDomain.Category(component.Category),
		Dimensions:    ComponentDimensionsToModel(component.Dimensions),
		Manufacturer:  ComponentManufacturerToModel(component.Manufacturer),
		Tags:          component.Tags,
		Metadata:      ComponentMetadataToModel(component.Metadata),
		Description:   component.Description,
	}
}

func ComponentsToModel(components []Component) []componentDomain.Component {
	result := make([]componentDomain.Component, len(components))
	for i := range components {
		result[i] = ComponentToModel(components[i])
	}
	return result
}

func ComponentDimensionsToModel(dimensions Dimensions) componentDomain.Dimensions {
	return componentDomain.Dimensions{
		Length: dimensions.Length,
		Width:  dimensions.Width,
		Height: dimensions.Height,
		Weight: dimensions.Weight,
	}
}

func ComponentManufacturerToModel(manufacturer Manufacturer) componentDomain.Manufacturer {
	return componentDomain.Manufacturer{
		Name:    manufacturer.Name,
		Country: manufacturer.Country,
		Website: manufacturer.Website,
	}
}

func ComponentMetadataToModel(metadata map[string]Metadata) map[string]componentDomain.Metadata {
	result := make(map[string]componentDomain.Metadata)
	for k, v := range metadata {
		result[k] = componentDomain.Metadata{
			StringValue: v.StringValue,
			Int64Value:  v.Int64Value,
			DoubleValue: v.DoubleValue,
			BoolValue:   v.BoolValue,
		}
	}
	return result
}

func ModelToComponent(comp componentDomain.Component) Component {
	return Component{
		UUID:          comp.UUID,
		Name:          comp.Name,
		Description:   comp.Description,
		Price:         comp.Price,
		QuantityStock: comp.QuantityStock,
		Category:      Category(comp.Category),
		Dimensions:    ModelToDimensions(comp.Dimensions),
		Manufacturer:  ModelToManufacturer(comp.Manufacturer),
		Tags:          comp.Tags,
		Metadata:      ModelToMetadata(comp.Metadata),
		CreatedAt:     comp.CreatedAt,
		UpdatedAt:     comp.UpdatedAt,
	}
}

func ModelToDimensions(dim componentDomain.Dimensions) Dimensions {
	return Dimensions{
		Length: dim.Length,
		Width:  dim.Width,
		Height: dim.Height,
		Weight: dim.Weight,
	}
}

func ModelToManufacturer(man componentDomain.Manufacturer) Manufacturer {
	return Manufacturer{
		Name:    man.Name,
		Country: man.Country,
		Website: man.Website,
	}
}

func ModelToMetadata(meta map[string]componentDomain.Metadata) map[string]Metadata {
	if meta == nil {
		return nil
	}
	result := make(map[string]Metadata, len(meta))
	for k, v := range meta {
		result[k] = Metadata{
			StringValue: v.StringValue,
			Int64Value:  v.Int64Value,
			DoubleValue: v.DoubleValue,
			BoolValue:   v.BoolValue,
		}
	}
	return result
}

func ModelToComponents(components []componentDomain.Component) []Component {
	if components == nil {
		return nil
	}
	result := make([]Component, len(components))
	for i, comp := range components {
		result[i] = ModelToComponent(comp)
	}
	return result
}
