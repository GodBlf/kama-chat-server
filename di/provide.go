package di

import (
	"kama-chat-server/internal/service/gorm"

	"go.uber.org/fx"
)

var ControllerModule = fx.Module("ControllerModule",
	fx.Provide(),
)

var ServiceModule = fx.Module("ServiceModule",
	fx.Provide(
		fx.Annotate(gorm.NewUserInfoService, fx.As(new(gorm.UserInfoServiceInterface))),
	),
)

var DaoModule = fx.Module("DaoModule",
	fx.Provide(),
)

var FxModule = fx.Options(
	ControllerModule,
	ServiceModule,
	DaoModule,
)
