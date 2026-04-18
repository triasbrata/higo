package config

import (
	"github.com/triasbrata/higo/instrumentation"
	"github.com/triasbrata/higo/messagebroker"
	pypkg "github.com/triasbrata/higo/pyroscope"
	serverConsumer "github.com/triasbrata/higo/server/consumer"
	grpcserver "github.com/triasbrata/higo/server/grpc"
	httpserver "github.com/triasbrata/higo/server/http"
	"github.com/triasbrata/higo/secrets/secretEnv"
	"go.uber.org/fx"
)

func LoadConfig() fx.Option {
	return fx.Module("config",
		fx.Provide(secretEnv.NewSecretFromEnv),
		fx.Provide(NewConfigEnv),
		fx.Provide(fx.Annotate(
			func(cfg *Config) *Config { return cfg },
			fx.As(new(instrumentation.InstrumentationProvider)),
			fx.As(new(instrumentation.PyroscopeChecker)),
			fx.As(new(httpserver.HttpConfigProvider)),
			fx.As(new(grpcserver.GrpcConfigProvider)),
			fx.As(new(pypkg.PyroscopeConfigProvider)),
			fx.As(new(messagebroker.AmqpConfigProvider)),
			fx.As(new(serverConsumer.ConsumerConfigProvider)),
		)),
	)
}
