package worker

import (
	"context"
	"encoding/json"
	"log"
	pb "pdf-summary/pkg/grpc/document"
	"pdf-summary/services/processor-service/integration"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type MessagePayload struct {
	DocumentID string `json:"document_id"`
	FilePath   string `json:"file_path"`
}

type Consumer struct {
	docServiceClient pb.DocumentServiceClient
	geminiClient     *integration.GeminiClient
	conn             *amqp.Connection
}

func NewConsumer(docClient pb.DocumentServiceClient, geminiClient *integration.GeminiClient, conn *amqp.Connection) *Consumer {
	return &Consumer{
		docServiceClient: docClient,
		geminiClient:     geminiClient,
		conn:             conn,
	}
}

func (c *Consumer) Start() {
	ch, err := c.conn.Channel()
	if err != nil {
		log.Fatalf("Failed to open a channel: %v", err)
	}

	q, err := ch.QueueDeclare("pdf_processing", true, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to declare a queue: %v", err)
	}

	msgs, err := ch.Consume(q.Name, "", false, false, false, false, nil)
	if err != nil {
		log.Fatalf("Failed to register a consumer: %v", err)
	}

	forever := make(chan bool)

	go func() {
		for d := range msgs {
			log.Printf("Received a message: %s", d.Body)

			var payload MessagePayload
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				log.Printf("Error decoding JSON: %s", err)
				d.Nack(false, false)
				continue
			}

			c.processMessage(payload)
			d.Ack(false)
		}
	}()

	log.Printf(" [*] Waiting for messages. To exit press CTRL+C")
	<-forever
}

func (c *Consumer) processMessage(payload MessagePayload) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// 1. Update status ke "PROCESSING"
	_, err := c.docServiceClient.UpdateDocumentResult(ctx, &pb.UpdateDocumentResultRequest{
		Id:     payload.DocumentID,
		Status: "PROCESSING",
	})
	if err != nil {
		log.Printf("Failed to update status to PROCESSING for doc %s: %v", payload.DocumentID, err)
		return
	}

	// 2. Ekstrak teks
	text, err := integration.ExtractTextFromPDF(ctx, payload.FilePath)
	if err != nil {
		log.Printf("Failed to extract text for doc %s: %v", payload.DocumentID, err)
		c.updateFinalResult(ctx, payload.DocumentID, "FAILED", "Gagal mengekstrak teks dari PDF.")
		return
	}

	// 3. Buat ringkasan
	summary, err := c.geminiClient.GenerateSummary(ctx, text)
	if err != nil {
		log.Printf("Failed to generate summary for doc %s: %v", payload.DocumentID, err)
		c.updateFinalResult(ctx, payload.DocumentID, "FAILED", "Gagal menghasilkan ringkasan AI.")
		return
	}

	// 4. Update hasil akhir
	c.updateFinalResult(ctx, payload.DocumentID, "COMPLETED", summary)
	log.Printf("Successfully processed document %s", payload.DocumentID)
}

func (c *Consumer) updateFinalResult(ctx context.Context, id, status, summary string) {
	_, err := c.docServiceClient.UpdateDocumentResult(ctx, &pb.UpdateDocumentResultRequest{
		Id:      id,
		Status:  status,
		Summary: summary,
	})
	if err != nil {
		log.Printf("FATAL: Failed to update final result for doc %s: %v", id, err)
	}
}
