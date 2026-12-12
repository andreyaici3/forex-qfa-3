// @title Forex QFA API
// @version 1.0
// @description API documentation for Forex QFA trading application.
// @BasePath /
//
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Send as "Bearer <token>". Swagger UI sends this value verbatim, so include the "Bearer " prefix here.
package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	_ "github.com/andreyaici3/forex-qfa-3/docs"
	"github.com/andreyaici3/forex-qfa-3/internal/bootstrap"
)

func main() {

	container, err := bootstrap.Initialize()
	if err != nil {
		log.Fatalf("Application initialization failed: %v", err)
	}

	defer container.Close()

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)

	defer stop()

	if err := container.App.Run(ctx); err != nil {
		log.Printf("application stopped with error: %v", err)
		os.Exit(1)
	}
}
