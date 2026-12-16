package repository

import (
	"context"
	"winpro-go-ts/backend/internal/models"

	"github.com/jmoiron/sqlx"
)

type ClientRepository struct {
	db *sqlx.DB
}

func NewClientRepository(db *sqlx.DB) *ClientRepository {
	return &ClientRepository{db: db}
}

func (r *ClientRepository) GetByCode(ctx context.Context, code string) (*models.Client, error) {
	var c models.Client
	query := `SELECT code, nom, adresse, villelivr, pays, tel, devise, tarif, categorie, limite_credit FROM client WHERE code = ?`
	err := r.db.GetContext(ctx, &c, query, code)
	if err != nil {
		return nil, err
	}
	return &c, nil
}