package createorder

import (
	"context"

	"github.com/google/uuid"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
)

type Input struct {
	Price float64 `json:"price"`
	Tax   float64 `json:"tax"`
}

type Output struct {
	ID         string  `json:"id"`
	Price      float64 `json:"price"`
	Tax        float64 `json:"tax"`
	FinalPrice float64 `json:"final_price"`
}

type CreateOrderUseCase struct {
	repo entity.OrderRepository
}

func NewCreateOrderUseCase(repo entity.OrderRepository) *CreateOrderUseCase {
	return &CreateOrderUseCase{repo: repo}
}

func (u *CreateOrderUseCase) Execute(ctx context.Context, input Input) (Output, error) {
	order, err := entity.NewOrder(uuid.NewString(), input.Price, input.Tax)
	if err != nil {
		return Output{}, err
	}
	if err := order.CalculateFinalPrice(); err != nil {
		return Output{}, err
	}
	if err := u.repo.Save(ctx, order); err != nil {
		return Output{}, err
	}
	return toOutput(order), nil
}

func toOutput(order *entity.Order) Output {
	return Output{
		ID:         order.ID,
		Price:      order.Price,
		Tax:        order.Tax,
		FinalPrice: order.FinalPrice,
	}
}
