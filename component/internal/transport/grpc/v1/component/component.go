package v1

import (
	"github.com/azoma13/computer-assembly-service/component/internal/usecase"
	"github.com/azoma13/computer-assembly-service/component/internal/usecase/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
	"google.golang.org/grpc"
)

type serverAPI struct {
	componentV1.UnimplementedComponentsServer
	componentUC *component.ComponentUseCase
}

func RegisterComponent(gRPC *grpc.Server, uc *usecase.UseCase) {
	componentV1.RegisterComponentsServer(gRPC, &serverAPI{componentUC: uc.Component})
}
