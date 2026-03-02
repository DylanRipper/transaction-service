package configjwt

import (
	"crypto/md5"
	"io"
	"math"
	"strconv"
	"time"
	configtype "transaction-service/configs/config/type"
	contentjwt "transaction-service/configs/jwt/content"
	apierror "transaction-service/internal/infrastructure/errors"
	pkgerror "transaction-service/pkg/errors"

	jwt "github.com/golang-jwt/jwt/v5"
)

type JWT struct {
	hashkeyInternal string
	hashkeyService  string
}

func (j *JWT) ValidateToken(token string) (*jwt.MapClaims, error) {

	tok, err := jwt.Parse(token, func(jwtToken *jwt.Token) (interface{}, error) {
		if _, ok := jwtToken.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, pkgerror.NewError(apierror.TOKEN_INVALID_SIGN_METHOD, nil)
		}
		return []byte(j.hashkeyInternal), nil
	}, jwt.WithoutClaimsValidation())
	if err != nil {
		return nil, pkgerror.NewError(apierror.FAILED_PARSING_TOKEN, nil)
	}

	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok && !tok.Valid {
		return nil, pkgerror.NewError(apierror.TOKEN_INVALID, nil)
	}

	return &claims, nil
}

func (j *JWT) GenerateToken(content string) (*contentjwt.AuthAccessToken, error) {
	var (
		uid              int
		now              = time.Now()
		currentTimestamp = now.Unix()
	)

	t1 := time.Date(now.Year(), now.Month(), now.Day(), 24, 0, 0, 0, now.Location())
	diff := t1.Sub(now)
	ttl := int64(math.Round(diff.Seconds()))

	h := md5.New()
	_, err := io.WriteString(h, strconv.Itoa(uid))
	if err != nil {
		return nil, pkgerror.NewError(apierror.FAILED_ENCRYPT_DATA, nil)
	}

	_, err = io.WriteString(h, strconv.FormatInt(int64(currentTimestamp), 10))
	if err != nil {
		return nil, pkgerror.NewError(apierror.FAILED_ENCRYPT_DATA, nil)
	}

	exp := currentTimestamp + ttl

	token, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"exp": exp,
		"iat": currentTimestamp,
		"sub": uid,
		"nbf": currentTimestamp,
		"iss": content,
		"jti": h.Sum(nil),
	}).SignedString([]byte(j.hashkeyInternal))
	if err != nil {
		return nil, pkgerror.NewError(apierror.FAILED_SIGN_TOKEN, nil)
	}

	return contentjwt.CreateAuthAccessTokenEntity(token, time.Unix(exp, 0)), nil
}

func NewJWT(conf configtype.JwtConfig) *JWT {
	return &JWT{
		hashkeyInternal: conf.HashKeyInternal(),
		hashkeyService:  conf.HashKeyService(),
	}
}
