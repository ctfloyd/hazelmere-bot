package main

import (
	"context"
	"github.com/ctfloyd/hazelmere-bot/src/internal"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_config"
	"github.com/ctfloyd/hazelmere-commons/pkg/hz_otel"
	"os"
	"os/signal"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()

	cfg := hz_config.NewConfigWithAutomaticDetection()
	err := cfg.Read()
	if err != nil {
		panic(err)
	}

	otelCfg := hz_otel.Config{
		Enabled: cfg.BoolValueOrPanic("otel.enabled"),
	}
	if otelCfg.Enabled {
		otelCfg.ServiceName = cfg.ValueOrPanic("otel.serviceName")
		otelCfg.ServiceNamespace = cfg.ValueOrPanic("otel.serviceNamespace")
		otelCfg.Endpoint = cfg.ValueOrPanic("otel.endpoint")
		otelCfg.AuthHeader = cfg.ValueOrPanic("otel.authHeader")
	}
	otelShutdown, err := hz_otel.Init(ctx, otelCfg)
	if err != nil {
		panic(err)
	}
	defer otelShutdown(ctx)

	app := internal.Application{}
	app.Initialize(cfg)
	defer app.Cleanup()

	app.Run()

	<-ctx.Done()
}
