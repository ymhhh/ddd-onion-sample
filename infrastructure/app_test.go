// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package infrastructure

import (
	"context"
	"testing"

	"github.com/ymhhh/ddd-onion-sample/handlers"
)

func TestNewApp(t *testing.T) {
	app, err := NewApp(Config{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	if app.UserHandler == nil {
		t.Fatal("expected UserHandler to be wired")
	}
}

func TestApp_Route(t *testing.T) {
	app, err := NewApp(Config{})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}

	fn, ok := app.Route("user/get")
	if !ok {
		t.Fatal("expected user/get route")
	}

	ctx := handlers.WithUserID(context.Background(), "1")
	resp, err := fn(ctx)
	if err != nil {
		t.Fatalf("route handler: %v", err)
	}
	if resp == nil {
		t.Fatal("expected non-nil response")
	}
}
