package component

import (
	"github.com/rs/zerolog"

	componentDomain "github.com/azoma13/computer-assembly-service/component/internal/domain/component"
)

//nolint:revive // ComponentUseCase более читаемо
type ComponentUseCase struct {
	ByID    *ByIDUseCase
	Create  *CreateUseCase
	Deleted *DeleteUseCase
	List    *ListUseCase
	Update  *UpdateUseCase
}

func NewComponentUseCase(componentRepo componentDomain.ComponentRepository, logger *zerolog.Logger) *ComponentUseCase {
	return &ComponentUseCase{
		ByID:    NewByIDUseCase(componentRepo, logger),
		Create:  NewCreateUseCase(componentRepo, logger),
		Deleted: NewDeleteUseCase(componentRepo, logger),
		List:    NewListUseCase(componentRepo, logger),
		Update:  NewUpdateUseCase(componentRepo, logger),
	}
}
