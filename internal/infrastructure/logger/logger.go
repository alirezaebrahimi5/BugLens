package logger

import (
	"BugLens/internal/pkg/config"
	"fmt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"os"
	"strings"
)

func logLevelFromStr(levelStr string) (zapcore.Level, bool) {
	levelStr = strings.ToLower(levelStr)
	switch levelStr {
	case "error":
		return zap.ErrorLevel, true
	case "warn":
		return zap.WarnLevel, true
	case "info":
		return zap.InfoLevel, true
	case "debug":
		return zap.DebugLevel, true
	}
	return 0, false
}

func NewLogger(prod bool, config config.LoggerConfig) (*zap.Logger, error) {
	// Log Level
	lvl, isValid := logLevelFromStr(config.Level)
	if !isValid {
		return nil, fmt.Errorf("invalid log level: %s", config.Level)
	}

	// atomic log level
	atomicLevel := zap.NewAtomicLevelAt(lvl)

	// Encoder
	var encoder zapcore.Encoder
	if !prod {
		encoder = zapcore.NewConsoleEncoder(zap.NewDevelopmentEncoderConfig())
	} else {
		encoder = zapcore.NewJSONEncoder(zap.NewProductionEncoderConfig())
	}

	// Writer TODO: add file or syslog logger
	//var writer zapcore.WriteSyncer
	//if !prod {
	//	writer = zapcore.AddSync(os.Stdout)
	//} else {
	//	writer = zapcore.
	//}

	writer := zapcore.AddSync(os.Stdout)

	// zap Core Building
	core := zapcore.NewCore(encoder, writer, atomicLevel)
	
	return zap.New(core), nil
}
