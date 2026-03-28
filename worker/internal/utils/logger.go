package utils

import (
	"go.uber.org/zap"
)

type Logger struct {
	z *zap.Logger
}

func NewLogger(env string) (*Logger, error) {
	var zl *zap.Logger
	var err error

	if env == "production" {
		zl, err = zap.NewProduction()
	} else {
		zl, err = zap.NewDevelopment()
	}

	if err != nil {
		return nil, err
	}

	return &Logger{z: zl}, nil
}
