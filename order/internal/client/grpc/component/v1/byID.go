package v1

import (
	"context"
	"fmt"

	convertor "github.com/azoma13/computer-assembly-service/order/internal/client/converter"
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (c *ComponentClient) ByID(ctx context.Context, uuid string) (*componentDomain.Component, error) {
	fn := "internal.client.grpc.component.v1.byID"
	resp, err := c.client.ByID(ctx, &componentV1.ByIDRequest{Uuid: uuid})
	if err != nil {
		return &componentDomain.Component{}, fmt.Errorf("%s: %w", fn, err)
	}

	component, err := convertor.ComponentGrpcToDomain(resp.GetComponent())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", fn, err)
	}
	return component, nil
}
