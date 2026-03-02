package response

import "transaction-service/internal/domain/entities"

type GetWalletResponse struct {
	ID       uint64  `json:"id"`
	Balance  float64 `json:"balance"`
	Currency string  `json:"currency"`
	Status   string  `json:"status"`
}

func TransformGetWalletResponse(data *entities.WalletEntity) GetWalletResponse {
	return GetWalletResponse{
		ID:       data.ID,
		Balance:  data.GetBalanceFloat64(),
		Currency: data.Currency.GetCode(),
		Status:   data.Status.GetCode(),
	}
}
