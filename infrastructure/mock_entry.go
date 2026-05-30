// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package infrastructure

import (
	"context"
	"errors"
	"fmt"

	"github.com/ymhhh/ddd-onion-sample/domain"
	"github.com/ymhhh/ddd-onion-sample/handlers"
)

// MockEntryGetUser 测试获取用户
func MockEntryGetUser() {
	if app == nil {
		fmt.Println("app is not initialized")
		return
	}

	userHandler, ok := app.Route("user/get")
	if !ok {
		fmt.Println("not found handler: user/get")
		return
	}

	ctx := handlers.WithUserID(context.Background(), "1")
	resp, err := userHandler(ctx)
	if err != nil {
		fmt.Printf("get user id=1 failed: %v\n", err)
		return
	}
	fmt.Println(resp)

	ctx = handlers.WithUserID(context.Background(), "3")
	_, err = userHandler(ctx)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			fmt.Printf("expected not found: %v\n", err)
			return
		}
		fmt.Printf("get user id=3 failed: %v\n", err)
	}
}
