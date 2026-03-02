package apihelpers

import (
	"fmt"

	"github.com/shopspring/decimal"
)

func CheckDecimal(param any) error {
	val, _ := param.(decimal.Decimal)
	if val.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("Must be greater than zero")
	}

	return nil
}
