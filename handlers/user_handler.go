// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package handlers

import (
	"context"
	"fmt"

	"github.com/ymhhh/ddd-onion-sample/domain"
)

// UserHandler 用户处理对象
type UserHandler struct {
	UserRepository domain.UserRepository
}

// NewUserHandler creates a UserHandler with the given repository.
func NewUserHandler(repo domain.UserRepository) (*UserHandler, error) {
	if repo == nil {
		return nil, fmt.Errorf("user repository is required")
	}
	return &UserHandler{UserRepository: repo}, nil
}

// GetUserInfo 获取用户信息
func (p *UserHandler) GetUserInfo(ctx context.Context) (interface{}, error) {
	id, err := UserIDFromContext(ctx)
	if err != nil {
		return nil, err
	}
	user, err := p.UserRepository.GetUserByID(id)
	if err != nil {
		return nil, err
	}
	return user, nil
}
