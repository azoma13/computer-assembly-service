package mongodb

import (
	"time"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"go.mongodb.org/mongo-driver/v2/bson"
)


type Component struct {
	ID            bson.ObjectID  	  `bson:"_id,omitempty"`
	UUID          string              `bson:"uuid"`
	Name          string              `bson:"name"`
	Description   string              `bson:"description"`
	Price         float64             `bson:"price"`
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
	CategoryUnspecified 	Category = "UNSPECIFIED"
	CategoryMotherboard     Category = "MOTHERBOARD" 
	CategoryCPU        		Category = "CPU" 
	CategoryCPUCooler   	Category = "CPU_COOLER" 
	CategoryPSU       		Category = "PSU" 
	CategorySSD       		Category = "SSD" 
	CategoryHHD       		Category = "HHD" 
	CategoryRAM      	 	Category = "RAM" 
	CategoryVideoCard     	Category = "VIDEO_CARD" 
	CategoryCase      		Category = "CASE" 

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
	for i, component := range components {
		result[i] = ComponentToModel(component)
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