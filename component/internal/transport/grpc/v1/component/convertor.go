package v1

import (
	"time"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
	"google.golang.org/protobuf/types/known/timestamppb"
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
		Price:         component.Price,
		QuantityStock: component.QuantityStock,
		Metadata:      metadataToProto(component.Metadata),
		Category:      CategoryToProto(component.Category),
		Manufacturer:  manufacturerToProto(component.Manufacturer),
		CreatedAt:     timestamppb.New(component.CreatedAt),
		UpdatedAt:     updatedAt,
	}
}

func CategoryToProto(category componentDomain.Category) componentV1.Category {
	switch category {
	case componentDomain.CategoryMotherboard:
		return componentV1.Category_CATEGORY_MOTHERBOARD
	case componentDomain.CategoryCPU:
		return componentV1.Category_CATEGORY_CPU
	case componentDomain.CategoryCPUCooler:
		return componentV1.Category_CATEGORY_CPU_COOLER
	case componentDomain.CategoryPSU:
		return componentV1.Category_CATEGORY_PSU
	case componentDomain.CategorySSD:
		return componentV1.Category_CATEGORY_SSD
	case componentDomain.CategoryHHD:
		return componentV1.Category_CATEGORY_HHD
	case componentDomain.CategoryRAM:
		return componentV1.Category_CATEGORY_RAM
	case componentDomain.CategoryVideoCard:
		return componentV1.Category_CATEGORY_VIDEO_CARD
	case componentDomain.CategoryCase:
		return componentV1.Category_CATEGORY_CASE
	default:
		return componentV1.Category_CATEGORY_UNSPECIFIED
	}
}

func manufacturerToProto(m componentDomain.Manufacturer) *componentV1.Manufacturer {
	return &componentV1.Manufacturer{
		Name:    m.Name,
		Country: m.Country,
		Website: m.Website,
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

func ComponentsFilterToModel(filter *componentV1.FilterComponents) componentDomain.FilterComponents {
	if filter == nil {
		return componentDomain.FilterComponents{}
	}

	componentsUUIDs := make([]string, 0, len(filter.Uuids))
	if len(filter.Uuids) > 0 {
		componentsUUIDs = filter.Uuids
	}

	componentsNames := make([]string, 0, len(filter.Names))
	if len(filter.Names) > 0 {
		componentsUUIDs = filter.Names
	}

	componentsTags := make([]string, 0, len(filter.Tags))
	if len(filter.Tags) > 0 {
		componentsUUIDs = filter.Tags
	}

	componentsManufacturerCountries := make([]string, 0, len(filter.ManufacturerCountries))
	if len(filter.ManufacturerCountries) > 0 {
		componentsUUIDs = filter.ManufacturerCountries
	}

	componentsCategories := make([]componentDomain.Category, 0, len(filter.Categories))
	if len(filter.Categories) > 0 {
		for _, c := range filter.Categories {
			componentsCategories = append(componentsCategories, componentDomain.Category(c.String()))
		}
	}

	return componentDomain.FilterComponents{
		Uuids:                 componentsUUIDs,
		Names:                 componentsNames,
		Categories:            componentsCategories,
		ManufacturerCountries: componentsManufacturerCountries,
		Tags:                  componentsTags,
	}
}

func ComponentsToProto(components []componentDomain.Component) []*componentV1.Component {
	result := make([]*componentV1.Component, 0, len(components))
	for _, component := range components {
		result = append(result, ComponentToProto(component))
	}
	return result
}

func ProtoToComponent(pb *componentV1.Component) componentDomain.Component {
	if pb == nil {
		return componentDomain.Component{}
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
		Price:         pb.Price,
		QuantityStock: pb.QuantityStock,
		Metadata:      ProtoToMetadata(pb.Metadata),
		Category:      ProtoToCategory(pb.Category),
		Manufacturer:  ProtoToManufacturer(pb.Manufacturer),
		CreatedAt:     pb.CreatedAt.AsTime(),
		UpdatedAt:     updatedAt,
	}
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
	case componentV1.Category_CATEGORY_PSU:
		return componentDomain.CategoryPSU
	case componentV1.Category_CATEGORY_SSD:
		return componentDomain.CategorySSD
	case componentV1.Category_CATEGORY_HHD:
		return componentDomain.CategoryHHD
	case componentV1.Category_CATEGORY_RAM:
		return componentDomain.CategoryRAM
	case componentV1.Category_CATEGORY_VIDEO_CARD:
		return componentDomain.CategoryVideoCard
	case componentV1.Category_CATEGORY_CASE:
		return componentDomain.CategoryCase
	default:
		return componentDomain.CategoryUnspecified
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

// ProtoToComponentsList преобразует срез gRPC-компонентов в доменный срез.
func ProtoToComponentsList(pbComponents []*componentV1.Component) []componentDomain.Component {
	result := make([]componentDomain.Component, 0, len(pbComponents))
	for _, pb := range pbComponents {
		result = append(result, ProtoToComponent(pb))
	}
	return result
}
