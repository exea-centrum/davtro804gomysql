package repository

import (
	"context"
	"winpro-go-ts/backend/internal/models"

	"github.com/jmoiron/sqlx"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetByCode(ctx context.Context, code string) (*models.User, error) {
	var u models.User
	query := `SELECT code, optim, prepa, bordlivr, reoptim, facture, commande, wpreport FROM users WHERE code = ?`
	err := r.db.GetContext(ctx, &u, query, code)
	if err != nil {
		return nil, err
	}
	return &u, nil
}