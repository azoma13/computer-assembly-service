package component

import "time"

// Component основная сущность домена.
type Component struct {
	UUID           string
	Name           string
	Description    string
	Price          float64
	QuantityStock  int64
	Category       Category
	Dimensions     Dimensions
	Manufacturer   Manufacturer
	Tags           []string
	Metadata       map[string]Value
	UpdatedAt      time.Time
	CreatedAt      time.Time
}