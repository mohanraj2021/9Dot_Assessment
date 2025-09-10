package server

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/9Dot_Assessment/helpers"
	"github.com/9Dot_Assessment/models"
	"github.com/9Dot_Assessment/types"
	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"
)

func (server *Server) uploadFile(c fiber.Ctx) error {
	form, err := c.MultipartForm()
	destination := "./tmp/uploads/"
	if err != nil {
		server.Log.Error("file error", zap.String("error", err.Error()))
		return c.Status(fiber.StatusBadRequest).SendString("Error reading file")
	}
	files := form.File["file"]
	if len(files) > 1 {
		server.Log.Error("file error", zap.String("error", "more than one file"))
		return c.Status(fiber.StatusBadRequest).SendString("More than one file")
	}
	if len(files) == 0 {
		server.Log.Error("file error", zap.String("error", "no file"))
		return c.Status(fiber.StatusBadRequest).SendString("No file")
	}
	name := files[0].Filename
	dstPath := filepath.Join(destination, name)
	file, err := files[0].Open()
	defer file.Close()
	if err != nil {
		server.Log.Error("file error", zap.String("error", err.Error()))
		return c.Status(fiber.StatusBadRequest).SendString("Error opening file")
	}

	if err := os.MkdirAll(destination, os.ModePerm); err != nil {
		return c.Status(fiber.StatusInternalServerError).SendString("failed to create upload directory")
	}
	dst, err := os.Create(dstPath)
	if err != nil {
		server.Log.Error("file error", zap.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to create file: %v", err),
		})
	}
	defer dst.Close()

	if _, err = io.Copy(dst, file); err != nil {
		server.Log.Error("file error", zap.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to save file: %v", err),
		})
	}

	// Get file info
	fileInfo, err := os.Stat(dstPath)
	if err != nil {
		server.Log.Error("file error", zap.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to get file stats: %v", err),
		})
	}
	// Prepare metadata
	// metadata := map[string]interface{}{
	// 	"filename": name,
	// 	"path":     dstPath,
	// 	"size":     fileInfo.Size(),
	// }
	metadata := models.FileMetadata{
		Filename: name,
		Path:     dstPath,
		Size:     fileInfo.Size(),
	}
	// Publish to NATS
	msgBytes, marshlErr := json.Marshal(metadata)
	if marshlErr != nil {
		server.Log.Error("file error", zap.String("error", err.Error()))
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to marshal metadata: %v", err),
		})
	}
	if err := helpers.NatsPublisher(server.Nats, types.Nats_File_Subject, msgBytes); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("Failed to publish to NATS: %v", err),
		})
	}

	// data, metaDataErr := helpers.NatsSubscriber(server.Nats, types.Nats_File_Subject, metadata)
	// if metaDataErr != nil {
	// 	server.Log.Error("file error", zap.String("error", err.Error()))
	// 	return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	// 		"error": fmt.Sprintf("Failed to get metadata: %v", err),
	// 	})
	// }

	c.Status(fiber.StatusOK).JSON(fiber.Map{
		"data": "no data",
	})
	return nil
}
