package delivery

import (
	v1 "github.com/triasbrata/higo/gen/proto_go/weather/v1"
	"github.com/triasbrata/higo/internals/delivery/consumer"
	implConsumer "github.com/triasbrata/higo/internals/delivery/consumer/impl"
	hGrpc "github.com/triasbrata/higo/internals/delivery/grpc"
	"github.com/triasbrata/higo/internals/delivery/grpc/impl"
	"github.com/triasbrata/higo/internals/delivery/http"
	implHttp "github.com/triasbrata/higo/internals/delivery/http/impl"
	"github.com/triasbrata/higo/internals/service"
	cmr "github.com/triasbrata/higo-framework/messagebroker/consumer"
	serverConsumer "github.com/triasbrata/higo-framework/server/consumer"
	serverGrpc "github.com/triasbrata/higo-framework/server/grpc"
	"go.uber.org/fx"
	"google.golang.org/grpc"
)

func ModuleHttp() fx.Option {
	return fx.Module("delivery/http",
		service.LoadHelloService(),
		fx.Provide(fx.Private, implHttp.NewHandler),
		fx.Provide(http.NewRouter),
	)
}

func ModuleConsumer() fx.Option {
	return fx.Module("delivery/consumer",
		fx.Provide(implConsumer.NewHandlerConsumer),
		fx.Provide(func(handler consumer.ConsumerHandler) serverConsumer.ConsumerRouting {
			return func(builder cmr.ConsumerBuilder) {
				consumer.NewRoutingConsumer(handler, builder)
			}
		}))
}

func ModuleGrpc() fx.Option {
	return fx.Module("delivery/grpc",
		fx.Provide(impl.NewWeatherHandler),
		fx.Provide(func(h hGrpc.Handler) serverGrpc.GrpcServerBinding {
			return serverGrpc.GrpcServerBinding(func(s *grpc.Server) {
				v1.RegisterWeatherServiceServer(s, h)
			})
		}),
	)
}
