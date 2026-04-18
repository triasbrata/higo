package consumer

import "github.com/triasbrata/higo/messagebroker/consumer"

type ConsumerHandler interface {
	HandleTestConsumer(c consumer.CtxConsumer) error
}
