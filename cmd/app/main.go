package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/amiftachulh/pal-manager/internal/cmd"
)

func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	err := cmd.Execute(ctx)
	if err != nil {
		os.Exit(1)
	}
}
