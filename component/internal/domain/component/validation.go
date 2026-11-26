package component

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

func (c Component) ValidateForWrite() error {
	switch {
	case c.Price <= 0 || c.Price > MaxPrice:
		return fmt.Errorf("%w: price must be between 0.01 and %s", ErrInvalidComponent, MaxPrice)
	case c.QuantityStock < 0 || c.QuantityStock > 1000:
		return fmt.Errorf("%w: quantity_stock must be between 0 and 1000", ErrInvalidComponent)
	case utf8.RuneCountInString(strings.TrimSpace(c.Manufacturer.Name)) < 3:
		return fmt.Errorf("%w: manufacturer name must have at least three characters", ErrInvalidComponent)
	case c.Dimensions != (Dimensions{}) && !c.Dimensions.Valid():
		return fmt.Errorf("%w: invalid dimensions", ErrInvalidComponent)
	}
	return nil
}

func (d Dimensions) Valid() bool {
	return d.Length > 0 && d.Length < 300 &&
		d.Width > 0 && d.Width < 300 &&
		d.Height > 0 && d.Height < 300 &&
		d.Weight > 0 && d.Weight < 40
}
