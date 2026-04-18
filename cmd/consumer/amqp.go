package main

import (
	"github.com/triasbrata/higo/internals/bootstrap"
	"go.uber.org/fx"
)

func main() {
	fx.New(bootstrap.BootConsumerAmqp()).Run()
}
