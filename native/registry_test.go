package native

import (
	"context"
	"encoding/json"
	"testing"
)

func TestRegistryInvoke(t *testing.T) {
	registry := NewRegistry()
	registry.MustRegister("example.echo", func(_ context.Context, payload json.RawMessage) (json.RawMessage, error) {
		return payload, nil
	})
	result, err := registry.Invoke(context.Background(), "example.echo", json.RawMessage(`{"value":1}`))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != `{"value":1}` {
		t.Fatalf("result = %s", result)
	}
}

func TestRegistryRejectsDuplicateAndUnknownCommands(t *testing.T) {
	registry := NewRegistry()
	handler := func(context.Context, json.RawMessage) (json.RawMessage, error) {
		return nil, nil
	}
	registry.MustRegister("example.command", handler)
	if err := registry.Register("example.command", handler); err == nil {
		t.Fatal("expected duplicate registration error")
	}
	if _, err := registry.Invoke(context.Background(), "missing", nil); err == nil {
		t.Fatal("expected unknown method error")
	}
}

func TestRegistryReturnsNullForEmptyResult(t *testing.T) {
	registry := NewRegistry()
	registry.MustRegister("example.empty", func(context.Context, json.RawMessage) (json.RawMessage, error) {
		return nil, nil
	})
	result, err := registry.Invoke(context.Background(), "example.empty", nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "null" {
		t.Fatalf("result = %s, want null", result)
	}
}
