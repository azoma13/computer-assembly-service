package component

import "errors"

var ErrComponentNotFound = errors.New("error component not found")
var ErrInvalidUpdateField = errors.New("invalid component update field")
var ErrInvalidComponent = errors.New("invalid component")
