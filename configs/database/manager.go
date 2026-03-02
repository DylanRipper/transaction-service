package database

import (
	"database/sql"
	"fmt"
	"log"
	"os"
	"time"
	"transaction-service/configs/config"

	"github.com/sirupsen/logrus"
	"gorm.io/driver/postgres"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func NewConnectionManager(
	conf config.Configs,
) *ConnDB {
	return &ConnDB{
		conf: conf,
	}
}

func (c *ConnDB) Connect() (*ConnDB, error) {

	var (
		dbConf   = c.conf.DBConfig()
		poolConf = dbConf.ConnPool()
	)

	gormConfig := &gorm.Config{
		Logger: gormlogger.New(
			log.New(os.Stdout, "\r\n", log.LstdFlags),
			gormlogger.Config{
				SlowThreshold:             200 * time.Millisecond,
				LogLevel:                  gormlogger.Info,
				IgnoreRecordNotFoundError: true,
				Colorful:                  true,
			},
		),
		TranslateError: true,
	}

	dsn := fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=disable search_path=public",
		dbConf.Host(),
		dbConf.Port(),
		dbConf.User(),
		dbConf.Pass(),
		dbConf.Name(),
	)

	pgx, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}

	pgx.SetMaxOpenConns(poolConf.MaxOpenConn())
	pgx.SetMaxIdleConns(poolConf.MaxIddleConn())
	pgx.SetConnMaxIdleTime(time.Duration(poolConf.MaxIddleTimeConn()) * time.Minute)
	pgx.SetConnMaxLifetime(time.Duration(poolConf.MaxLifeTimeConn()) * time.Minute)

	db, err := gorm.Open(postgres.New(postgres.Config{
		Conn:                 pgx,
		WithoutReturning:     false,
		PreferSimpleProtocol: true,
	}), gormConfig)

	if err != nil {
		return nil, err
	}

	c.SetGorm(db)
	c.SetSQL(pgx)

	return c, nil
}

func (c *ConnDB) Disconnect(logger *logrus.Logger) {
	err := c.SQL().Close()
	if err != nil {
		logger.Errorf("error closing sql database: %s", err)
	} else {
		logger.Printf("sql database successfuly closed.")
	}
}
