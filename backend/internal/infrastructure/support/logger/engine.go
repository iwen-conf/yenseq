package logger

import "go.uber.org/zap"

type Engine interface {
	Logger() *zap.Logger
	Sugar() *zap.SugaredLogger
	Sync() error
}
