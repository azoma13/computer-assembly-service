package v1

import (
	"context"
	"fmt"

	"github.com/azoma13/computer-assembly-service/order/internal/client/convertor"
	"github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (c *ComponentClient) Update(ctx context.Context, component *component.Component) (error) {
	fn := "internal.client.grpc.component.v1.update"

	_, err := c.client.Update(ctx, &componentV1.UpdateRequest{Uuid: component.UUID, Component: convertor.DomainToGrpcComponent(component)})
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}

	return nil
}