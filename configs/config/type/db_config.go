package configtype

type DBConfig struct {
	configName string
	host       string
	user       string
	pass       string
	port       string
	name       string
	connPool   DBConnPoolConf
}

func NewDBConfig() *DBConfig {
	return &DBConfig{
		configName: "",
		host:       "",
		user:       "",
		pass:       "",
		port:       "",
		name:       "",
		connPool: DBConnPoolConf{
			maxOpenConn:      1,
			maxIddleConn:     1,
			maxIddleTimeConn: 1,
			maxLifeTimeConn:  1,
		},
	}
}

func (c *DBConfig) SetConfigName(val string) *DBConfig {
	c.configName = val
	return c
}

func (c *DBConfig) ConfigName() string {
	return c.configName
}

func (c *DBConfig) SetHost(val string) *DBConfig {
	c.host = val
	return c
}

func (c *DBConfig) Host() string {
	return c.host
}

func (c *DBConfig) SetUser(val string) *DBConfig {
	c.user = val
	return c
}

func (c *DBConfig) User() string {
	return c.user
}

func (c *DBConfig) SetPass(val string) *DBConfig {
	c.pass = val
	return c
}

func (c *DBConfig) Pass() string {
	return c.pass
}

func (c *DBConfig) SetPort(val string) *DBConfig {
	c.port = val
	return c
}

func (c *DBConfig) Port() string {
	return c.port
}

func (c *DBConfig) SetName(val string) *DBConfig {
	c.name = val
	return c
}

func (c *DBConfig) Name() string {
	return c.name
}

func (c *DBConfig) SetConnPool(val DBConnPoolConf) *DBConfig {
	c.connPool = val
	return c
}

func (c *DBConfig) ConnPool() *DBConnPoolConf {
	return &c.connPool
}

type DBConnPoolConf struct {
	maxOpenConn      int
	maxIddleConn     int
	maxIddleTimeConn int
	maxLifeTimeConn  int
}

func NewDBConnPoolConf() *DBConnPoolConf {
	return &DBConnPoolConf{
		maxOpenConn:      1,
		maxIddleConn:     1,
		maxIddleTimeConn: 1,
		maxLifeTimeConn:  1,
	}
}

func (c *DBConnPoolConf) SetMaxOpenConn(val int) *DBConnPoolConf {
	c.maxOpenConn = val
	return c
}

func (c *DBConnPoolConf) MaxOpenConn() int {
	return c.maxOpenConn
}

func (c *DBConnPoolConf) SetMaxIddleConn(val int) *DBConnPoolConf {
	c.maxIddleConn = val
	return c
}

func (c *DBConnPoolConf) MaxIddleConn() int {
	return c.maxIddleConn
}

func (c *DBConnPoolConf) SetMaxIddleTimeConn(val int) *DBConnPoolConf {
	c.maxIddleTimeConn = val
	return c
}

func (c *DBConnPoolConf) MaxIddleTimeConn() int {
	return c.maxIddleTimeConn
}

func (c *DBConnPoolConf) SetMaxLifeTimeConn(val int) *DBConnPoolConf {
	c.maxLifeTimeConn = val
	return c
}

func (c *DBConnPoolConf) MaxLifeTimeConn() int {
	return c.maxLifeTimeConn
}
