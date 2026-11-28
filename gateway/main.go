package main

import (
	"errors"
	"fmt"
	"io/fs"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"
	"github.com/joho/godotenv"
	"github.com/pnaskardev/pubjudge/gateway/api/routes"
	"github.com/pnaskardev/pubjudge/gateway/config"
)

const idleTimeout = 5 * time.Second

// newApp builds the Fiber app with global middleware; routes are added by the caller.
func newApp() *fiber.App {
	app := fiber.New(fiber.Config{Prefork: true})

	// A handler panic becomes a 500 instead of killing the process.
	app.Use(recover.New())

	app.Use(func(c *fiber.Ctx) error {
		start := time.Now()
		err := c.Next()
		duration := time.Since(start)
		c.Append("Server-Timing", "app;dur="+duration.String())
		return err
	})

	return app
}

func main() {

	// Containers get their env from compose; a .env file is only for host runs.
	if err := godotenv.Load(); err != nil && !errors.Is(err, fs.ErrNotExist) {
		panic(fmt.Sprintf("loading .env: %v", err))
	}
	deps, err := config.Init()

	if err != nil {
		panic("Some Error Occured")
	}

	app := newApp()

	// populate all routes
	routes.NewRoute(app, deps).SetupRoutes()

	// 404 Handler
	app.Use(func(c *fiber.Ctx) error {
		return c.SendStatus(404) // => 404 "Not Found"
	})

	// log.Fatal(app.Listen(":3000"))
	// Listen from a different goroutine
	go func() {
		if err := app.Listen(":3000"); err != nil {
			log.Panic(err)
		}
	}()

	c := make(chan os.Signal, 1)                    // Create channel to signify a signal being sent
	signal.Notify(c, os.Interrupt, syscall.SIGTERM) // When an interrupt or termination signal is sent, notify the channel

	// This blocks the main thread until an interrupt is received
	_ = <-c
	fmt.Println("Gracefully shutting down...")
	_ = app.Shutdown()

	fmt.Println("Running cleanup tasks...")

	// Your cleanup tasks go here
	config.CloseDBConnection()
	config.CloseCacheConnection()
	fmt.Println("Fiber was successful shutdown.")

}
