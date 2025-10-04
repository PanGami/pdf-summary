package repository

import (
	"context"
	"pdf-summary/services/document-service/domain"

	"github.com/jmoiron/sqlx"
)

type DocumentRepository interface {
	Create(ctx context.Context, doc *domain.Document) error
	GetByID(ctx context.Context, id string) (*domain.Document, error)
	UpdateResult(ctx context.Context, id, status, summary string) error
}

type postgresDocumentRepo struct {
	db *sqlx.DB
}

func NewPostgresDocumentRepository(db *sqlx.DB) DocumentRepository {
	return &postgresDocumentRepo{db: db}
}

func (r *postgresDocumentRepo) Create(ctx context.Context, doc *domain.Document) error {
	query := `INSERT INTO documents (id, filename, status) VALUES ($1, $2, $3)`
	_, err := r.db.ExecContext(ctx, query, doc.ID, doc.Filename, doc.Status)
	return err
}

func (r *postgresDocumentRepo) GetByID(ctx context.Context, id string) (*domain.Document, error) {
	var doc domain.Document
	query := `SELECT id, filename, status, summary, created_at, updated_at FROM documents WHERE id = $1`
	err := r.db.GetContext(ctx, &doc, query, id)
	return &doc, err
}

func (r *postgresDocumentRepo) UpdateResult(ctx context.Context, id, status, summary string) error {
	query := `UPDATE documents SET status = $1, summary = $2, updated_at = NOW() WHERE id = $3`
	_, err := r.db.ExecContext(ctx, query, status, summary, id)
	return err
}
