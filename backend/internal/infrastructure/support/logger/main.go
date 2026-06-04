package logger

import (
	"fmt"

	"go.uber.org/zap"
)

type Service struct {
	engine Engine
}

func NewService(engine Engine) (Contract, error) {
	if engine == nil {
		return nil, fmt.Errorf("logger service requires engine")
	}
	return &Service{engine: engine}, nil
}

func (s *Service) Logger() *zap.Logger {
	return s.engine.Logger()
}

func (s *Service) Sugar() *zap.SugaredLogger {
	return s.engine.Sugar()
}

func (s *Service) Sync() error {
	return s.engine.Sync()
}

func (s *Service) Debug(msg string, fields ...zap.Field) {
	s.engine.Logger().Debug(msg, fields...)
}

func (s *Service) Info(msg string, fields ...zap.Field) {
	s.engine.Logger().Info(msg, fields...)
}

func (s *Service) Warn(msg string, fields ...zap.Field) {
	s.engine.Logger().Warn(msg, fields...)
}

func (s *Service) Error(msg string, fields ...zap.Field) {
	s.engine.Logger().Error(msg, fields...)
}

func (s *Service) Debugf(template string, args ...interface{}) {
	s.engine.Sugar().Debugf(template, args...)
}

func (s *Service) Infof(template string, args ...interface{}) {
	s.engine.Sugar().Infof(template, args...)
}

func (s *Service) Warnf(template string, args ...interface{}) {
	s.engine.Sugar().Warnf(template, args...)
}

func (s *Service) Errorf(template string, args ...interface{}) {
	s.engine.Sugar().Errorf(template, args...)
}
