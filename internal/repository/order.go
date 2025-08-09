package repository

import (
	"context"

	"github.com/jmoiron/sqlx"
)

type Order struct {
	ID     string  `db:"id"`
	UserID string  `db:"user_id"`
	Amount float64 `db:"amount"`
	Status string  `db:"status"`
}

type OrderRepository struct {
	db *sqlx.DB
}

func New(db *sqlx.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) Create(ctx context.Context, order *Order) error {
	query := `INSERT INTO orders (id, user_id, amount, status) VALUES ($1, $2, $3, $4)`
	_, err := r.db.ExecContext(ctx, query, order.ID, order.UserID, order.Amount, order.Status)
	return err
}

func (r *OrderRepository) GetByID(ctx context.Context, id string) (*Order, error) {
	var order Order
	query := `SELECT * FROM orders WHERE id = $1`
	err := r.db.GetContext(ctx, &order, query, id)
	return &order, err
}
