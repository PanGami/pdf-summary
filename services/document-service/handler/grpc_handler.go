package handler

import (
	"context"
	pb "pdf-summary/pkg/grpc/document"
	"pdf-summary/services/document-service/usecase"

	"google.golang.org/protobuf/types/known/timestamppb"
)

type DocumentServer struct {
	pb.UnimplementedDocumentServiceServer
	usecase usecase.DocumentUsecase
}

func NewDocumentServer(uc usecase.DocumentUsecase) *DocumentServer {
	return &DocumentServer{usecase: uc}
}

func (s *DocumentServer) CreateDocument(ctx context.Context, req *pb.CreateDocumentRequest) (*pb.CreateDocumentResponse, error) {
	docID, err := s.usecase.Create(ctx, req.GetFilename())
	if err != nil {
		return nil, err
	}
	return &pb.CreateDocumentResponse{Id: docID}, nil
}

func (s *DocumentServer) GetDocument(ctx context.Context, req *pb.GetDocumentRequest) (*pb.GetDocumentResponse, error) {
	doc, err := s.usecase.GetByID(ctx, req.GetId())
	if err != nil {
		return nil, err
	}
	return &pb.GetDocumentResponse{
		Document: &pb.Document{
			Id:        doc.ID,
			Filename:  doc.Filename,
			Status:    doc.Status,
			Summary:   doc.Summary,
			CreatedAt: timestamppb.New(doc.CreatedAt),
			UpdatedAt: timestamppb.New(doc.UpdatedAt),
		},
	}, nil
}

func (s *DocumentServer) UpdateDocumentResult(ctx context.Context, req *pb.UpdateDocumentResultRequest) (*pb.UpdateDocumentResultResponse, error) {
	err := s.usecase.UpdateResult(ctx, req.GetId(), req.GetStatus(), req.GetSummary())
	if err != nil {
		return nil, err
	}
	return &pb.UpdateDocumentResultResponse{}, nil
}
