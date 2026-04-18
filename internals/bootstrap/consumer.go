package bootstrap

import (
	"github.com/triasbrata/adios/internals/config"
	"github.com/triasbrata/adios/internals/delivery"
	"github.com/triasbrata/higo/instrumentation"
	"github.com/triasbrata/higo/log"
	"github.com/triasbrata/higo/messagebroker"
	pyroscopePkg "github.com/triasbrata/higo/pyroscope"
	serverConsumer "github.com/triasbrata/higo/server/consumer"
	"github.com/triasbrata/higo/secrets"
	"go.opentelemetry.io/otel/attribute"
	semconv "go.opentelemetry.io/otel/semconv/v1.31.0"
	"go.uber.org/fx"
)

func BootConsumerAmqp() fx.Option {
	return fx.Options(
		pyroscopePkg.LoadPyroscope(),
		log.LoadLoggerSlog(),
		config.LoadConfig(),
		messagebroker.LoadMessageBrokerAmqp(),
		delivery.ModuleConsumer(),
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
		serverConsumer.LoadConsumerServer(),
	)
}
