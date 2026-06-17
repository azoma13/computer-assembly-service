package v1

import (
	"context"

	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func (s *serverAPI) List(ctx context.Context, req *componentV1.ListRequest) (*componentV1.ListResponse, error) {
	components, err := s.componentUC.List.Execute(ctx, ComponentsFilterToModel(req.Filter))
	if err != nil {
        return nil, status.Errorf(codes.Internal, "internal error component server")
	}

    return &componentV1.ListResponse{Components: ComponentsToProto(components)}, nil
}