package component

import (
	"context"

	componentDomain "github.com/azoma13/computer-assembly-service/order/internal/domain/component"
)

func (uc *UseCaseComponent) ExecuteUpdate(ctx context.Context, uuid string, updateFields map[string]any) error {
	fn := "internal.usecase.component.update"
	logs := uc.logger.Error().Str("fn", fn)

	existComponent, err := uc.componentClient.ByID(ctx, uuid)
	if err != nil {
		logs.Str("error", err.Error()).Msg("failed to get component by uuid")
		return err
	}

	for key, val := range updateFields {
		switch key {
		case "name":
			existComponent.Name = val.(string)
		case "description":
			existComponent.Description = val.(string)
		case "price":
			existComponent.Price = val.(float64)
		case "quantity_stock":
			existComponent.QuantityStock = val.(int64)
		case "category":
			existComponent.Category = val.(componentDomain.Category)
		case "dimensions":
			existComponent.Dimensions = val.(componentDomain.Dimensions)
		case "manufacturer":
			existComponent.Manufacturer = val.(componentDomain.Manufacturer)
		case "tags":
			existComponent.Tags = val.([]string)
		case "metadata":
			existComponent.Metadata = val.(map[string]componentDomain.Metadata)
		default:
			continue
		}
	}

	if err := uc.componentClient.Update(ctx, uuid, existComponent); err != nil {
		logs.Str("error", err.Error()).Msg("failed to update component")
		return err
	}
	return nil
}
