package configtype

type AppConfig struct {
	appName   string
	appDomain string
	appPort   string
	runMode   string
	runLocal  bool
	withLog   bool
}

func NewAppConfig() *AppConfig {
	return &AppConfig{
		appName:   "",
		runMode:   "developement",
		appDomain: "",
		appPort:   "8080",
		withLog:   false,
		runLocal:  false,
	}
}

func (c *AppConfig) SetAppDomain(val string) *AppConfig {
	c.appDomain = val
	return c
}

func (c *AppConfig) AppDomain() string {
	return c.appDomain
}
func (c *AppConfig) SetAppPort(val string) *AppConfig {
	c.appPort = val
	return c
}

func (c *AppConfig) AppPort() string {
	return c.appPort
}

func (c *AppConfig) SetAppName(val string) *AppConfig {
	c.appName = val
	return c
}

func (c *AppConfig) AppName() string {
	return c.appName
}

func (c *AppConfig) SetRunMode(val string) *AppConfig {
	c.runMode = val
	return c
}

func (c *AppConfig) SetRunLocal(val bool) *AppConfig {
	c.runLocal = val
	return c
}

func (c *AppConfig) RunLocal() bool {
	return c.runLocal
}

func (c *AppConfig) RunMode() string {
	return c.runMode
}

func (c *AppConfig) SetWithLog() *AppConfig {
	c.withLog = true
	return c
}

func (c *AppConfig) WithLog() bool {
	return c.withLog
}
