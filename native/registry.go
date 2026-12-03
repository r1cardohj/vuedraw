package native

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
)

type Handler func(context.Context, json.RawMessage) (json.RawMessage, error)

// StringHandler adapts a JSON string command to a Handler.
func StringHandler(handler func(string) (string, error)) Handler {
	return func(ctx context.Context, payload json.RawMessage) (json.RawMessage, error) {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		result, err := handler(string(payload))
		return json.RawMessage(result), err
	}
}

type Registry struct {
	mu       sync.RWMutex
	commands map[string]Handler
}

func NewRegistry() *Registry {
	return &Registry{commands: make(map[string]Handler)}
}

func (r *Registry) Register(name string, handler Handler) error {
	if name == "" {
		return fmt.Errorf("native command name is required")
	}
	if handler == nil {
		return fmt.Errorf("native command %q has no handler", name)
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, exists := r.commands[name]; exists {
		return fmt.Errorf("native command %q is already registered", name)
	}
	r.commands[name] = handler
	return nil
}

func (r *Registry) MustRegister(name string, handler Handler) {
	if err := r.Register(name, handler); err != nil {
		panic(err)
	}
}

func (r *Registry) Merge(other *Registry) error {
	other.mu.RLock()
	commands := make(map[string]Handler, len(other.commands))
	for name, handler := range other.commands {
		commands[name] = handler
	}
	other.mu.RUnlock()
	for name, handler := range commands {
		if err := r.Register(name, handler); err != nil {
			return err
		}
	}
	return nil
}

func (r *Registry) Invoke(ctx context.Context, name string, payload json.RawMessage) (json.RawMessage, error) {
	r.mu.RLock()
	handler := r.commands[name]
	r.mu.RUnlock()
	if handler == nil {
		return nil, fmt.Errorf("unknown native method %q", name)
	}
	result, err := handler(ctx, payload)
	if result == nil && err == nil {
		return json.RawMessage("null"), nil
	}
	return result, err
}

var Default = NewRegistry()

func Register(name string, handler Handler) {
	Default.MustRegister(name, handler)
}
