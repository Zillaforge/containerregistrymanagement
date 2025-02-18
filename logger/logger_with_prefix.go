package logger

import (
	"os"
	"path/filepath"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gopkg.in/natefinch/lumberjack.v2"
	"pegasus-cloud.com/aes/toolkits/mviper"
)

func InitLoggerWithPrefix(prefix, fileName string) {
	mode := zap.LevelEnablerFunc(func(lvl zapcore.Level) bool {
		switch mviper.GetString(prefix + "." + "mode") {
		case "debug":
			return lvl >= zapcore.DebugLevel
		case "info":
			return lvl >= zapcore.InfoLevel
		default:
			return lvl >= zapcore.ErrorLevel
		}
	})

	hook := &lumberjack.Logger{
		Filename:   filepath.Join(mviper.GetString(prefix+"."+"path"), fileName),
		MaxSize:    mviper.GetInt(prefix + "." + "max_size"),
		MaxBackups: mviper.GetInt(prefix + "." + "max_backups"),
		MaxAge:     mviper.GetInt(prefix + "." + "max_age"),
		Compress:   mviper.GetBool(prefix + "." + "compress"),
	}

	fileWriter := zapcore.AddSync(hook)
	consoleDebugging := zapcore.Lock(os.Stdout)
	consoleEncoder := zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())

	consoleCore := zapcore.NewCore(consoleEncoder, consoleDebugging, mode)
	loggerCore := zapcore.NewCore(consoleEncoder, fileWriter, mode)

	core := zapcore.NewTee(loggerCore)

	if mviper.GetBool(prefix + "." + "show_in_console") {
		core = zapcore.NewTee(consoleCore, loggerCore)
	}

	logger := zap.New(core, zap.AddCaller(), zap.Development())
	defer logger.Sync()
	zap.ReplaceGlobals(logger)
}
