package consumer

import "github.com/triasbrata/higo-framework/messagebroker/consumer"

type ConsumerHandler interface {
	HandleTestConsumer(c consumer.CtxConsumer) error
}
