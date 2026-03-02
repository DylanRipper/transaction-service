package enums

import "errors"

type CurrencyEnum uint8
type MapCurrencyEnum map[string]CurrencyEnum

const (
	USD CurrencyEnum = iota + 1
	EUR
	IDR
)

var mapCurrencyEnum = MapCurrencyEnum{
	"USD": USD,
	"EUR": EUR,
	"IDR": IDR,
}

func GetCurrencyEnum(s string) (*CurrencyEnum, error) {
	if val, found := mapCurrencyEnum[s]; found {
		return &val, nil
	}

	return nil, errors.New("unknown currency enum value")
}

func (w CurrencyEnum) GetCode() string {
	return [...]string{
		"USD",
		"EUR",
		"IDR",
	}[w-1]
}

func (w CurrencyEnum) GetSentenceLabel() string {
	return [...]string{
		"United States Dollar",
		"Euro",
		"Indonesian Rupiah",
	}[w-1]
}
