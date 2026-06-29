package order

import "context"

func (uc *OrderUseCase) ExecuteDelete(ctx context.Context, uuid string) error {
	fn := "internal.usecase.order.Delete"
	logs := uc.logger.Error().Str("fn", fn)

	err := uc.orderRepo.Delete(ctx, uuid)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to delete order by id")
		return err
	}

	return nil
}
