package v1

import (
	"context"
	"fmt"

	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (c *ComponentClient) Delete(ctx context.Context, uuid string) (error) {
	fn := "internal.client.grpc.component.v1.delete"

	_, err := c.client.Delete(ctx, &componentV1.DeleteRequest{Uuid: uuid})
	if err != nil {
		return fmt.Errorf("%s: %w", fn, err)
	}
	
	return nil
}
