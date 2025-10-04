package handler

import (
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	pb "pdf-summary/pkg/grpc/document"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	amqp "github.com/rabbitmq/amqp091-go"
)

type HttpHandler struct {
	DocServiceClient pb.DocumentServiceClient
	RabbitMQChannel  *amqp.Channel
}

func (h *HttpHandler) UploadDocument(c echo.Context) error {
	file, err := c.FormFile("document")
	if err != nil {
		return c.JSON(http.StatusBadRequest, echo.Map{"error": "document file is required"})
	}

	src, err := file.Open()
	if err != nil {
		return err
	}
	defer src.Close()

	// Buat nama file unik untuk menghindari konflik
	uniqueFileName := uuid.New().String() + filepath.Ext(file.Filename)
	filePath := filepath.Join("/uploads", uniqueFileName)

	dst, err := os.Create(filePath)
	if err != nil {
		return err
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return err
	}

	createReq := &pb.CreateDocumentRequest{Filename: file.Filename} // Simpan nama asli
	createRes, err := h.DocServiceClient.CreateDocument(context.Background(), createReq)
	if err != nil {
		log.Printf("gRPC call failed: %v", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "could not create document entry"})
	}
	docID := createRes.GetId()

	messageBody := map[string]string{
		"document_id": docID,
		"file_path":   filePath,
	}
	body, _ := json.Marshal(messageBody)

	err = h.RabbitMQChannel.PublishWithContext(
		context.Background(),
		"",               // exchange
		"pdf_processing", // routing key (queue name)
		false,            // mandatory
		false,            // immediate
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	if err != nil {
		log.Printf("Failed to publish message: %v", err)
		return c.JSON(http.StatusInternalServerError, echo.Map{"error": "could not publish message"})
	}

	return c.JSON(http.StatusAccepted, echo.Map{
		"id":     docID,
		"status": "QUEUED",
	})
}

func (h *HttpHandler) GetDocumentStatus(c echo.Context) error {
	id := c.Param("id")
	res, err := h.DocServiceClient.GetDocument(context.Background(), &pb.GetDocumentRequest{Id: id})
	if err != nil {
		return c.JSON(http.StatusNotFound, echo.Map{"error": "document not found"})
	}

	doc := res.GetDocument()
	return c.JSON(http.StatusOK, echo.Map{
		"id":        doc.Id,
		"status":    doc.Status,
		"summary":   doc.Summary,
		"filename":  doc.Filename,
		"createdAt": doc.CreatedAt.AsTime(),
	})
}
