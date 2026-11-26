package v1

import (
	"context"
	"fmt"

	"github.com/azoma13/computer-assembly-service/order/internal/client/converter"
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (c *ComponentClient) List(ctx context.Context, filter componentDomain.FilterComponent) ([]*componentDomain.Component, error) {
	fn := "internal.client.grpc.component.v1.list"

	res, err := c.client.List(ctx, &componentV1.ListRequest{Filter: converter.DomainToGrpcComponentFilter(filter)})
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}

	components := make([]*componentDomain.Component, 0, len(res.Components))
	for _, comp := range res.Components {
		component, err := converter.ComponentGrpcToDomain(comp)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", fn, err)
		}
		components = append(components, component)
	}

	return components, nil
}
