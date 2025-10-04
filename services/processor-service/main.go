package main

import (
	"log"
	"os"
	pb "pdf-summary/pkg/grpc/document"
	"pdf-summary/services/processor-service/integration"
	"pdf-summary/services/processor-service/worker"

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

	// gRPC Client untuk document-service
	grpcAddr := os.Getenv("DOCUMENT_SERVICE_GRPC_ADDR")
	grpcConn, err := grpc.NewClient(grpcAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Did not connect to gRPC server: %v", err)
	}
	defer grpcConn.Close()
	docServiceClient := pb.NewDocumentServiceClient(grpcConn)

	// Gemini Client
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		log.Fatal("GEMINI_API_KEY environment variable not set")
	}
	geminiClient, err := integration.NewGeminiClient(apiKey)
	if err != nil {
		log.Fatalf("Failed to create Gemini client: %v", err)
	}

	// Start consumer
	consumer := worker.NewConsumer(docServiceClient, geminiClient, rabbitConn)
	consumer.Start()
}
