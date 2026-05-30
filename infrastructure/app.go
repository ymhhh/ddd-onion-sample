// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package infrastructure

import (
	"github.com/ymhhh/ddd-onion-sample/domain"
	"github.com/ymhhh/ddd-onion-sample/handlers"
)

// Config holds application configuration.
type Config struct{}

// App is the composition root for the sample application.
type App struct {
	UserHandler *handlers.UserHandler
	routes      map[string]handlers.HFunc
}

// NewApp wires repositories and handlers.
func NewApp(_ Config) (*App, error) {
	repo := domain.NewUserMockRepo()
	if err := repo.Init(nil); err != nil {
		return nil, err
	}

	h, err := handlers.NewUserHandler(repo)
	if err != nil {
		return nil, err
	}

	routes := map[string]handlers.HFunc{
		"user/get": h.GetUserInfo,
	}
	return &App{UserHandler: h, routes: routes}, nil
}

// Route returns a handler function for the given route key.
func (a *App) Route(key string) (handlers.HFunc, bool) {
	fn, ok := a.routes[key]
	return fn, ok
}
