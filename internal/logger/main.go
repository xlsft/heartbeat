package logger

import (
	"go.uber.org/zap"
)

var log *zap.Logger

func Init() {
	var err error
	log, err = zap.NewProduction() // или NewDevelopment()
	if err != nil {
		panic(err)
	}
}

func Logger() *zap.Logger {
	return log
}

func Debug(msg string, fields ...zap.Field)  { log.Debug(msg, fields...) }
func Info(msg string, fields ...zap.Field)   { log.Info(msg, fields...) }
func Warn(msg string, fields ...zap.Field)   { log.Warn(msg, fields...) }
func Error(msg string, fields ...zap.Field)  { log.Error(msg, fields...) }
func DPanic(msg string, fields ...zap.Field) { log.DPanic(msg, fields...) }
func Panic(msg string, fields ...zap.Field)  { log.Panic(msg, fields...) }
func Fatal(msg string, fields ...zap.Field)  { log.Fatal(msg, fields...) }
