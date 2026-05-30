// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package handlers

import "context"

// HFunc 处理方法
type HFunc func(ctx context.Context) (resp interface{}, err error)
