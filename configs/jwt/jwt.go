package configjwt

import (
	"encoding/json"
	"time"
	configtype "transaction-service/configs/config/type"
	contentjwt "transaction-service/configs/jwt/content"

	jwt "github.com/golang-jwt/jwt/v5"
)

type IJWTConfig interface {
	GenerateToken(content string) (*contentjwt.AuthAccessToken, error)
	ValidateToken(token string) (*jwt.MapClaims, error)
	GetExpiredTime(claims *jwt.MapClaims) int64
}

type jwtConfig struct {
	conf configtype.JwtConfig
}

// GetExpiredTime implements IJWTConfig.
func (j *jwtConfig) GetExpiredTime(claims *jwt.MapClaims) int64 {
	getClaim := *claims
	_, ok := getClaim["exp"].(float64)
	if !ok {
		return 0
	}
	var expiredTime time.Time
	switch iat := getClaim["exp"].(type) {
	case float64:
		expiredTime = time.Unix(int64(iat), 0)
	case json.Number:
		v, _ := iat.Int64()
		expiredTime = time.Unix(v, 0)
	}
	diff := time.Until(expiredTime).Seconds()

	return int64(diff)
}

// ValidateToken implements IJWTConfig.
func (j *jwtConfig) ValidateToken(token string) (*jwt.MapClaims, error) {
	claim, err := NewJWT(j.conf).ValidateToken(token)
	if err != nil {
		return nil, err
	}
	return claim, nil
}

// GenerateToken implements IJWTConfig.
func (j *jwtConfig) GenerateToken(content string) (*contentjwt.AuthAccessToken, error) {
	claim, err := NewJWT(j.conf).GenerateToken(content)
	if err != nil {
		return nil, err
	}
	return claim, nil
}

func NewJWTConfig(
	conf configtype.JwtConfig,
) IJWTConfig {
	return &jwtConfig{
		conf: conf,
	}
}
