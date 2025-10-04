package main

import (
	"fmt"
	"log"
	"os"
	pb "pdf-summary/pkg/grpc/document"
	"pdf-summary/services/api-gateway/handler"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	amqp "github.com/rabbitmq/amqp091-go"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// Koneksi ke RabbitMQ
	rabbitURL := os.Getenv("RABBITMQ_URL")
	rabbitConn, err := amqp.Dial(rabbitURL)
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer rabbitConn.Close()
	ch, err := rabbitConn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}
	defer ch.Close()
	_, err = ch.QueueDeclare("pdf_processing", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
	}

	// gRPC Client untuk document-service
	grpcAddr := os.Getenv("DOCUMENT_SERVICE_GRPC_ADDR")
	grpcConn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Did not connect to gRPC server: %v", err)
	}
	defer grpcConn.Close()
	docServiceClient := pb.NewDocumentServiceClient(grpcConn)

	// Inisialisasi Echo
	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := &handler.HttpHandler{
		DocServiceClient: docServiceClient,
		RabbitMQChannel:  ch,
	}

	// Routes
	e.POST("/upload", h.UploadDocument)
	e.GET("/documents/:id", h.GetDocumentStatus)

	serverPort := os.Getenv("SERVER_PORT")
	e.Logger.Fatal(e.Start(fmt.Sprintf(":%s", serverPort)))
}
