package enums

import "errors"

type EntryTypeEnum uint8
type MapEntryTypeEnum map[string]EntryTypeEnum

const (
	TopUp EntryTypeEnum = iota + 1
	Payment
	TransferOut
	TransferIn
)

var mapEntryTypeEnum = MapEntryTypeEnum{
	"TOPUP":        TopUp,
	"PAYMENT":      Payment,
	"TRANSFER_OUT": TransferOut,
	"TRANSFER_IN":  TransferIn,
}

func GetEntryTypeEnum(s string) (*EntryTypeEnum, error) {
	if val, found := mapEntryTypeEnum[s]; found {
		return &val, nil
	}

	return nil, errors.New("unknown entry type enum value")
}

func (w EntryTypeEnum) GetCode() string {
	return [...]string{
		"TOPUP",
		"PAYMENT",
		"TRANSFER_OUT",
		"TRANSFER_IN",
	}[w-1]
}

func (w EntryTypeEnum) GetSentenceLabel() string {
	return [...]string{
		"Top-Up",
		"Payment",
		"Transfer Out",
		"Transfer In",
	}[w-1]
}
