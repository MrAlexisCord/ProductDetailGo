package contracts

import "context"

// Request is the base interface for all requests (Commands and Queries)
// TResponse represents the expected response type
type Request[TResponse any] interface {
	GetRequestName() string
	Validate() error
}

// Command represents a request that modifies state
type Command[TResponse any] interface {
	Request[TResponse]
}

// Query represents a request that reads state
type Query[TResponse any] interface {
	Request[TResponse]
}

// RequestHandler handles any type of request
type RequestHandler[TRequest Request[TResponse], TResponse any] interface {
	Handle(ctx context.Context, request TRequest) (TResponse, error)
}

// CommandHandler specifically handles commands
type CommandHandler[TCommand Command[TResponse], TResponse any] interface {
	RequestHandler[TCommand, TResponse]
}

// QueryHandler specifically handles queries
type QueryHandler[TQuery Query[TResponse], TResponse any] interface {
	RequestHandler[TQuery, TResponse]
}

// Mediator interface for sending requests through the pipeline
type Mediator interface {
	Send(ctx context.Context, request any) (any, error)
}

// Send is a strongly-typed helper function for sending requests through the mediator
func Send[TRequest Request[TResponse], TResponse any](mediator Mediator, ctx context.Context, request TRequest) (TResponse, error) {
	result, err := mediator.Send(ctx, request)
	if err != nil {
		var zero TResponse
		return zero, err
	}
	
	if typedResult, ok := result.(TResponse); ok {
		return typedResult, nil
	}
	
	var zero TResponse
	return zero, nil
}

// Logger interface for application logging
type Logger interface {
	Debug(msg string, args ...any)
	Info(msg string, args ...any)
	Warn(msg string, args ...any)
	Error(msg string, args ...any)
}