//go:build wireinject
// +build wireinject

// The build tag makes sure the stub is not built in the final build.

package main

import (
	"github.com/go-kratos/kratos/v2"
	"github.com/go-kratos/kratos/v2/log"
	kratosRegistry "github.com/go-kratos/kratos/v2/registry"
	"github.com/google/wire"
	"kratos-probe-controller/internal/alert"
	"kratos-probe-controller/internal/biz"
	"kratos-probe-controller/internal/conf"
	"kratos-probe-controller/internal/data"
	"kratos-probe-controller/internal/data/registry"
	"kratos-probe-controller/internal/server"
	"kratos-probe-controller/internal/service"
)

// wireApp init kratos application.
func wireApp(confServer *conf.Server, confData *conf.Data, logger log.Logger, r kratosRegistry.Discovery, registrar kratosRegistry.Registrar) (*kratos.App, func(), error) {
	panic(wire.Build(server.ProviderSet, data.ProviderSet, biz.ProviderSet, service.ProviderSet, registry.ProviderSet, alert.ProviderSet, newApp))
}
