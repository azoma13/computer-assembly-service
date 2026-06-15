package component

import "github.com/rs/zerolog"

type ComponentUseCases struct {
	ByID *ByIDUseCase
	Create *CreateUseCase 
	Delete *DeleteUseCase
	List *ListUseCase
}

func NewComponentUseCases(logger *zerolog.Logger) *ComponentUseCases {
	return &ComponentUseCases{
		ByID: NewByIDUseCase(logger),
		Create: NewCreateUseCase(logger),
		Delete: NewDeleteUseCase(logger),
		List: NewListUseCase(logger),
	}
}