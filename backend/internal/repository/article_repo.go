package repository

import (
	"context"
	"winpro-go-ts/backend/internal/models"

	"github.com/jmoiron/sqlx"
)

type ArticleRepository struct {
	db *sqlx.DB
}

func NewArticleRepository(db *sqlx.DB) *ArticleRepository {
	return &ArticleRepository{db: db}
}

func (r *ArticleRepository) GetByCode(ctx context.Context, code string) (*models.Article, error) {
	var a models.Article
	query := `SELECT code, descriptio, categorie, unite, prcourant, prtarif, horsstock, compose, surmesure FROM article WHERE code = ?`
	err := r.db.GetContext(ctx, &a, query, code)
	if err != nil {
		return nil, err
	}
	return &a, nil
}