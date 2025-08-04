package util

import (
	"os"
	"time"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func NewAsyncLogger() *zap.Logger {
	writer := zapcore.AddSync(os.Stdout)

	bufferedWriter := &zapcore.BufferedWriteSyncer{
		WS:            writer,
		Size:          256 * 1024,
		FlushInterval: 500 * time.Millisecond,
	}

	encoderConfig := zap.NewProductionEncoderConfig()
	encoderConfig.TimeKey = "time"
	encoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	encoderConfig.LevelKey = "level"
	encoderConfig.MessageKey = "msg"

	core := zapcore.NewCore(
		zapcore.NewJSONEncoder(encoderConfig),
		bufferedWriter,
		zap.InfoLevel,
	)

	logger := zap.New(core)
	return logger
}
