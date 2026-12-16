package database

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/database/db"
)

// OrderRepository persists orders with the sqlc-generated queries.
type OrderRepository struct {
	queries *db.Queries
}

func NewOrderRepository(pool *pgxpool.Pool) *OrderRepository {
	return &OrderRepository{queries: db.New(pool)}
}

func (r *OrderRepository) Save(ctx context.Context, order *entity.Order) error {
	err := r.queries.InsertOrder(ctx, db.InsertOrderParams{
		ID:         order.ID,
		Price:      order.Price,
		Tax:        order.Tax,
		FinalPrice: order.FinalPrice,
	})
	if err != nil {
		return fmt.Errorf("insert order: %w", err)
	}
	return nil
}

func (r *OrderRepository) List(ctx context.Context) ([]entity.Order, error) {
	rows, err := r.queries.ListOrders(ctx)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}

	orders := make([]entity.Order, 0, len(rows))
	for _, row := range rows {
		orders = append(orders, entity.Order{
			ID:         row.ID,
			Price:      row.Price,
			Tax:        row.Tax,
			FinalPrice: row.FinalPrice,
		})
	}
	return orders, nil
}
