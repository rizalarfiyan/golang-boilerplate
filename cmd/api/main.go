package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/rizalarfiyan/golang-boilerplate/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := app.Main(ctx); err != nil {
		fmt.Fprintln(os.Stderr, "API startup or runtime failure")
		os.Exit(1)
	}
}
