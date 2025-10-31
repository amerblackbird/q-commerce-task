package logger

import (
	"os"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Logger is a simple logger interface
// This interface is ports adapter implements the using zap.Logger
type Logger interface {
	Info(msg string, fields ...interface{})
	Error(msg string, fields ...interface{})
	Debug(msg string, fields ...interface{})
	Warn(msg string, fields ...interface{})
}

// LogService implements ports adapter using zap.Logger
type LogService struct {
	logger *zap.Logger
}

// NewLogService creates a new zap logger adapter
func NewSimpleLogger(logger *zap.Logger) Logger {
	return &LogService{
		logger: logger,
	}
}

// NewProductionZapLogger creates a production zap logger
func NewProductionZapLogger() (Logger, error) {
	encoderCfg := zap.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "timestamp"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder

	config := zap.Config{
		Level:             zap.NewAtomicLevelAt(zap.InfoLevel),
		Development:       false,
		DisableCaller:     true,
		DisableStacktrace: false,
		Sampling:          nil,
		Encoding:          "json",
		EncoderConfig:     encoderCfg,
		OutputPaths: []string{
			"stderr",
		},
		ErrorOutputPaths: []string{
			"stderr",
		},
		InitialFields: map[string]interface{}{
			"pid":     os.Getpid(),
			"service": "inventory-service",
		},
	}

	zapLogger := zap.Must(config.Build())
	return &LogService{
		logger: zapLogger,
	}, nil
}

// NewDevelopmentZapLogger creates a development zap logger
func NewDevelopmentZapLogger() (Logger, error) {
	zapLogger, err := zap.NewDevelopment()
	if err != nil {
		return nil, err
	}
	return &LogService{
		logger: zapLogger,
	}, nil
}

// Info logs an info message using zap
func (l *LogService) Info(msg string, fields ...interface{}) {
	if len(fields) > 0 {
		l.logger.Sugar().Infow(msg, fields...)
	} else {
		l.logger.Info(msg)
	}
}

// Error logs an error message using zap
func (l *LogService) Error(msg string, fields ...interface{}) {
	if len(fields) > 0 {
		l.logger.Sugar().Errorw(msg, fields...)
	} else {
		l.logger.Error(msg)
	}
}

// Debug logs a debug message using zap
func (l *LogService) Debug(msg string, fields ...interface{}) {
	if len(fields) > 0 {
		l.logger.Sugar().Debugw(msg, fields...)
	} else {
		l.logger.Debug(msg)
	}
}

// Warn logs a warning message using zap
func (l *LogService) Warn(msg string, fields ...interface{}) {
	if len(fields) > 0 {
		l.logger.Sugar().Warnw(msg, fields...)
	} else {
		l.logger.Warn(msg)
	}
}

// GetLogService returns the underlying zap.Logger (useful for components that need *zap.Logger directly)
func (l *LogService) GetLogService() *zap.Logger {
	return l.logger
}

// AsZapLogger tries to cast Logger to ZapLogger to access underlying zap.Logger
func AsLogger(logger Logger) (*zap.Logger, bool) {
	if zapLogger, ok := logger.(*LogService); ok {
		return zapLogger.GetLogService(), true
	}
	return nil, false
}
