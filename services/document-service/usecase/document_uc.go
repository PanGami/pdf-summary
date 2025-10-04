package usecase

import (
	"context"
	"pdf-summary/services/document-service/domain"
	"pdf-summary/services/document-service/repository"

	"github.com/google/uuid"
)

type DocumentUsecase interface {
	Create(ctx context.Context, filename string) (string, error)
	GetByID(ctx context.Context, id string) (*domain.Document, error)
	UpdateResult(ctx context.Context, id, status, summary string) error
}

type documentUsecase struct {
	repo repository.DocumentRepository
}

func NewDocumentUsecase(repo repository.DocumentRepository) DocumentUsecase {
	return &documentUsecase{repo: repo}
}

func (uc *documentUsecase) Create(ctx context.Context, filename string) (string, error) {
	doc := &domain.Document{
		ID:       uuid.New().String(),
		Filename: filename,
		Status:   "QUEUED",
	}
	err := uc.repo.Create(ctx, doc)
	if err != nil {
		return "", err
	}
	return doc.ID, nil
}

func (uc *documentUsecase) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	return uc.repo.GetByID(ctx, id)
}

func (uc *documentUsecase) UpdateResult(ctx context.Context, id, status, summary string) error {
	return uc.repo.UpdateResult(ctx, id, status, summary)
}
