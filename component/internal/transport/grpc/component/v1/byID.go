package v1

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/component/internal/transport/grpc/converter"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (s *serverAPI) ByID(ctx context.Context, req *componentV1.ByIDRequest) (*componentV1.ByIDResponse, error) {
	component, err := s.componentUC.ByID.Execute(ctx, req.Uuid)
	if err != nil {
		if errors.Is(err, componentDomain.ErrComponentNotFound) {
			return nil, status.Errorf(codes.NotFound, "component not found: uuid{%s}", req.Uuid)
		}
		return nil, status.Errorf(codes.Internal, "internal error component server")
	}

	return &componentV1.ByIDResponse{
		Component: converter.ComponentToProto(component),
	}, nil
}
