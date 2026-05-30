// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package domain

import "github.com/ymhhh/ddd-onion-sample/core"

// UserRepository 用户方法
type UserRepository interface {
	GetUsers() ([]core.User, error)
	GetUserByID(id string) (*core.User, error)
}
