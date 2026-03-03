package main

import (
	"fmt"
	"kama-chat-server/di"

	"kama-chat-server/internal/config"

	"go.uber.org/fx"
)

func main() {
	conf := config.GetConfig()
	fxConfig := fx.Options(
		di.FxModule,
		fx.Invoke(di.FxHook),
	)
	app := fx.New(fxConfig)
	app.Run()
	fmt.Printf("%s listening on %s:%d\n", conf.MainConfig.AppName, conf.MainConfig.Host, conf.MainConfig.Port)
}
