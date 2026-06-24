package v1

import (
	"google.golang.org/grpc"

	"github.com/azoma13/computer-assembly-service/component/internal/usecase"
	"github.com/azoma13/computer-assembly-service/component/internal/usecase/component"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

type serverAPI struct {
	componentV1.UnimplementedComponentsServer

	componentUC *component.ComponentUseCase
}

func RegisterComponent(gRPC *grpc.Server, uc *usecase.UseCase) {
	componentV1.RegisterComponentsServer(gRPC, &serverAPI{componentUC: uc.Component})
}
