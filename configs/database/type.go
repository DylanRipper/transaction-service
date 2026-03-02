package database

import (
	"database/sql"
	"transaction-service/configs/config"

	"gorm.io/gorm"
)

type ConnDB struct {
	conf config.Configs
	gorm *gorm.DB
	sql  *sql.DB
}

func (c *ConnDB) SetGorm(val *gorm.DB) {
	c.gorm = val
}

func (c *ConnDB) Gorm() *gorm.DB {
	return c.gorm
}

func (c *ConnDB) SetSQL(val *sql.DB) {
	c.sql = val
}

func (c *ConnDB) SQL() *sql.DB {
	return c.sql
}
