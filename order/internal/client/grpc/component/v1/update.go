package v1

import (
	"context"
	"fmt"
	"slices"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/fieldmaskpb"

	"github.com/azoma13/computer-assembly-service/order/internal/client/converter"
	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (c *ComponentClient) Update(ctx context.Context, uuid string, updateComponent *componentDomain.Component, fields []string) error {
	fn := "internal.client.grpc.component.v1.update"

	payload := converter.DomainToGrpcComponent(updateComponent)

	if slices.Contains(fields, "dimensions") && payload.Dimensions == nil {
		// Явно переданные нулевые размеры должны пройти проверку protobuf.
		payload.Dimensions = &componentV1.Dimensions{}
	}

	req := &componentV1.UpdateRequest{
		Uuid:       uuid,
		Component:  payload,
		UpdateMask: &fieldmaskpb.FieldMask{Paths: fields},
	}

	_, err := c.client.Update(ctx, req)
	if err != nil {
		if st, ok := status.FromError(err); ok {
			if st.Code() == codes.NotFound {
				return componentDomain.ErrComponentNotFound
			}
		}
		return fmt.Errorf("%s: %w", fn, err)
	}
	return nil
}
