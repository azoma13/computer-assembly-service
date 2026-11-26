package v1

import (
	"context"
	"errors"
	"slices"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/emptypb"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
	"github.com/azoma13/computer-assembly-service/component/internal/transport/grpc/converter"
	componentV1 "github.com/azoma13/computer-assembly-service/shared/pkg/proto/component"
)

func (s *serverAPI) Update(ctx context.Context, req *componentV1.UpdateRequest) (*emptypb.Empty, error) {
	var fields []string

	if mask := req.GetUpdateMask(); mask != nil {
		fields = mask.GetPaths()
		if len(fields) == 0 {
			return nil, status.Error(codes.InvalidArgument, "update mask is empty")
		}
	}

	if slices.Contains(fields, "dimensions") && req.GetComponent().GetDimensions() == nil {
		return nil, status.Error(codes.InvalidArgument, "dimensions is required by update_mask")
	}

	component, err := converter.ProtoToComponent(req.GetComponent())
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	err = s.componentUC.Update.Execute(
		ctx,
		req.GetUuid(),
		component,
		fields,
	)
	if errors.Is(err, componentDomain.ErrInvalidUpdateField) || errors.Is(err, componentDomain.ErrInvalidComponent) {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	if err != nil {
		if errors.Is(err, componentDomain.ErrComponentNotFound) {
			return nil, status.Errorf(codes.NotFound, "component not found: uuid{%s}", req.Uuid)
		}
		return nil, status.Errorf(codes.Internal, "internal error")
	}

	return &emptypb.Empty{}, nil
}
