package v1

import (
	"context"
	"fmt"

	"github.com/azoma13/computer-assembly-service/order/internal/client/converter"
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (c *ComponentClient) Create(ctx context.Context, component *componentDomain.Component) (string, error) {
	fn := "internal.client.grpc.component.v1.create"

	resp, err := c.client.Create(ctx, &componentV1.CreateRequest{Component: converter.DomainToGrpcComponent(component)})
	if err != nil {
		return "", fmt.Errorf("%s: %w", fn, err)
	}

	return resp.GetUuid(), nil
}
