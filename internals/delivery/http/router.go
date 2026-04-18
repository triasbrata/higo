package http

import (
	"github.com/triasbrata/higo/routers"
	"github.com/triasbrata/higo/server/http"

	"go.uber.org/fx"
)

type Param struct {
	fx.In
	Router  routers.Router
	Handler Handler
}

func NewRouter(p Param) http.RoutingBind {
	return func() error {
		p.Router.Get("/weather", p.Handler.CurrentWether)
		return nil
	}
}
