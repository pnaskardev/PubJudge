package main

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v2"
)

func TestHandlerPanicReturns500AndAppKeepsServing(t *testing.T) {
	app := newApp()
	app.Get("/boom", func(c *fiber.Ctx) error { panic("boom") })
	app.Get("/ok", func(c *fiber.Ctx) error { return c.SendStatus(fiber.StatusOK) })

	resp, err := app.Test(httptest.NewRequest("GET", "/boom", nil))
	if err != nil {
		t.Fatalf("panicking request: %v", err)
	}
	if resp.StatusCode != fiber.StatusInternalServerError {
		t.Fatalf("panicking request: got %d, want 500", resp.StatusCode)
	}

	resp, err = app.Test(httptest.NewRequest("GET", "/ok", nil))
	if err != nil {
		t.Fatalf("follow-up request: %v", err)
	}
	if resp.StatusCode != fiber.StatusOK {
		t.Fatalf("follow-up request: got %d, want 200", resp.StatusCode)
	}
}
