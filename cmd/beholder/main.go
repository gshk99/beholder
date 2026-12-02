package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"gshk99/beholder/cmd/beholder/cli"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := cli.Execute(ctx); err != nil {
		os.Exit(1)
	}
}
