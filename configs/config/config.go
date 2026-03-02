package config

import (
	"os"
	"strconv"
	configtype "transaction-service/configs/config/type"

	_ "github.com/joho/godotenv/autoload"
)

var osGetenv = os.Getenv

type Configs struct {
	appConfig configtype.AppConfig
	dbConfig  configtype.DBConfig
	logConfig configtype.LogConfig
	jwtConfig configtype.JwtConfig
}

func (c *Configs) AppConfig() *configtype.AppConfig {
	return &c.appConfig
}

func (c *Configs) DBConfig() *configtype.DBConfig {
	return &c.dbConfig
}

func (c *Configs) LogConfig() *configtype.LogConfig {
	return &c.logConfig
}

func (c *Configs) JwtConfig() *configtype.JwtConfig {
	return &c.jwtConfig
}

func LoadConfig() *Configs {
	appConfig := configtype.NewAppConfig().
		SetAppName(osGetenv("APP_NAME")).
		SetRunMode(osGetenv("RUN_MODE")).
		SetAppDomain(osGetenv("APP_DOMAIN")).
		SetAppPort(osGetenv("APP_PORT")).
		SetWithLog()

	connPoolConf := getConnPoolConf()
	dbConfig := configtype.NewDBConfig().
		SetConfigName("TransactionDB").
		SetHost(osGetenv("DB_HOST")).
		SetUser(osGetenv("DB_USER")).
		SetPass(osGetenv("DB_PASS")).
		SetPort(osGetenv("DB_PORT")).
		SetName(osGetenv("DB_NAME")).
		SetConnPool(*connPoolConf)

	logConfig := configtype.NewLogConfig().
		SetMaxAge(osGetenv("LOG_MAX_AGE")).
		SetRotationTime(osGetenv("LOG_ROTATION_TIME")).
		SetPath(osGetenv("LOG_PATH"))

	jwtConf := configtype.NewJwtConfig().
		SetHashKeyInternal(osGetenv("INTERNAL_HASH_KEY")).
		SetHashKeyService(osGetenv("HASH_KEY"))

	return &Configs{
		appConfig: *appConfig,
		dbConfig:  *dbConfig,
		logConfig: *logConfig,
		jwtConfig: *jwtConf,
	}
}

func getConnPoolConf() *configtype.DBConnPoolConf {
	connPool := configtype.NewDBConnPoolConf()
	dBMaxOpenConn, err := strconv.Atoi(osGetenv("MAX_OPEN_CONNECTION"))
	if err == nil {
		connPool.SetMaxOpenConn(dBMaxOpenConn)
	}

	dBMaxIdleConn, err := strconv.Atoi(osGetenv("MAX_IDDLE_CONNECTION"))
	if err == nil {
		connPool.SetMaxIddleConn(dBMaxIdleConn)
	}

	dBMaxIdleTimeConn, err := strconv.Atoi(osGetenv("DB_MAX_IDLE_TIME_CONN_MINUTES"))
	if err == nil {
		connPool.SetMaxIddleTimeConn(dBMaxIdleTimeConn)
	}

	dBMaxLifeTimeConn, err := strconv.Atoi(osGetenv("DB_MAX_LIFE_TIME_CONN_MINUTES"))
	if err == nil {
		connPool.SetMaxLifeTimeConn(dBMaxLifeTimeConn)
	}
	return connPool
}
