// Package money represents monetary amounts in hundredths of a currency unit.
package money

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

type Amount int64

var errInvalidAmount = errors.New("amount must be a nonnegative decimal representable in minor units")

// Parse converts a nonnegative decimal amount without rounding.
func Parse(value string) (Amount, error) {
	decimal, exponentText, scientific := strings.Cut(strings.ToLower(value), "e")
	var exponent int
	if scientific {
		parsed, err := strconv.Atoi(exponentText)
		if err != nil || parsed < -100 || parsed > 100 {
			return 0, errInvalidAmount
		}
		exponent = parsed
	}
	whole, fraction, hasPoint := strings.Cut(decimal, ".")
	if whole == "" || (hasPoint && fraction == "") {
		return 0, errInvalidAmount
	}
	digits := whole + fraction
	for _, digit := range digits {
		if digit < '0' || digit > '9' {
			return 0, errInvalidAmount
		}
	}
	digits = strings.TrimLeft(digits, "0")
	if digits == "" {
		return 0, nil
	}

	scale := 2 + exponent - len(fraction)
	if scale < 0 {
		end := len(digits) + scale
		if end <= 0 || strings.Trim(digits[end:], "0") != "" {
			return 0, errInvalidAmount
		}
		digits = digits[:end]
		scale = 0
	}
	if len(digits)+scale > 19 {
		return 0, errInvalidAmount
	}
	minor, err := strconv.ParseInt(digits+strings.Repeat("0", scale), 10, 64)
	if err != nil {
		return 0, errInvalidAmount
	}
	return Amount(minor), nil
}

// FromMajorFloat adapts the existing gRPC double fields to fixed-point amounts.
func FromMajorFloat(value float64) (Amount, error) {
	return Parse(strconv.FormatFloat(value, 'f', -1, 64))
}

func (a Amount) MajorFloat() float64 { return float64(a) / 100 }

func (a Amount) String() string {
	if a < 0 {
		return fmt.Sprintf("-%d.%02d", -(a / 100), -(a % 100))
	}
	return fmt.Sprintf("%d.%02d", a/100, a%100)
}

func (a Amount) MarshalJSON() ([]byte, error) {
	return []byte(a.String()), nil
}

func (a *Amount) UnmarshalJSON(data []byte) error {
	value, err := Parse(string(data))
	if err != nil {
		return err
	}
	*a = value
	return nil
}
