package configjwt

type allCtxKey int

const (
	AllCtxHeader allCtxKey = iota + 1
)

type JWTContent struct {
	ID       uint64 `json:"ID"`
	Username string `json:"Username"`
	Email    string `json:"email"`
}

type AllContextHeader struct {
	ServiceSource string
	RequestID     string
	ApiMethod     string
	Username      string
	Email         string
	TokenClaim    *JWTContent
}
