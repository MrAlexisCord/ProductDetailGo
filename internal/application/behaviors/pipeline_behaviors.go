package behaviors

import (
	"context"
	"fmt"
	"reflect"
	"runtime"

	"project/internal/application/contracts"
)

// PipelineBehavior represents a behavior that can be applied to any request in the pipeline
// This is the Go equivalent of IPipelineBehavior<TRequest, TResponse> from MediatR
type PipelineBehavior interface {
	Handle(ctx context.Context, request any, next func(context.Context, any) (any, error)) (any, error)
	GetOrder() int
}

// ValidationBehavior handles request validation before processing
// Equivalent to ValidationBehaviour<TRequest, TResponse> from .NET
type ValidationBehavior struct {
	logger contracts.Logger
	order  int
}

// NewValidationBehavior creates a new validation behavior
func NewValidationBehavior(logger contracts.Logger) *ValidationBehavior {
	return &ValidationBehavior{
		logger: logger,
		order:  1, // Execute validation first
	}
}

func (v *ValidationBehavior) GetOrder() int {
	return v.order
}

func (v *ValidationBehavior) Handle(
	ctx context.Context,
	request any,
	next func(context.Context, any) (any, error),
) (any, error) {
	requestName := v.getRequestName(request)
	v.logger.Debug("Starting validation", "request", requestName)

	// Check if request implements validation method
	if validator, ok := request.(interface{ Validate() error }); ok {
		if err := validator.Validate(); err != nil {
			v.logger.Warn("Validation failed", "request", requestName, "error", err)
			return nil, fmt.Errorf("validation failed: %w", err)
		}
	}

	v.logger.Debug("Validation successful", "request", requestName)
	return next(ctx, request)
}

// UnhandledExceptionBehavior handles unhandled exceptions and logging
// Equivalent to UnhandledExceptionBehaviour<TRequest, TResponse> from .NET
type UnhandledExceptionBehavior struct {
	logger contracts.Logger
	order  int
}

// NewUnhandledExceptionBehavior creates a new exception handling behavior
func NewUnhandledExceptionBehavior(logger contracts.Logger) *UnhandledExceptionBehavior {
	return &UnhandledExceptionBehavior{
		logger: logger,
		order:  0, // Execute exception handling as outermost layer
	}
}

func (e *UnhandledExceptionBehavior) GetOrder() int {
	return e.order
}

func (e *UnhandledExceptionBehavior) Handle(
	ctx context.Context,
	request any,
	next func(context.Context, any) (any, error),
) (any, error) {
	requestName := e.getRequestName(request)

	// Handle panics (equivalent to unhandled exceptions in .NET)
	defer func() {
		if r := recover(); r != nil {
			stack := make([]byte, 4096)
			length := runtime.Stack(stack, false)
			e.logger.Error("Unhandled exception (panic) occurred",
				"request", requestName,
				"requestData", request,
				"panic", r,
				"stack", string(stack[:length]))
		}
	}()

	response, err := next(ctx, request)
	if err != nil {
		e.logger.Error("Request failed with error",
			"request", requestName,
			"requestData", request,
			"error", err)
	}

	return response, err
}

// LoggingBehavior logs request/response information for monitoring
type LoggingBehavior struct {
	logger contracts.Logger
	order  int
}

// NewLoggingBehavior creates a new logging behavior
func NewLoggingBehavior(logger contracts.Logger) *LoggingBehavior {
	return &LoggingBehavior{
		logger: logger,
		order:  2, // Execute after validation
	}
}

func (l *LoggingBehavior) GetOrder() int {
	return l.order
}

func (l *LoggingBehavior) Handle(
	ctx context.Context,
	request any,
	next func(context.Context, any) (any, error),
) (any, error) {
	requestName := l.getRequestName(request)
	l.logger.Info("Processing request", "request", requestName)

	response, err := next(ctx, request)

	if err != nil {
		l.logger.Warn("Request completed with error", "request", requestName, "error", err)
	} else {
		l.logger.Info("Request completed successfully", "request", requestName)
	}

	return response, err
}

// Helper method to get request name
func (v *ValidationBehavior) getRequestName(request any) string {
	if req, ok := request.(interface{ GetRequestName() string }); ok {
		return req.GetRequestName()
	}
	return reflect.TypeOf(request).String()
}

func (e *UnhandledExceptionBehavior) getRequestName(request any) string {
	if req, ok := request.(interface{ GetRequestName() string }); ok {
		return req.GetRequestName()
	}
	return reflect.TypeOf(request).String()
}

func (l *LoggingBehavior) getRequestName(request any) string {
	if req, ok := request.(interface{ GetRequestName() string }); ok {
		return req.GetRequestName()
	}
	return reflect.TypeOf(request).String()
}