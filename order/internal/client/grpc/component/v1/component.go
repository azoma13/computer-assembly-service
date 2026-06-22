package v1

import (
	"github.com/azoma13/computer-assembly-service/order/internal/client/grpc"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

var _ grpc.ComponentClient = (*ComponentClient)(nil)

type ComponentClient struct {
	client componentV1.ComponentsClient
}

func NewComponentClient(client componentV1.ComponentsClient) *ComponentClient {
	return &ComponentClient{
		client: client,
	}
}