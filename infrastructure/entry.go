// GNU GPL v3 License
// Copyright (c) 2017 github.com:ymhhh

package infrastructure

var app *App

// MainEntry 主入口函数
func MainEntry() error {
	var err error
	app, err = NewApp(Config{})
	return err
}

// AppInstance returns the initialized application.
func AppInstance() *App {
	return app
}
