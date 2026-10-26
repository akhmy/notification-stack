package usecase

import (
	"context"
	"errors"
	"reflect"
)

type Logger interface {
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}

type contextKey int

const loggerKey contextKey = iota

func ContextWithLogger(ctx context.Context, logger Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

var ErrNoLogger = errors.New("no logger in context")

type UnexpectedLoggerTypeError struct {
	Type string
}

func (e *UnexpectedLoggerTypeError) Error() string {
	return "unexpected logger type: " + e.Type
}

func ContextLogger(ctx context.Context) (Logger, error) {
	value := ctx.Value(loggerKey)
	if value == nil {
		return nil, ErrNoLogger
	}

	logger, ok := value.(Logger)
	if !ok {
		return nil, &UnexpectedLoggerTypeError{Type: reflect.TypeOf(value).String()}
	}

	return logger, nil
}
