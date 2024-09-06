package main

import "blabber/app"

// @title blabber
// @version 0.0.1
// @description blabber Backend (in GoLang)
// @contact.name blabber
// @license.name MIT
// @host https://5drz7jg9-5050.inc1.devtunnels.ms/
// @BasePath /
func main() {
	err := app.SetupAndRunApp()
	if err != nil {
		panic(err)
	}
}

//reverse cycle is not allowed here!
// main->app->controller->dataAccess
