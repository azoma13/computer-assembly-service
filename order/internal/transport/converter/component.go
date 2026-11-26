package converter

import (
	"fmt"
	"strings"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
)

func DomainComponentToResponseByID(comp *componentDomain.Component) model.ByIDComponentResponse {
	metadata := make(map[string]model.Metadata, len(comp.Metadata))
	for key, val := range comp.Metadata {
		switch {
		case val.StringValue != nil:
			metadata[key] = model.Metadata{StringValue: val.StringValue}
			continue
		case val.Int64Value != nil:
			metadata[key] = model.Metadata{Int64Value: val.Int64Value}
			continue
		case val.DoubleValue != nil:
			metadata[key] = model.Metadata{DoubleValue: val.DoubleValue}
			continue
		case val.BoolValue != nil:
			metadata[key] = model.Metadata{BoolValue: val.BoolValue}
			continue
		default:
			continue
		}
	}

	return model.ByIDComponentResponse{
		UUID:          comp.UUID,
		Name:          comp.Name,
		Description:   comp.Description,
		Price:         comp.Price,
		QuantityStock: comp.QuantityStock,
		Category:      string(comp.Category),
		Dimensions: model.Dimensions{
			Length: comp.Dimensions.Length,
			Width:  comp.Dimensions.Width,
			Height: comp.Dimensions.Height,
			Weight: comp.Dimensions.Weight,
		},
		Manufacturer: model.Manufacturer{
			Name:    comp.Manufacturer.Name,
			Country: comp.Manufacturer.Country,
			Website: comp.Manufacturer.Website,
		},
		Tags:     comp.Tags,
		Metadata: metadata,
	}
}

func CreateComponentRequestToDomain(comp *model.CreateComponentRequest, category componentDomain.Category) componentDomain.Component {
	metadata := make(map[string]componentDomain.Metadata, len(comp.Metadata))
	for key, val := range comp.Metadata {
		switch {
		case val.StringValue != nil:
			metadata[key] = componentDomain.Metadata{StringValue: val.StringValue}
			continue
		case val.Int64Value != nil:
			metadata[key] = componentDomain.Metadata{Int64Value: val.Int64Value}
			continue
		case val.DoubleValue != nil:
			metadata[key] = componentDomain.Metadata{DoubleValue: val.DoubleValue}
			continue
		case val.BoolValue != nil:
			metadata[key] = componentDomain.Metadata{BoolValue: val.BoolValue}
			continue
		default:
			continue
		}
	}

	var dimensions componentDomain.Dimensions
	if comp.Dimensions != nil {
		dimensions = *DimensionsToModel(*comp.Dimensions)
	}
	return componentDomain.Component{
		Name:          comp.Name,
		Description:   comp.Description,
		Price:         comp.Price,
		QuantityStock: *comp.QuantityStock,
		Category:      category,
		Dimensions:    dimensions,
		Manufacturer: componentDomain.Manufacturer{
			Name:    comp.Manufacturer.Name,
			Country: comp.Manufacturer.Country,
			Website: comp.Manufacturer.Website,
		},
		Tags:     comp.Tags,
		Metadata: metadata,
	}
}

func DimensionsToModel(dims model.Dimensions) *componentDomain.Dimensions {
	return &componentDomain.Dimensions{
		Height: dims.Height,
		Length: dims.Length,
		Width:  dims.Width,
		Weight: dims.Weight,
	}
}

func ManufacturerToModel(man model.Manufacturer) *componentDomain.Manufacturer {
	return &componentDomain.Manufacturer{
		Name:    man.Name,
		Country: man.Country,
		Website: man.Website,
	}
}

func ParseComponentCategory(value string) (componentDomain.Category, error) {
	value = strings.TrimSpace(value)
	if category, ok := categoriesByAPIName[value]; ok {
		return category, nil
	}
	return "", fmt.Errorf("unknown category %q", value)
}

var categoriesByAPIName = map[string]componentDomain.Category{
	string(componentDomain.CategoryUnspecified): componentDomain.CategoryUnspecified,
	string(componentDomain.CategoryMotherboard): componentDomain.CategoryMotherboard,
	string(componentDomain.CategoryCpu):         componentDomain.CategoryCpu,
	string(componentDomain.CategoryCpuCooler):   componentDomain.CategoryCpuCooler,
	string(componentDomain.CategoryPsu):         componentDomain.CategoryPsu,
	string(componentDomain.CategorySsd):         componentDomain.CategorySsd,
	string(componentDomain.CategoryHhd):         componentDomain.CategoryHhd,
	string(componentDomain.CategoryRam):         componentDomain.CategoryRam,
	string(componentDomain.CategoryVideoCard):   componentDomain.CategoryVideoCard,
	string(componentDomain.CategoryCase):        componentDomain.CategoryCase,
	"CATEGORY_UNSPECIFIED":                      componentDomain.CategoryUnspecified,
	"CATEGORY_MOTHERBOARD":                      componentDomain.CategoryMotherboard,
	"CATEGORY_CPU":                              componentDomain.CategoryCpu,
	"CATEGORY_CPU_COOLER":                       componentDomain.CategoryCpuCooler,
	"CATEGORY_POWER_SUPPLY":                     componentDomain.CategoryPsu,
	"CATEGORY_SSD":                              componentDomain.CategorySsd,
	"CATEGORY_HDD":                              componentDomain.CategoryHhd,
	"CATEGORY_RAM":                              componentDomain.CategoryRam,
	"CATEGORY_GPU":                              componentDomain.CategoryVideoCard,
	"CATEGORY_CASE":                             componentDomain.CategoryCase,
}
