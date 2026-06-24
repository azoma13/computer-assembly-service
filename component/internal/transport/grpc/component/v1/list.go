package v1

import (
	"context"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/azoma13/computer-assembly-service/component/internal/transport/grpc/converter"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (s *serverAPI) List(ctx context.Context, req *componentV1.ListRequest) (*componentV1.ListResponse, error) {
	components, err := s.componentUC.List.Execute(ctx, converter.ComponentsFilterToModel(req.Filter))
	if err != nil {
		return nil, status.Errorf(codes.Internal, "internal error component server")
	}

	return &componentV1.ListResponse{Components: converter.ComponentsToProto(components)}, nil
}
