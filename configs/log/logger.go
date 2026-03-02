package log

import (
	"time"
	configtype "transaction-service/configs/config/type"

	rotatelogs "github.com/lestrrat-go/file-rotatelogs"
	"github.com/rifflock/lfshook"
	"github.com/sirupsen/logrus"
)

func InitLogger(logConfig configtype.LogConfig) {

	writer, err := rotatelogs.New(
		"log/logs/log_xendit_service.log"+"%Y%m%d",
		rotatelogs.WithLinkName(logConfig.Path()),
		rotatelogs.WithMaxAge(time.Duration(logConfig.MaxAgeInt())*time.Hour),
		rotatelogs.WithRotationTime(time.Duration(logConfig.RotationTimeInt()*24)*time.Hour),
	)
	if err != nil {
		logrus.Error(err)
		panic(err)
	}

	customFormatter := &logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
		PrettyPrint:     true,
	}
	logrus.SetFormatter(customFormatter)
	logrus.SetReportCaller(true)
	logrus.AddHook(lfshook.NewHook(
		lfshook.WriterMap{
			logrus.InfoLevel:  writer,
			logrus.WarnLevel:  writer,
			logrus.ErrorLevel: writer,
			logrus.FatalLevel: writer,
		},
		customFormatter,
	))

}
