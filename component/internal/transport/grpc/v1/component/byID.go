package v1

import (
	"context"

	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (s *serverAPI) ByID(ctx context.Context, req *componentV1.ByIDRequest) (*componentV1.ByIDResponse, error) {
	panic("not implement")
	// component, err := s.componentUseCase.GetComponent(ctx, req.Uuid)
	// if err != nil {
	// 	if errors.Is(err, componentDomain.ErrComponentNotFound) {
	// 		return nil, status.Errorf(codes.NotFound, "component not found: uuid{%s}", req.Uuid)
	// 	}
	// 	return nil, status.Errorf(codes.Internal, "internal error component server")
	// }

	// return &componentV1.ByIDResponse{
	// 	Component: ComponentModelToProto(component),
	// }, nil
}
