package main

import (
	"context"
	"example.com/observatory-runbook/internal/app"
	"log"
	"os/signal"
	"syscall"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	a, err := app.Build()
	if err != nil {
		log.Fatal(err)
	}
	if err := app.Run(ctx, a); err != nil && ctx.Err() == nil {
		log.Fatal(err)
	}
}
