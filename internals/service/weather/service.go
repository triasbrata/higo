package weather

import (
	"context"

	"github.com/triasbrata/higo/internals/entities"
)

type WeatherService interface {
	FetchCurrentWeather(ctx context.Context, param entities.FetchCurrentWeatherParam) (res entities.FetchCurrentWeatherRes, err error)
}
