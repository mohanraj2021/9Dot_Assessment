package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/9Dot_Assessment/helpers"
	"github.com/9Dot_Assessment/models"
	"github.com/9Dot_Assessment/server"
	"github.com/9Dot_Assessment/types"
	"github.com/nats-io/nats.go"
	"go.uber.org/zap"
)

func main() {
	q := make(chan bool)
	zapLog, zErr := zap.NewProduction()
	if zErr != nil {
		log.Fatal(zErr.Error())
		os.Exit(1)
	}
	defer zapLog.Sync()

	server := server.NewServer(q, zapLog)

	go func() {
		if err := server.Route.Listen(":8080"); err != nil {
			log.Fatal(err.Error())
			os.Exit(1)
		}
	}()

	go func() {
		ticker := time.NewTicker(time.Second * 2)
		var metadata models.FileMetadata
		var data []byte
		for range ticker.C {
			_, metaDataErr := helpers.NatsSubscriber(server.Nats, types.Nats_File_Subject, "file-consumer", func(m *nats.Msg) {
				data = m.Data
				json.Unmarshal(data, &metadata)

				fmt.Printf("Processing file %s (%d bytes)\n", metadata.Filename, metadata.Size)
			})
			if metaDataErr != nil {
				continue
			}

		}
	}()
	quit := <-q
	if quit {
		ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
		defer cancel()
		server.Route.ShutdownWithContext(ctx)
	}
}
