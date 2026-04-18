package config

import (
	"fmt"
	"os"
	"time"

	"github.com/triasbrata/higo-framework/instrumentation"
	"github.com/triasbrata/higo-framework/messagebroker/broker/impl"
	pypkg "github.com/triasbrata/higo-framework/pyroscope"
	grpcserver "github.com/triasbrata/higo-framework/server/grpc"
	httpserver "github.com/triasbrata/higo-framework/server/http"
	"github.com/triasbrata/higo-framework/secrets"
)

func NewConfigEnv(secret secrets.Secret) (*Config, error) {
	cafile, err := os.ReadFile(secret.GetSecretAsString("INS_CA_PATH", ""))
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("cant read ca file for instrumentation")
	}
	caStr := secret.GetSecretAsString("INS_CA_CONTENT", "")
	if caStr != "" {
		cafile = []byte(caStr)
	}
	appName := secret.GetSecretAsString("APP_NAME", "hello")
	return &Config{
		Otel: instrumentation.InstrumentationConfig{
			AppName:          appName,
			CaFile:           cafile,
			Endpoint:         secret.GetSecretAsString("INS_ENDPOINT", "localhost:4317"),
			UseGRPC:          secret.GetSecretAsBool("INS_USE_GRPC", true),
			IntegrateWithPyroscope: secret.GetSecretAsBool("PYROSCOPE_ENABLED", false),
		},
		Http: httpserver.HttpServerConfig{
			Port:    secret.GetSecretAsString("HTTP_PORT", "8000"),
			Address: secret.GetSecretAsString("HTTP_ADDRESS", ""),
		},
		Grpc: grpcserver.GrpcServerConfig{
			EnableReflection: true,
			Port:             secret.GetSecretAsString("GRPC_PORT", "8001"),
			Address:          secret.GetSecretAsString("GRPC_ADDRESS", ""),
		},
		Pyroscope: pypkg.PyroscopeConfig{
			Enabled:       secret.GetSecretAsBool("PYROSCOPE_ENABLED", false),
			ServerAddress: secret.GetSecretAsString("PYROSCOPE_SERVER_ADDRESS", "http://localhost:9999"),
		},
		Amqp: impl.AmqpConfig{
			ConnectionName: secret.GetSecretAsString("AMQP_CONNECTION_NAME", "consumer-test"),
			URI:            secret.GetSecretAsString("AMQP_URI", "amqp://guest:guest@localhost:5672"),
		},
		GrpcClientServices: GrpcClientServicesConfig{
			WeatherService: GrpcClientServiceConfig{
				Target: secret.GetSecretAsString("GRPC_SERVICES_WEATHER_TARGET", "localhost:8001"),
			},
		},
		Consumer: ConsumerConfig{
			RestartTime: 5 * time.Second,
		},
	}, nil
}
