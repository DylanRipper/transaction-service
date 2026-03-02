package configtype

type JwtConfig struct {
	hashKeyInternal string
	hashKeyService  string
}

func (c *JwtConfig) SetHashKeyInternal(val string) *JwtConfig {
	c.hashKeyInternal = val
	return c
}

func (c *JwtConfig) HashKeyInternal() string {
	return c.hashKeyInternal
}

func (c *JwtConfig) SetHashKeyService(val string) *JwtConfig {
	c.hashKeyService = val
	return c
}

func (c *JwtConfig) HashKeyService() string {
	return c.hashKeyService
}

func NewJwtConfig() *JwtConfig {
	return &JwtConfig{}
}
