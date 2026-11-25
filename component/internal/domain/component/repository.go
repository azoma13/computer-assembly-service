package component

import (
	"context"
)

//nolint:revive // ComponentRepository более читаемо
type ComponentRepository interface {
	ByID(ctx context.Context, uuid string) (Component, error)
	Create(ctx context.Context, component Component) (string, error)
	Delete(ctx context.Context, uuid string) error
	List(ctx context.Context, filter FilterComponents) ([]Component, error)
	Update(ctx context.Context, uuid string, component Component, fields []string) error
}
