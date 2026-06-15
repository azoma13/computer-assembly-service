package component

// Value представляет одно из возможных значений метаданных.
type Value struct {
	StringValue *string
	Int64Value  *int64
	DoubleValue *float64
	BoolValue   *bool
}