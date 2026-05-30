// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package domain

// BaseRepository 初始化基础类
type BaseRepository interface {
	Init(map[string]interface{}) error
}
