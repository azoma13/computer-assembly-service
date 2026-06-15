package v1

import (
	"github.com/azoma13/computer-assembly-service/component/internal/usecase/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
	"google.golang.org/grpc"
)

type serverAPI struct {
	componentV1.UnimplementedComponentsServer
	componentUseCase *component.ComponentUseCases
}

func RegisterComponent(
	gRPC *grpc.Server, 
	componentUseCase *component.ComponentUseCases,
	) {
	componentV1.RegisterComponentsServer(gRPC, &serverAPI{})
}
