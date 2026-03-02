package configtype

import (
	"strconv"
)

type LogConfig struct {
	maxAge       string
	rotationTime string
	path         string
}

func NewLogConfig() *LogConfig {
	return &LogConfig{
		maxAge:       "7",
		rotationTime: "1",
		path:         "app/logs/trx_service.log",
	}
}

func (c *LogConfig) SetMaxAge(val string) *LogConfig {
	c.maxAge = val
	return c
}

func (c *LogConfig) MaxAge() string {
	return c.maxAge
}

func (c *LogConfig) MaxAgeInt() int {
	res, err := strconv.Atoi(c.maxAge)
	if err != nil {
		return res
	}

	return res
}

func (c *LogConfig) SetRotationTime(val string) *LogConfig {
	c.rotationTime = val
	return c
}

func (c *LogConfig) RotationTime() string {
	return c.rotationTime
}

func (c *LogConfig) RotationTimeInt() int {
	res, err := strconv.Atoi(c.rotationTime)
	if err != nil {
		return res
	}

	return res
}

func (c *LogConfig) SetPath(val string) *LogConfig {
	c.path = val
	return c
}

func (c *LogConfig) Path() string {
	return c.path
}
