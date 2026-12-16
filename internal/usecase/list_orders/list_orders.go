package listorders

import (
	"context"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
)

type Output struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	Tax        float64 `json:"tax"`
	FinalPrice float64 `json:"final_price"`
}

// ListOrdersUseCase lists every order through the repository port.
type ListOrdersUseCase struct {
	repo entity.OrderRepository
}

func NewListOrdersUseCase(repo entity.OrderRepository) *ListOrdersUseCase {
	return &ListOrdersUseCase{repo: repo}
}

func (u *ListOrdersUseCase) Execute(ctx context.Context) ([]Output, error) {
	orders, err := u.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	output := make([]Output, 0, len(orders))
	for _, order := range orders {
		output = append(output, Output{
			ID:         order.ID,
			Price:      order.Price,
			Tax:        order.Tax,
			FinalPrice: order.FinalPrice,
		})
	}
	return output, nil
}
