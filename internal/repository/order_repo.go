package repository

import (
	"context"
	"davtrogomysql/internal/models"

	"github.com/jmoiron/sqlx"
)

type OrderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) GetByID(ctx context.Context, id int) (*models.Order, error) {
	var o models.Order
	query := `SELECT recno, numero, client, reference, dlivraison, etat, prixbrut, totconf FROM commande WHERE recno = ?`
	err := r.db.GetContext(ctx, &o, query, id)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (r *OrderRepository) List(ctx context.Context, limit int) ([]models.Order, error) {
	var orders []models.Order
	query := `SELECT recno, numero, client, reference, dlivraison, etat, prixbrut, totconf FROM commande LIMIT ?`
	err := r.db.SelectContext(ctx, &orders, query, limit)
	if err != nil {
		return nil, err
	}
	return orders, nil
}

func (r *OrderRepository) Create(ctx context.Context, o *models.Order) error {
	query := `INSERT INTO commande (numero, client, reference, dlivraison, etat, prixbrut, totconf)
		VALUES (:numero, :client, :reference, :dlivraison, :etat, :prixbrut, :totconf)`
	_, err := r.db.NamedExecContext(ctx, query, o)
	return err
}

func (r *OrderRepository) Update(ctx context.Context, o *models.Order) error {
	query := `UPDATE commande SET numero=:numero, client=:client, reference=:reference,
		etat=:etat, prixbrut=:prixbrut, totconf=:totconf WHERE recno=:recno`
	_, err := r.db.NamedExecContext(ctx, query, o)
	return err
}
