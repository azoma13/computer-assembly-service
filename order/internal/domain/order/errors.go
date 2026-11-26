package order

import "errors"

var (
	ErrOrderNotFound = errors.New("error order not found")
	ErrOrderConflict = errors.New("error order conflict")
	ErrInvalidOrder  = errors.New("error invalid order")
)
