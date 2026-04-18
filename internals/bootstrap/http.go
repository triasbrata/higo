package bootstrap

import (
	"github.com/triasbrata/higo/internals/config"
	"github.com/triasbrata/higo/internals/delivery"
	"github.com/triasbrata/higo-framework/instrumentation"
	plog "github.com/triasbrata/higo-framework/log"
	"github.com/triasbrata/higo-framework/messagebroker"
	"github.com/triasbrata/higo-framework/pyroscope"
	routersfx "github.com/triasbrata/higo-framework/routers/fx"
	"github.com/triasbrata/higo-framework/secrets"
	"github.com/triasbrata/higo-framework/server/http"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.31.0"
	"go.uber.org/fx"
)

func BootHttpServer() fx.Option {
	return fx.Options(plog.LoadLoggerSlog(),
		config.LoadConfig(),
		instrumentation.OtelModule(
			func(sec secrets.Secret) instrumentation.InstrumentationIn {
				return instrumentation.InstrumentationInFunc(func() []attribute.KeyValue {
					return []attribute.KeyValue{
						semconv.VCSChangeID(sec.GetSecretAsString("GIT_COMMIT_ID", "1234")),
					}
				})
			},
			semconv.VCSRepositoryName("olla"),
		),
		delivery.ModuleHttp(),
		routersfx.LoadModuleRouter(),
		messagebroker.LoadMessageBrokerAmqp(),
		pyroscope.LoadPyroscope(),
		http.LoadHttpServer())
}
