package contentjwt

import "time"

type AuthAccessToken struct {
	token     string
	expiredAt time.Time
}

func (u *AuthAccessToken) GetToken() string {
	return u.token
}

func (u *AuthAccessToken) SetToken(val string) {
	u.token = val
}

func (u *AuthAccessToken) GetExpiredAt() time.Time {
	return u.expiredAt
}

func (u *AuthAccessToken) SetExpiredAt(val time.Time) {
	u.expiredAt = val
}

func CreateAuthAccessTokenEntity(
	token string,
	expiredAt time.Time,
) *AuthAccessToken {
	return &AuthAccessToken{
		token:     token,
		expiredAt: expiredAt,
	}
}
