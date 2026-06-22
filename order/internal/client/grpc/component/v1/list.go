package v1

import (
	"context"
	"fmt"

	"github.com/azoma13/computer-assembly-service/order/internal/client/convertor"
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (c *ComponentClient) List(ctx context.Context, filter componentDomain.FilterComponent) ([]*componentDomain.Component, error) {
	fn := "internal.client.grpc.component.v1.list"

	res, err := c.client.List(ctx, &componentV1.ListRequest{Filter: convertor.DomainToGrpcComponentFilter(filter)})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err) 
	}

	components := make([]*componentDomain.Component, 0, len(res.Components))
	for _, comp := range res.Components {
		components = append(components, convertor.ComponentGrpcToDomain(comp))
	}
	
	return components, nil
}