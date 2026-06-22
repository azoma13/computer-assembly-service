package component

import "context"

func (uc *UseCaseComponent) ExecuteDelete(ctx context.Context, uuid string) (error) {
	fn := "internal.usecase.component.delete"
	logs := uc.logger.Error().Str("fn", fn)

	if err := uc.componentClient.Delete(ctx, uuid); err != nil {
		logs.Str("error", err.Error()).Msg("failed to delete component by id")
		return err
	}

	return nil 
}