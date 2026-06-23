package converter

import (
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
)

func DomainToResponse(comp *componentDomain.Component) model.Component {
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

	return model.Component{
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

func RequestToDomain(comp *model.Component) componentDomain.Component {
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

	return componentDomain.Component{
		UUID:          comp.UUID,
		Name:          comp.Name,
		Description:   comp.Description,
		Price:         comp.Price,
		QuantityStock: comp.QuantityStock,
		Category:      componentDomain.Category(comp.Category),
		Dimensions: componentDomain.Dimensions{
			Length: comp.Dimensions.Length,
			Width:  comp.Dimensions.Width,
			Height: comp.Dimensions.Height,
			Weight: comp.Dimensions.Weight,
		},
		Manufacturer: componentDomain.Manufacturer{
			Name:    comp.Manufacturer.Name,
			Country: comp.Manufacturer.Country,
			Website: comp.Manufacturer.Website,
		},
		Tags:     comp.Tags,
		Metadata: metadata,
	}
}
