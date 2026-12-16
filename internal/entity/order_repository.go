package entity

import "context"

// OrderRepository is the persistence port used by the use cases.
type OrderRepository interface {
	Save(ctx context.Context, order *Order) error
	List(ctx context.Context) ([]Order, error)
}
