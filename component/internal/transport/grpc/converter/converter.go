package converter

import (
	"fmt"
	"time"

	"github.com/azoma13/computer-assembly-service/shared/money"

	"google.golang.org/protobuf/types/known/timestamppb"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func ComponentToProto(component componentDomain.Component) *componentV1.Component {
	var updatedAt *timestamppb.Timestamp
	if component.UpdatedAt != nil {
		updatedAt = timestamppb.New(*component.UpdatedAt)
	}

	return &componentV1.Component{
		Uuid:          component.UUID,
		Name:          component.Name,
		Description:   component.Description,
		Price:         component.Price.MajorFloat(),
		QuantityStock: component.QuantityStock,
		Category:      categoryToProto(component.Category),
		Dimensions:    dimensionsToProto(component.Dimensions),
		Manufacturer:  manufacturerToProto(component.Manufacturer),
		Tags:          component.Tags,
		Metadata:      metadataToProto(component.Metadata),
		CreatedAt:     timestamppb.New(component.CreatedAt),
		UpdatedAt:     updatedAt,
	}
}

func categoryToProto(category componentDomain.Category) componentV1.Category {
	switch category {
	case componentDomain.CategoryMotherboard:
		return componentV1.Category_CATEGORY_MOTHERBOARD
	case componentDomain.CategoryCPU:
		return componentV1.Category_CATEGORY_CPU
	case componentDomain.CategoryCPUCooler:
		return componentV1.Category_CATEGORY_CPU_COOLER
	case componentDomain.CategoryPSU:
		return componentV1.Category_CATEGORY_POWER_SUPPLY
	case componentDomain.CategorySSD:
		return componentV1.Category_CATEGORY_SSD
	case componentDomain.CategoryHHD:
		return componentV1.Category_CATEGORY_HDD
	case componentDomain.CategoryRAM:
		return componentV1.Category_CATEGORY_RAM
	case componentDomain.CategoryVideoCard:
		return componentV1.Category_CATEGORY_GPU
	case componentDomain.CategoryCase:
		return componentV1.Category_CATEGORY_CASE
	default:
		return componentV1.Category_CATEGORY_UNSPECIFIED
	}
}

func dimensionsToProto(dimensions componentDomain.Dimensions) *componentV1.Dimensions {
	return &componentV1.Dimensions{
		Length: dimensions.Length,
		Width:  dimensions.Width,
		Height: dimensions.Height,
		Weight: dimensions.Weight,
	}
}

func metadataToProto(meta map[string]componentDomain.Metadata) map[string]*componentV1.Value {
	result := make(map[string]*componentV1.Value)
	for k, v := range meta {
		switch {
		case v.StringValue != nil:
			result[k] = &componentV1.Value{
				Kind: &componentV1.Value_StringValue{StringValue: *v.StringValue},
			}
		case v.Int64Value != nil:
			result[k] = &componentV1.Value{
				Kind: &componentV1.Value_Int64Value{Int64Value: *v.Int64Value},
			}
		case v.DoubleValue != nil:
			result[k] = &componentV1.Value{
				Kind: &componentV1.Value_DoubleValue{DoubleValue: *v.DoubleValue},
			}
		case v.BoolValue != nil:
			result[k] = &componentV1.Value{
				Kind: &componentV1.Value_BoolValue{BoolValue: *v.BoolValue},
			}
		default:
			result[k] = &componentV1.Value{}
		}
	}
	return result
}

func manufacturerToProto(m componentDomain.Manufacturer) *componentV1.Manufacturer {
	return &componentV1.Manufacturer{
		Name:    m.Name,
		Country: m.Country,
		Website: m.Website,
	}
}

func ComponentsFilterToModel(filter *componentV1.FilterComponents) (componentDomain.FilterComponents, error) {
	if filter == nil {
		return componentDomain.FilterComponents{}, nil
	}

	minPrice, err := money.FromMajorFloat(filter.MinPrice)
	if err != nil {
		return componentDomain.FilterComponents{}, fmt.Errorf("invalid minimum price: %w", err)
	}
	maxPrice, err := money.FromMajorFloat(filter.MaxPrice)
	if err != nil {
		return componentDomain.FilterComponents{}, fmt.Errorf("invalid maximum price: %w", err)
	}
	if minPrice > componentDomain.MaxPrice || maxPrice > componentDomain.MaxPrice {
		return componentDomain.FilterComponents{}, fmt.Errorf("price filter exceeds the catalog limit")
	}
	if minPrice > maxPrice && maxPrice != 0 {
		return componentDomain.FilterComponents{}, fmt.Errorf("minimum price exceeds maximum price")
	}
	componentsUUIDs := make([]string, 0, len(filter.Uuids))
	if len(filter.Uuids) > 0 {
		componentsUUIDs = filter.Uuids
	}

	componentsNames := make([]string, 0, len(filter.Names))
	if len(filter.Names) > 0 {
		componentsNames = filter.Names
	}

	componentsTags := make([]string, 0, len(filter.Tags))
	if len(filter.Tags) > 0 {
		componentsTags = filter.Tags
	}

	componentsManufacturerCountries := make([]string, 0, len(filter.ManufacturerCountries))
	if len(filter.ManufacturerCountries) > 0 {
		componentsManufacturerCountries = filter.ManufacturerCountries
	}

	componentsCategories := make([]componentDomain.Category, 0, len(filter.Categories))
	if len(filter.Categories) > 0 {
		for _, c := range filter.Categories {
			componentsCategories = append(componentsCategories, ProtoToCategory(c))
		}
	}

	return componentDomain.FilterComponents{
		Page:                  filter.Page,
		PerPage:               filter.PerPage,
		Search:                filter.Search,
		Uuids:                 componentsUUIDs,
		Names:                 componentsNames,
		MinPrice:              minPrice,
		MaxPrice:              maxPrice,
		MinQuantityStock:      filter.QuantityStock,
		Categories:            componentsCategories,
		ManufacturerCountries: componentsManufacturerCountries,
		Tags:                  componentsTags,
	}, nil
}

func ComponentsToProto(components []componentDomain.Component) []*componentV1.Component {
	result := make([]*componentV1.Component, 0, len(components))
	for i := range components {
		result = append(result, ComponentToProto(components[i]))
	}
	return result
}

func ProtoToComponent(pb *componentV1.Component) (componentDomain.Component, error) {
	if pb == nil {
		return componentDomain.Component{}, fmt.Errorf("component is required")
	}

	price, err := money.FromMajorFloat(pb.GetPrice())
	if err != nil {
		return componentDomain.Component{}, fmt.Errorf("price must have at most two decimal places")
	}
	dimensions := ProtoToDimensions(pb.GetDimensions())
	if pb.GetDimensions() != nil && !dimensions.Valid() {
		return componentDomain.Component{}, fmt.Errorf("invalid dimensions")
	}
	var updatedAt *time.Time
	if pb.UpdatedAt != nil {
		t := pb.UpdatedAt.AsTime()
		updatedAt = &t
	}

	return componentDomain.Component{
		UUID:          pb.Uuid,
		Name:          pb.Name,
		Description:   pb.Description,
		Price:         price,
		QuantityStock: pb.QuantityStock,
		Category:      ProtoToCategory(pb.Category),
		Dimensions:    dimensions,
		Manufacturer:  ProtoToManufacturer(pb.Manufacturer),
		Tags:          pb.Tags,
		Metadata:      ProtoToMetadata(pb.Metadata),
		CreatedAt:     pb.CreatedAt.AsTime(),
		UpdatedAt:     updatedAt,
	}, nil
}

// ProtoToCategory преобразует gRPC-перечисление Category в доменную константу.
func ProtoToCategory(cat componentV1.Category) componentDomain.Category {
	switch cat {
	case componentV1.Category_CATEGORY_MOTHERBOARD:
		return componentDomain.CategoryMotherboard
	case componentV1.Category_CATEGORY_CPU:
		return componentDomain.CategoryCPU
	case componentV1.Category_CATEGORY_CPU_COOLER:
		return componentDomain.CategoryCPUCooler
	case componentV1.Category_CATEGORY_POWER_SUPPLY:
		return componentDomain.CategoryPSU
	case componentV1.Category_CATEGORY_SSD:
		return componentDomain.CategorySSD
	case componentV1.Category_CATEGORY_HDD:
		return componentDomain.CategoryHHD
	case componentV1.Category_CATEGORY_RAM:
		return componentDomain.CategoryRAM
	case componentV1.Category_CATEGORY_GPU:
		return componentDomain.CategoryVideoCard
	case componentV1.Category_CATEGORY_CASE:
		return componentDomain.CategoryCase
	default:
		return componentDomain.CategoryUnspecified
	}
}

func ProtoToDimensions(dimensions *componentV1.Dimensions) componentDomain.Dimensions {
	if dimensions == nil {
		return componentDomain.Dimensions{}
	}

	return componentDomain.Dimensions{
		Length: dimensions.Length,
		Width:  dimensions.Width,
		Height: dimensions.Height,
		Weight: dimensions.Weight,
	}
}

// ProtoToManufacturer преобразует gRPC-сообщение Manufacturer в доменную модель.
func ProtoToManufacturer(pb *componentV1.Manufacturer) componentDomain.Manufacturer {
	if pb == nil {
		return componentDomain.Manufacturer{}
	}
	return componentDomain.Manufacturer{
		Name:    pb.Name,
		Country: pb.Country,
		Website: pb.Website,
	}
}

// ProtoToMetadata преобразует gRPC-словарь метаданных в доменную карту.
func ProtoToMetadata(meta map[string]*componentV1.Value) map[string]componentDomain.Metadata {
	result := make(map[string]componentDomain.Metadata, len(meta))
	for k, v := range meta {
		if v == nil {
			result[k] = componentDomain.Metadata{}
			continue
		}

		m := componentDomain.Metadata{}
		switch val := v.Kind.(type) {
		case *componentV1.Value_StringValue:
			str := val.StringValue
			m.StringValue = &str
		case *componentV1.Value_Int64Value:
			i64 := val.Int64Value
			m.Int64Value = &i64
		case *componentV1.Value_DoubleValue:
			d := val.DoubleValue
			m.DoubleValue = &d
		case *componentV1.Value_BoolValue:
			b := val.BoolValue
			m.BoolValue = &b
		}
		result[k] = m
	}
	return result
}
