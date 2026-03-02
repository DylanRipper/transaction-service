package enums

import "errors"

type StatusWalletEnum uint8
type MapStatusWalletEnum map[string]StatusWalletEnum

const (
	Active StatusWalletEnum = iota + 1
	Suspend
)

var mapStatusWalletEnum = MapStatusWalletEnum{
	"ACTIVE":    Active,
	"SUSPENDED": Suspend,
}

func GetStatusWalletEnum(s string) (*StatusWalletEnum, error) {
	if val, found := mapStatusWalletEnum[s]; found {
		return &val, nil
	}

	return nil, errors.New("unknown status wallet enum value")
}

func (w StatusWalletEnum) GetCode() string {
	return [...]string{
		"ACTIVE",
		"SUSPENDED",
	}[w-1]
}

func (w StatusWalletEnum) GetSentenceLabel() string {
	return [...]string{
		"Aktif",
		"Ditangguhkan",
	}[w-1]
}
