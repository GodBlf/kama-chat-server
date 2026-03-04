package main

import (
	"fmt"
	"kama-chat-server/di"

	"kama-chat-server/internal/config"

	"go.uber.org/fx"
)

func main() {
	conf := config.GetConfig()
	app := fx.New(di.FxConfig)
	app.Run()
	fmt.Printf("%s listening on %s:%d\n", conf.MainConfig.AppName, conf.MainConfig.Host, conf.MainConfig.Port)
}
