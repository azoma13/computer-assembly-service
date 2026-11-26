package converter

import (
	"fmt"

	"github.com/azoma13/computer-assembly-service/shared/money"

	"google.golang.org/protobuf/types/known/timestamppb"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	orderDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/order"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
	paymentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/payment"
)

var categoryMappingGrpc = map[componentV1.Category]componentDomain.Category{
	componentV1.Category_CATEGORY_UNSPECIFIED:  componentDomain.CategoryUnspecified,
	componentV1.Category_CATEGORY_MOTHERBOARD:  componentDomain.CategoryMotherboard,
	componentV1.Category_CATEGORY_CPU:          componentDomain.CategoryCpu,
	componentV1.Category_CATEGORY_CPU_COOLER:   componentDomain.CategoryCpuCooler,
	componentV1.Category_CATEGORY_POWER_SUPPLY: componentDomain.CategoryPsu,
	componentV1.Category_CATEGORY_SSD:          componentDomain.CategorySsd,
	componentV1.Category_CATEGORY_HDD:          componentDomain.CategoryHhd,
	componentV1.Category_CATEGORY_RAM:          componentDomain.CategoryRam,
	componentV1.Category_CATEGORY_GPU:          componentDomain.CategoryVideoCard,
	componentV1.Category_CATEGORY_CASE:         componentDomain.CategoryCase,
}

func ComponentGrpcToDomain(component *componentV1.Component) (*componentDomain.Component, error) {
	if component == nil {
		return nil, fmt.Errorf("component missing from catalog response")
	}
	price, err := money.FromMajorFloat(component.Price)
	if err != nil || price <= 0 || price > componentDomain.MaxPrice {
		return nil, fmt.Errorf("invalid catalog price in component %s", component.Uuid)
	}
	res := &componentDomain.Component{
		UUID:          component.Uuid,
		Name:          component.Name,
		Description:   component.Description,
		Price:         price,
		QuantityStock: component.QuantityStock,
		Category:      mapGrpcCategoryToDomain(component.Category),
		Tags:          append([]string{}, component.Tags...),
		Metadata:      convertGrpcMetadataToDomain(component.Metadata),
	}

	if component.Dimensions != nil {
		res.Dimensions = componentDomain.Dimensions{
			Length: component.Dimensions.Length,
			Width:  component.Dimensions.Width,
			Height: component.Dimensions.Height,
			Weight: component.Dimensions.Weight,
		}
	}

	if component.Manufacturer != nil {
		res.Manufacturer = componentDomain.Manufacturer{
			Name:    component.Manufacturer.Name,
			Country: component.Manufacturer.Country,
			Website: component.Manufacturer.Website,
		}
	}

	if component.UpdatedAt != nil {
		t := component.UpdatedAt.AsTime()
		res.UpdatedAt = &t
	}

	if component.CreatedAt != nil {
		res.CreatedAt = component.CreatedAt.AsTime()
	}
	return res, nil
}

func mapGrpcCategoryToDomain(cat componentV1.Category) componentDomain.Category {
	if mapped, ok := categoryMappingGrpc[cat]; ok {
		return mapped
	}
	return componentDomain.CategoryUnspecified
}

func convertGrpcMetadataToDomain(metadata map[string]*componentV1.Value) map[string]componentDomain.Metadata {
	if metadata == nil {
		return nil
	}
	meta := make(map[string]componentDomain.Metadata, len(metadata))
	for key, val := range metadata {
		if val == nil {
			continue
		}
		meta[key] = convertGrpcValueToDomain(val)
	}

	return meta
}

func convertGrpcValueToDomain(v *componentV1.Value) componentDomain.Metadata {
	meta := componentDomain.Metadata{}
	switch kind := v.Kind.(type) {
	case *componentV1.Value_StringValue:
		meta.StringValue = &kind.StringValue
	case *componentV1.Value_Int64Value:
		meta.Int64Value = &kind.Int64Value
	case *componentV1.Value_DoubleValue:
		meta.DoubleValue = &kind.DoubleValue
	case *componentV1.Value_BoolValue:
		meta.BoolValue = &kind.BoolValue
	}
	return meta
}

