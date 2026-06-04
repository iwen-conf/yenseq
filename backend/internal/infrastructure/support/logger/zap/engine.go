package zap

import (
	"os"
	"strings"

	loggerinfra "cloudpsi-backend/internal/infrastructure/support/logger"
	zaplib "go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

type Config struct {
	Level    string
	Encoding string
	Output   string
}

type Engine struct {
	logger *zaplib.Logger
	sugar  *zaplib.SugaredLogger
}

func NewEngine(cfg Config) (loggerinfra.Engine, error) {
	level := zapcore.InfoLevel
	if err := level.UnmarshalText([]byte(strings.TrimSpace(cfg.Level))); err != nil {
		level = zapcore.InfoLevel
	}

	encoding := strings.ToLower(strings.TrimSpace(cfg.Encoding))
	if encoding != "json" && encoding != "console" {
		encoding = "console"
	}

	encoderCfg := zaplib.NewProductionEncoderConfig()
	encoderCfg.TimeKey = "ts"
	encoderCfg.EncodeTime = zapcore.ISO8601TimeEncoder

	var encoder zapcore.Encoder
	if encoding == "json" {
		encoder = zapcore.NewJSONEncoder(encoderCfg)
	} else {
		encoder = zapcore.NewConsoleEncoder(encoderCfg)
	}

	output := strings.TrimSpace(cfg.Output)
	if output == "" {
		output = "stdout"
	}

	writeSyncer := zapcore.AddSync(os.Stdout)
	if output == "stderr" {
		writeSyncer = zapcore.AddSync(os.Stderr)
	} else if output != "stdout" {
		file, err := os.OpenFile(output, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644)
		if err != nil {
			return nil, err
		}
		writeSyncer = zapcore.AddSync(file)
	}

	core := zapcore.NewCore(encoder, writeSyncer, level)
	logger := zaplib.New(core, zaplib.AddCaller(), zaplib.AddCallerSkip(1))
	return &Engine{
		logger: logger,
		sugar:  logger.Sugar(),
	}, nil
}

func (e *Engine) Logger() *zaplib.Logger {
	return e.logger
}

func (e *Engine) Sugar() *zaplib.SugaredLogger {
	return e.sugar
}

func (e *Engine) Sync() error {
	return e.logger.Sync()
}
