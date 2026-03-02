package apihelpers

import (
	"fmt"
	"unicode"
)

func ContainString(s []string, str string) bool {
	for _, v := range s {
		if v == str {
			return true
		}
	}
	return false
}

func CheckAllNumberPointer(param any) error {
	if param == nil {
		return fmt.Errorf("is required")
	}

	str, ok := param.(*string)
	if !ok {
		return fmt.Errorf("invalid type, expected *string")
	}

	if *str == "" {
		return fmt.Errorf("is required")
	}

	for _, char := range *str {
		if !unicode.IsDigit(char) {
			return fmt.Errorf("all must be numbers")
		}
	}
	return nil
}

func CheckAllNumber(param any) error {
	if param == nil {
		return fmt.Errorf("is required")
	}

	str, ok := param.(string)
	if !ok {
		return fmt.Errorf("invalid type, expected string")
	}

	if str == "" {
		return fmt.Errorf("is required")
	}

	for _, char := range str {
		if !unicode.IsDigit(char) {
			return fmt.Errorf("all must be numbers")
		}
	}
	return nil
}

func CheckStringEmpty(val string) error {
	if val == "" {
		return fmt.Errorf("value is mandatory")
	}
	return nil
}