func DomainToGrpcComponent(domainComp *componentDomain.Component) *componentV1.Component {
	if domainComp == nil {
		return nil
	}
	grpcComp := &componentV1.Component{
		Uuid:          domainComp.UUID,
		Name:          domainComp.Name,
		Description:   domainComp.Description,
		Price:         domainComp.Price.MajorFloat(),
		QuantityStock: domainComp.QuantityStock,
		Category:      mapDomainCategoryToGrpc(domainComp.Category),
		Tags:          append([]string{}, domainComp.Tags...),
		Metadata:      convertDomainMetadataToGrpc(domainComp.Metadata),
	}

	if dimensions := domainComp.Dimensions; dimensions != (componentDomain.Dimensions{}) {
		grpcComp.Dimensions = &componentV1.Dimensions{
			Length: dimensions.Length,
			Width:  dimensions.Width,
			Height: dimensions.Height,
			Weight: dimensions.Weight,
		}
	}

	grpcComp.Manufacturer = &componentV1.Manufacturer{
		Name:    domainComp.Manufacturer.Name,
		Country: domainComp.Manufacturer.Country,
		Website: domainComp.Manufacturer.Website,
	}

	if domainComp.UpdatedAt != nil {
		grpcComp.UpdatedAt = timestamppb.New(*domainComp.UpdatedAt)
	}
	grpcComp.CreatedAt = timestamppb.New(domainComp.CreatedAt)

	return grpcComp
}

func mapDomainCategoryToGrpc(cat componentDomain.Category) componentV1.Category {
	switch cat {
	case componentDomain.CategoryMotherboard:
		return componentV1.Category_CATEGORY_MOTHERBOARD
	case componentDomain.CategoryCpu:
		return componentV1.Category_CATEGORY_CPU
	case componentDomain.CategoryCpuCooler:
		return componentV1.Category_CATEGORY_CPU_COOLER
	case componentDomain.CategoryPsu:
		return componentV1.Category_CATEGORY_POWER_SUPPLY
	case componentDomain.CategorySsd:
		return componentV1.Category_CATEGORY_SSD
	case componentDomain.CategoryHhd:
		return componentV1.Category_CATEGORY_HDD
	case componentDomain.CategoryRam:
		return componentV1.Category_CATEGORY_RAM
	case componentDomain.CategoryVideoCard:
		return componentV1.Category_CATEGORY_GPU
	case componentDomain.CategoryCase:
		return componentV1.Category_CATEGORY_CASE
	default:
		return componentV1.Category_CATEGORY_UNSPECIFIED
	}
}

func convertDomainMetadataToGrpc(domainMeta map[string]componentDomain.Metadata) map[string]*componentV1.Value {
	if domainMeta == nil {
		return nil
	}
	grpcMeta := make(map[string]*componentV1.Value, len(domainMeta))
	for key, val := range domainMeta {
		grpcMeta[key] = convertDomainValueToGrpc(val)
	}
	return grpcMeta
}

func convertDomainValueToGrpc(val componentDomain.Metadata) *componentV1.Value {
	v := &componentV1.Value{}
	switch {
	case val.StringValue != nil:
		v.Kind = &componentV1.Value_StringValue{StringValue: *val.StringValue}
	case val.Int64Value != nil:
		v.Kind = &componentV1.Value_Int64Value{Int64Value: *val.Int64Value}
	case val.DoubleValue != nil:
		v.Kind = &componentV1.Value_DoubleValue{DoubleValue: *val.DoubleValue}
	case val.BoolValue != nil:
		v.Kind = &componentV1.Value_BoolValue{BoolValue: *val.BoolValue}
	}
	return v
}

func DomainToGrpcComponentFilter(filter componentDomain.FilterComponent) *componentV1.FilterComponents {
	categories := make([]componentV1.Category, 0, len(filter.Categories))

	for _, cat := range filter.Categories {
		categories = append(categories, mapDomainCategoryToGrpc(cat))
	}

	return &componentV1.FilterComponents{
		Uuids:                 filter.UUIDs,
		Names:                 filter.Names,
		MinPrice:              filter.MinPrice.MajorFloat(),
		MaxPrice:              filter.MaxPrice.MajorFloat(),
		QuantityStock:         filter.MinQuantityStock,
		Categories:            categories,
		ManufacturerCountries: filter.ManufacturerCountries,
		Tags:                  filter.Tags,
		Page:                  filter.Page,
		PerPage:               filter.PerPage,
		Search:                filter.Search,
	}
}

func MapDomainPaymentMethodToGrpc(method orderDomain.PaymentMethod) paymentV1.PaymentMethod {
	switch method {
	case orderDomain.PaymentMethodCard:
		return paymentV1.PaymentMethod_PAYMENT_METHOD_CARD
	case orderDomain.PaymentMethodCash:
		return paymentV1.PaymentMethod_PAYMENT_METHOD_CASH
	case orderDomain.PaymentMethodSbp:
		return paymentV1.PaymentMethod_PAYMENT_METHOD_SBP
	default:
		return paymentV1.PaymentMethod_PAYMENT_METHOD_UNDEFINED
	}
}
