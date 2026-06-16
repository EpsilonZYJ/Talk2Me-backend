package main

import (
	"platform/core/internal/bootstrap"
	"platform/core/internal/config"
)

func main() {
	config.InitConfig()
	app, err := bootstrap.NewApp(config.Config)
	if err != nil {
		panic(err)
	}
	app.Start(config.Config)

}
