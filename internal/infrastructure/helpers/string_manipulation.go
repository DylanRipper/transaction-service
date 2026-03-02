package apihelpers

import (
	"strconv"
	"strings"
)

func PointerToString(val *string) string {
	if val == nil {
		return ""
	}
	return *val
}

func PointerToFloat64(val *float64) float64 {
	if val == nil {
		return float64(0)
	}
	return *val
}

func ReplaceQuoteFromStringPointer(val *string) string {
	return strings.ReplaceAll(PointerToString(val), "'", "")
}

func ReplaceQuoteFromString(val string) string {
	return strings.ReplaceAll(val, "'", "")
}

func StringToFloat64(val string) float64 {
	var res float64
	res, err := strconv.ParseFloat(val, 64)
	if err != nil {
		return res
	}
	return res
}

func StringToInt(val string) int {
	var res int
	res, err := strconv.Atoi(val)
	if err != nil {
		return res
	}
	return res
}

func StringToUint64(val string) uint64 {
	var res uint64
	res, err := strconv.ParseUint(val, 10, 64)
	if err != nil {
		return res
	}
	return res
}

func Uint64ToString(val uint64) string {
	return strconv.FormatUint(val, 10)
}

func StringToUint32(s string) uint32 {
	var u = uint32(0)
	if s == "" {
		return u
	}

	v, err := strconv.ParseUint(s, 10, 32)
	if err != nil {
		return u
	}
	return uint32(v)
}

func IntPointerTostring(number *int) string {
	if number == nil {
		return "0"
	}
	val := "0"
	valStr := strconv.Itoa(*number)
	if valStr != "" {
		valStr = val
	}
	return val
}

func StringPointerToUint32Pointer(val *string) *uint32 {
	var zero uint32 = 0

	if val == nil {
		return &zero
	}
	if *val == "" {
		return &zero
	}
	n, err := strconv.ParseUint(*val, 10, 64)
	if err != nil {
		return &zero
	}
	num := uint32(n)
	return &num
}
