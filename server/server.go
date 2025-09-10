package server

import (
	"net/http"
	"os"

	"github.com/9Dot_Assessment/types"
	"github.com/gofiber/fiber/v3"
	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

type Server struct {
	Route *fiber.App
	Log   *zap.Logger
	Nats  nats.JetStreamContext
}

func NewServer(q chan bool, logger *zap.Logger) *Server {
	server := &Server{
		Log: logger,
	}
	// Create a new app server
	app := fiber.New()

	// Create a new NATS connection
	natsConn, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		logger.Error("Failed to connect to NATS", zap.String("error", err.Error()))
		os.Exit(1)
	}
	js, jsErr := natsConn.JetStream()
	if jsErr != nil {
		logger.Error("Failed to connect to NATS", zap.String("error", jsErr.Error()))
		os.Exit(1)

	}
	if _, jsAddStreamErr := js.AddStream(&nats.StreamConfig{
		Name:      "FILE",
		Subjects:  []string{types.Nats_File_Subject},
		Storage:   nats.FileStorage,
		Retention: nats.LimitsPolicy,
	}); jsAddStreamErr != nil {
		logger.Error("Failed to add stream to NATS", zap.String("error", jsAddStreamErr.Error()))
		os.Exit(1)
	}

	server.Nats = js

	// Create a new routes
	app.Get("/health", func(c fiber.Ctx) error {
		logger.Info("Health check", zap.String("server status", "server running health"))
		return c.JSON(fiber.Map{
			"status": http.StatusOK,
		})
	})
	app.Get("/shutdown", func(c fiber.Ctx) error {

		q <- true
		logger.Info("Shutting down server", zap.String("server status", "server shutting down"))
		return c.SendString("Shutting down...")
	})
	app.Post("/upload", server.uploadFile)

	server.Route = app
	return server

}
