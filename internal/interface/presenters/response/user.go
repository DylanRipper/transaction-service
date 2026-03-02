package response

import (
	"transaction-service/configs/constants"
	contentjwt "transaction-service/configs/jwt/content"
)

type AuthResponse struct {
	AccessToken string `json:"accessToken"`
	ExpiredAt   string `json:"expiredAt"`
}

func TransformAuthResponse(loginResp *contentjwt.AuthAccessToken) AuthResponse {
	return AuthResponse{
		AccessToken: loginResp.GetToken(),
		ExpiredAt:   loginResp.GetExpiredAt().Format(constants.WesternIndonesiaTimeFormat),
	}
}
