package order

import "context"

func (uc *OrderUseCase) ExecuteDelete(ctx context.Context, uuid string) error {
	fn := "internal.usecase.order.delete"

	id, err := parseUUID(uuid, "order")
	if err != nil {
		return err
	}

	logs := uc.logger.With().Str("fn", fn).Str("order_uuid", id).Logger()
	err = uc.orderRepo.Delete(ctx, id)
	if err != nil {
		logs.Error().Str("error", err.Error()).Msg("failed to delete order by id")
		return err
	}

	return nil
}
