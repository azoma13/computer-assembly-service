package v1

import (
	"time"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/component/internal/utils/value"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"

	"google.golang.org/protobuf/types/known/timestamppb"
)

// ComponentModelToProto конвертирует доменную модель в protobuf.
func ComponentModelToProto(comp *componentDomain.Component) *componentV1.Component {
    if comp == nil {
        return nil
    }

    category := componentV1.Category(comp.Category)

    dims := &componentV1.Dimensions{
        Length: comp.Dimensions.Length,
        Width:  comp.Dimensions.Width,
        Height: comp.Dimensions.Height,
        Weight: comp.Dimensions.Weight,
    }

    manuf := &componentV1.Manufacturer{
        Name:    comp.Manufacturer.Name,
        Country: comp.Manufacturer.Country,
        Website: comp.Manufacturer.Website,
    }

    metadata := make(map[string]*componentV1.Value)
    for key, val := range comp.Metadata {
        metadata[key] = value.ValueToProto(val)
    }

    return &componentV1.Component{
        Uuid:          comp.UUID,
        Name:          comp.Name,
        Description:   comp.Description,
        Price:         comp.Price,
        QuantityStock: comp.QuantityStock,
        Category:      category,
        Dimensions:    dims,
        Manufacturer:  manuf,
        Tags:          comp.Tags,
        Metadata:      metadata,
        UpdatedAt:     timestamppb.New(comp.UpdatedAt),
        CreatedAt:     timestamppb.New(comp.CreatedAt),
    }
}

// ComponentProtoToModel конвертирует protobuf в доменную модель.
func ComponentProtoToModel(pb *componentV1.Component) *componentDomain.Component {
    if pb == nil {
        return nil
    }

    category := componentDomain.Category(pb.Category)

    dims := componentDomain.Dimensions{}
    if pb.Dimensions != nil {
        dims = componentDomain.Dimensions{
            Length: pb.Dimensions.Length,
            Width:  pb.Dimensions.Width,
            Height: pb.Dimensions.Height,
            Weight: pb.Dimensions.Weight,
        }
    }

    manuf := componentDomain.Manufacturer{}
    if pb.Manufacturer != nil {
        manuf = componentDomain.Manufacturer{
            Name:    pb.Manufacturer.Name,
            Country: pb.Manufacturer.Country,
            Website: pb.Manufacturer.Website,
        }
    }

    metadata := make(map[string]componentDomain.Value)
    for key, val := range pb.Metadata {
        metadata[key] = value.ValueFromProto(val)
    }

    updatedAt := time.Time{}
    if pb.UpdatedAt != nil {
        updatedAt = pb.UpdatedAt.AsTime()
    }
    createdAt := time.Time{}
    if pb.CreatedAt != nil {
        createdAt = pb.CreatedAt.AsTime()
    }

    return &componentDomain.Component{
        UUID:           pb.Uuid,
        Name:           pb.Name,
        Description:    pb.Description,
        Price:          pb.Price,
        QuantityStock:  pb.QuantityStock,
        Category:       category,
        Dimensions:     dims,
        Manufacturer:   manuf,
        Tags:           pb.Tags,
        Metadata:       metadata,
        UpdatedAt:      updatedAt,
        CreatedAt:      createdAt,
    }
}