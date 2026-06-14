package v1

import (
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
	"google.golang.org/grpc"
)

type serverAPI struct {
	componentV1.UnimplementedComponentsServer
	// componentUseCase component.UseCase
}

func RegisterComponent(gRPC *grpc.Server) {
	componentV1.RegisterComponentsServer(gRPC, &serverAPI{})
}
