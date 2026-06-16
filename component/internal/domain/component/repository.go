package component

import "context"

type ComponentRepository interface {
	Create(ctx context.Context, component Component) (string, error)
}