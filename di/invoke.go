package di

import (
	"kama-chat-server/internal/https_server"
)

func FxHook(app *https_server.App) {
	app.Run()
}
