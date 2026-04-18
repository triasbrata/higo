package config

import (
	"github.com/triasbrata/higo-framework/instrumentation"
	"github.com/triasbrata/higo-framework/messagebroker/broker/impl"
	pypkg "github.com/triasbrata/higo-framework/pyroscope"
	serverConsumer "github.com/triasbrata/higo-framework/server/consumer"
	grpcserver "github.com/triasbrata/higo-framework/server/grpc"
	httpserver "github.com/triasbrata/higo-framework/server/http"
)

type ConsumerConfig = serverConsumer.ConsumerServerConfig
type GrpcClientServicesConfig struct {
	WeatherService GrpcClientServiceConfig
}
type GrpcClientServiceConfig struct {
	Target string
}

type Config struct {
	Otel               instrumentation.InstrumentationConfig
	Http               httpserver.HttpServerConfig
	Grpc               grpcserver.GrpcServerConfig
	Pyroscope          pypkg.PyroscopeConfig
	Amqp               impl.AmqpConfig
	GrpcClientServices GrpcClientServicesConfig
	Consumer           ConsumerConfig
}

func (c *Config) GetInstrumentationConfig() instrumentation.InstrumentationConfig {
	return c.Otel
}

func (c *Config) GetHttpConfig() httpserver.HttpServerConfig {
	return c.Http
}

func (c *Config) GetGrpcConfig() grpcserver.GrpcServerConfig {
	return c.Grpc
}

func (c *Config) GetPyroscopeConfig() pypkg.PyroscopeConfig {
	return c.Pyroscope
}

func (c *Config) GetAmqpConfig() impl.AmqpConfig {
	return c.Amqp
}

func (c *Config) IsPyroscopeEnabled() bool {
	return c.Pyroscope.Enabled
}

func (c *Config) GetConsumerConfig() serverConsumer.ConsumerServerConfig {
	return c.Consumer
}
