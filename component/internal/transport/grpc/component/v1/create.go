package v1

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/azoma13/computer-assembly-service/component/internal/transport/grpc/converter"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (s *serverAPI) Create(ctx context.Context, req *componentV1.CreateRequest) (*componentV1.CreateResponse, error) {
	id, err := s.componentUC.Create.Execute(ctx, converter.ProtoToComponent(req.Component))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error component server")
	}

	return &componentV1.CreateResponse{
		Uuid: id,
	}, nil
}
