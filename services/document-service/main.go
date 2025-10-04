package main

import (
	"fmt"
	"log"
	"net"
	"os"
	pb "pdf-summary/pkg/grpc/document"
	"pdf-summary/services/document-service/handler"
	"pdf-summary/services/document-service/repository"
	"pdf-summary/services/document-service/usecase"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"google.golang.org/grpc"
)

func main() {
	dbURL := os.Getenv("DATABASE_URL")
	db, err := sqlx.Connect("postgres", dbURL)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer db.Close()

	docRepo := repository.NewPostgresDocumentRepository(db)
	docUsecase := usecase.NewDocumentUsecase(docRepo)
	grpcHandler := handler.NewDocumentServer(docUsecase)

	grpcPort := os.Getenv("GRPC_PORT")
	lis, err := net.Listen("tcp", fmt.Sprintf(":%s", grpcPort))
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}

	s := grpc.NewServer()
	pb.RegisterDocumentServiceServer(s, grpcHandler)

	log.Printf("gRPC server listening at %v", lis.Addr())
	if err := s.Serve(lis); err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
