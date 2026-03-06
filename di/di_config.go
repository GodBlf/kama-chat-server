package di

import (
	v1 "kama-chat-server/api/v1"
	"kama-chat-server/internal/dao"
	"kama-chat-server/internal/https_server"
	"kama-chat-server/internal/service/gorm"
	"kama-chat-server/internal/service/kafka"

	"go.uber.org/fx"
)

var ControllerModule = fx.Module("ControllerModule",
	fx.Provide(
		fx.Annotate(v1.NewUserInfoController, fx.As(new(v1.UserInfoControllerInterface))),
	),
)

var ServiceModule = fx.Module("ServiceModule",
	fx.Provide(
		fx.Annotate(gorm.NewUserInfoService, fx.As(new(gorm.UserInfoServiceInterface))),
	),
)

var DaoModule = fx.Module("DaoModule",
	fx.Provide(dao.NewGormDB,
		fx.Annotate(dao.NewUserInfoDao, fx.As(new(dao.UserInfoDaoInterface))),
		kafka.NewKafkaService,
	),
)

var HttpServerModule = fx.Module("HttpServerModule",
	fx.Provide(https_server.NewApp),
)

var FxModule = fx.Options(
	ControllerModule,
	ServiceModule,
	DaoModule,
	HttpServerModule,
)

func FxHook(app *https_server.App) {
	app.Run()
}

var FxConfig = fx.Options(
	FxModule,
	fx.Invoke(FxHook),
)
