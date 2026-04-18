package consumer

import (
	cmr "github.com/triasbrata/higo-framework/messagebroker/consumer"
	"github.com/triasbrata/higo-framework/middleware"
)

func NewRoutingConsumer(chandler ConsumerHandler, builder cmr.ConsumerBuilder) {
	builder.Use(middleware.OtelConsumerExtract())
	builder.Consume("latest_weather", cmr.WithAmqpTopology(cmr.AmqpTopologyConsumer{PrefetchCount: 200}), chandler.HandleTestConsumer)
}
