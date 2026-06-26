package converter

import (
	"fmt"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/order/internal/transport/model"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func DomainToResponseByID(comp *componentDomain.Component) model.ByIDComponentResponse {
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

func CreateRequestToDomain(comp *model.CreateComponentRequest) componentDomain.Component {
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

func CategoryToProto(category string) (componentV1.Category, error) {
	if val, ok := componentV1.Category_value[category]; ok {
		return componentV1.Category(val), nil
	}
	return componentV1.Category_CATEGORY_UNSPECIFIED, fmt.Errorf("unknown category: %s", category)
}

func MetadataToProto(metaMap map[string]model.Metadata) (map[string]*componentV1.Value, error) {
	result := make(map[string]*componentV1.Value, len(metaMap))
	for k, v := range metaMap {
		val := &componentV1.Value{}
		if v.StringValue != nil {
			val.Kind = &componentV1.Value_StringValue{StringValue: *v.StringValue}
		} else if v.Int64Value != nil {
			val.Kind = &componentV1.Value_Int64Value{Int64Value: *v.Int64Value}
		} else if v.DoubleValue != nil {
			val.Kind = &componentV1.Value_DoubleValue{DoubleValue: *v.DoubleValue}
		} else if v.BoolValue != nil {
			val.Kind = &componentV1.Value_BoolValue{BoolValue: *v.BoolValue}
		} else {
			continue
		}
		result[k] = val
	}
	return result, nil
}
