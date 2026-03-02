package main

import (
	"fmt"

	"kama-chat-server/internal/config"
)

func main() {
	conf := config.GetConfig()
	fmt.Printf("%s listening on %s:%d\n", conf.MainConfig.AppName, conf.MainConfig.Host, conf.MainConfig.Port)
}
