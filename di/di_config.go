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
		fx.Annotate(v1.NewMessageController, fx.As(new(v1.MessageControllerInterface))),
		fx.Annotate(v1.NewGroupInfoController, fx.As(new(v1.GroupInfoControllerInterface))),
		fx.Annotate(v1.NewSessionController, fx.As(new(v1.SessionControllerInterface))),
		fx.Annotate(v1.NewContactController, fx.As(new(v1.ContactControllerInterface))),
	),
)

var ServiceModule = fx.Module("ServiceModule",
	fx.Provide(
		fx.Annotate(gorm.NewUserInfoService, fx.As(new(gorm.UserInfoServiceInterface))),
		fx.Annotate(gorm.NewMessageService, fx.As(new(gorm.MessageServiceInterface))),
		fx.Annotate(gorm.NewGroupInfoService, fx.As(new(gorm.GroupInfoServiceInterface))),
		fx.Annotate(gorm.NewSessionService, fx.As(new(gorm.SessionServiceInterface))),
		fx.Annotate(gorm.NewContactService, fx.As(new(gorm.ContactServiceInterface))),
	),
)

var DaoModule = fx.Module("DaoModule",
	fx.Provide(
		dao.NewGormDB,
		dao.NewRedisClient,
		fx.Annotate(dao.NewUserInfoDao, fx.As(new(dao.UserInfoDaoInterface))),
		fx.Annotate(dao.NewMessageDao, fx.As(new(dao.MessageDaoInterface))),
		kafka.NewKafkaService,
		fx.Annotate(dao.NewGroupInfoDao, fx.As(new(dao.GroupInfoDaoInterface))),
		fx.Annotate(dao.NewSessionDao, fx.As(new(dao.SessionDaoInterface))),
		fx.Annotate(dao.NewContactDao, fx.As(new(dao.ContactDaoInterface))),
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
