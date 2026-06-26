package v1

import (
	"context"
	"errors"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/component/internal/transport/grpc/converter"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (s *serverAPI) Update(ctx context.Context, req *componentV1.UpdateRequest) (*emptypb.Empty, error) {
	err := s.componentUC.Update.Execute(ctx, req.Uuid, converter.ProtoToComponent(req.GetComponent()))
	if err != nil {
		if errors.Is(err, componentDomain.ErrComponentNotFound) {
			return nil, status.Errorf(codes.NotFound, "component not found: uuid{%s}", req.Uuid)
		}
		return nil, status.Errorf(codes.Internal, "internal error")
	}

	return &emptypb.Empty{}, nil
}
