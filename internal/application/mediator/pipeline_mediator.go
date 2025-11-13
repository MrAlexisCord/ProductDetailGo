package mediator

import (
	"context"
	"fmt"
	"reflect"
	"sort"

	"project/internal/application/behaviors"
	"project/internal/application/contracts"
)

// PipelineMediator implements the Mediator pattern with pipeline behaviors
// This is the Go equivalent of MediatR from .NET
type PipelineMediator struct {
	handlerRegistry map[reflect.Type]interface{}
	behaviors       []behaviors.PipelineBehavior
	logger          contracts.Logger
}

// NewPipelineMediator creates a new pipeline mediator
func NewPipelineMediator(logger contracts.Logger) *PipelineMediator {
	return &PipelineMediator{
		handlerRegistry: make(map[reflect.Type]interface{}),
		behaviors:       make([]behaviors.PipelineBehavior, 0),
		logger:          logger,
	}
}

// RegisterHandler registers a handler for a specific request type
func (pm *PipelineMediator) RegisterHandler(requestType reflect.Type, handler interface{}) {
	pm.handlerRegistry[requestType] = handler
	pm.logger.Debug("Handler registered", "requestType", requestType.String(), "handlerType", reflect.TypeOf(handler).String())
}

// RegisterBehavior adds a pipeline behavior to the mediator
func (pm *PipelineMediator) RegisterBehavior(behavior behaviors.PipelineBehavior) {
	pm.behaviors = append(pm.behaviors, behavior)
	// Sort behaviors by order
	sort.Slice(pm.behaviors, func(i, j int) bool {
		return pm.behaviors[i].GetOrder() < pm.behaviors[j].GetOrder()
	})
	pm.logger.Debug("Behavior registered", "behaviorType", reflect.TypeOf(behavior).String(), "order", behavior.GetOrder())
}

// Send processes a request through the pipeline and returns the response
func (pm *PipelineMediator) Send(ctx context.Context, request any) (any, error) {
	requestType := reflect.TypeOf(request)
	
	pm.logger.Debug("Processing request", "requestType", requestType.String())
	
	// Find handler for the request type
	handler, exists := pm.handlerRegistry[requestType]
	if !exists {
		err := fmt.Errorf("no handler registered for request type: %s", requestType.String())
		pm.logger.Error("Handler not found", "requestType", requestType.String())
		return nil, err
	}

	// Build the pipeline with all behaviors
	pipeline := pm.buildPipeline(handler)
	
	// Execute the pipeline
	return pipeline(ctx, request)
}

// buildPipeline constructs the pipeline with all behaviors in reverse order
func (pm *PipelineMediator) buildPipeline(finalHandler interface{}) func(context.Context, any) (any, error) {
	// Start with the final handler
	next := func(ctx context.Context, req any) (any, error) {
		return pm.invokeHandler(ctx, finalHandler, req)
	}

	// Apply behaviors in reverse order (so they execute in the correct order)
	for i := len(pm.behaviors) - 1; i >= 0; i-- {
		behavior := pm.behaviors[i]
		currentNext := next
		next = func(ctx context.Context, req any) (any, error) {
			return behavior.Handle(ctx, req, currentNext)
		}
	}

	return next
}

// invokeHandler uses reflection to call the appropriate handler method
func (pm *PipelineMediator) invokeHandler(ctx context.Context, handler interface{}, request any) (any, error) {
	handlerValue := reflect.ValueOf(handler)
	handlerType := reflect.TypeOf(handler)

	// Find the Handle method
	handleMethod, exists := handlerType.MethodByName("Handle")
	if !exists {
		return nil, fmt.Errorf("handler does not have a Handle method: %s", handlerType.String())
	}

	// Prepare arguments for the Handle method
	args := []reflect.Value{
		handlerValue,                   // receiver
		reflect.ValueOf(ctx),           // context
		reflect.ValueOf(request),       // request
	}

	// Invoke the Handle method
	results := handleMethod.Func.Call(args)

	// Handle method should return (response, error)
	if len(results) != 2 {
		return nil, fmt.Errorf("handler Handle method should return (response, error), got %d return values", len(results))
	}

	// Extract response and error
	response := results[0].Interface()
	
	var err error
	if !results[1].IsNil() {
		err = results[1].Interface().(error)
	}

	return response, err
}

// Type-safe registration helper functions

// RegisterQueryHandler registers a query handler with type safety
func RegisterQueryHandler[TQuery contracts.Query[TResponse], TResponse any](
	mediator *PipelineMediator,
	handler contracts.QueryHandler[TQuery, TResponse],
) {
	var query TQuery
	requestType := reflect.TypeOf(query)
	// Handle pointer types
	if requestType.Kind() == reflect.Ptr {
		requestType = requestType.Elem()
		requestType = reflect.PtrTo(requestType)
	}
	mediator.RegisterHandler(requestType, handler)
}

// RegisterCommandHandler registers a command handler with type safety
func RegisterCommandHandler[TCommand contracts.Command[TResponse], TResponse any](
	mediator *PipelineMediator,
	handler contracts.CommandHandler[TCommand, TResponse],
) {
	var command TCommand
	requestType := reflect.TypeOf(command)
	// Handle pointer types
	if requestType.Kind() == reflect.Ptr {
		requestType = requestType.Elem()
		requestType = reflect.PtrTo(requestType)
	}
	mediator.RegisterHandler(requestType, handler)
}

// Type-safe sending helper functions

// SendQuery sends a query through the pipeline with type safety
func SendQuery[TResponse any](
	mediator contracts.Mediator,
	ctx context.Context,
	query contracts.Query[TResponse],
) (TResponse, error) {
	result, err := mediator.Send(ctx, query)
	if err != nil {
		var zero TResponse
		return zero, err
	}
	
	response, ok := result.(TResponse)
	if !ok {
		var zero TResponse
		return zero, fmt.Errorf("unexpected response type: expected %T, got %T", zero, result)
	}
	
	return response, nil
}

// SendCommand sends a command through the pipeline with type safety
func SendCommand[TResponse any](
	mediator contracts.Mediator,
	ctx context.Context,
	command contracts.Command[TResponse],
) (TResponse, error) {
	result, err := mediator.Send(ctx, command)
	if err != nil {
		var zero TResponse
		return zero, err
	}
	
	response, ok := result.(TResponse)
	if !ok {
		var zero TResponse
		return zero, fmt.Errorf("unexpected response type: expected %T, got %T", zero, result)
	}
	
	return response, nil
}