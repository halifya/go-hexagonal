package logs

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

var Log *zap.Logger

func init() {
	config := zap.NewProductionConfig()
	config.EncoderConfig.TimeKey = "timestamp"
	config.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	config.EncoderConfig.StacktraceKey = ""
	var err error
	Log, err = config.Build(zap.AddCallerSkip(1))
	if err != nil {
		panic(err)
	}
}

func Info(msg string, fields ...zap.Field) {
	Log.Info(msg, fields...)
}

func Error(msg interface{}, fields ...zap.Field) {
	switch message := msg.(type) {
	case error:
		Log.Error(message.Error(), fields...)
	case string:
		Log.Error(message, fields...)
	}
}

func Debug(msg string, fields ...zap.Field) {
	Log.Debug(msg, fields...)
}
