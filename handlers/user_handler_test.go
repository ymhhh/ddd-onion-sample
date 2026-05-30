// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package handlers

import (
	"context"
	"errors"
	"testing"

	"github.com/ymhhh/ddd-onion-sample/core"
	"github.com/ymhhh/ddd-onion-sample/domain"
)

func TestNewUserHandler_NilRepo(t *testing.T) {
	_, err := NewUserHandler(nil)
	if err == nil {
		t.Fatal("expected error for nil repository")
	}
}

func TestUserHandler_GetUserInfo(t *testing.T) {
	repo := domain.NewUserMockRepo()
	handler, err := NewUserHandler(repo)
	if err != nil {
		t.Fatalf("NewUserHandler: %v", err)
	}

	ctx := WithUserID(context.Background(), "1")
	resp, err := handler.GetUserInfo(ctx)
	if err != nil {
		t.Fatalf("GetUserInfo: %v", err)
	}
	user, ok := resp.(*core.User)
	if !ok {
		t.Fatalf("expected *core.User, got %T", resp)
	}
	if user.ID != "1" || user.Name != "John" {
		t.Fatalf("unexpected user: %+v", user)
	}
}

func TestUserHandler_GetUserInfo_MissingID(t *testing.T) {
	repo := domain.NewUserMockRepo()
	handler, err := NewUserHandler(repo)
	if err != nil {
		t.Fatalf("NewUserHandler: %v", err)
	}

	_, err = handler.GetUserInfo(context.Background())
	if err == nil {
		t.Fatal("expected error for missing user id in context")
	}
}

func TestUserHandler_GetUserInfo_NotFound(t *testing.T) {
	repo := domain.NewUserMockRepo()
	handler, err := NewUserHandler(repo)
	if err != nil {
		t.Fatalf("NewUserHandler: %v", err)
	}

	ctx := WithUserID(context.Background(), "missing")
	_, err = handler.GetUserInfo(ctx)
	if !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("expected ErrUserNotFound, got: %v", err)
	}
}
