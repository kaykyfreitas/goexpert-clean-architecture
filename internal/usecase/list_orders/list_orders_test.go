package listorders

import (
	"context"
	"errors"
	"testing"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
)

type fakeRepository struct {
	orders []entity.Order
	err    error
}

func (f *fakeRepository) Save(_ context.Context, order *entity.Order) error {
	if f.err != nil {
		return f.err
	}
	f.orders = append(f.orders, *order)
	return nil
}

func (f *fakeRepository) List(context.Context) ([]entity.Order, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.orders, nil
}

func TestListOrdersUseCaseEmpty(t *testing.T) {
	useCase := NewListOrdersUseCase(&fakeRepository{})

	output, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if output == nil {
		t.Fatal("empty list must be a non-nil slice")
	}
	if len(output) != 0 {
		t.Fatalf("len = %d, want 0", len(output))
	}
}

func TestListOrdersUseCase(t *testing.T) {
	repo := &fakeRepository{
		orders: []entity.Order{
			{ID: "a", Price: 10, Tax: 1, FinalPrice: 11},
			{ID: "b", Price: 20, Tax: 2, FinalPrice: 22},
		},
	}
	useCase := NewListOrdersUseCase(repo)

	output, err := useCase.Execute(context.Background())
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if len(output) != 2 {
		t.Fatalf("len = %d, want 2", len(output))
	}
	if output[0].ID != "a" || output[0].FinalPrice != 11 {
		t.Fatalf("unexpected first order: %+v", output[0])
	}
	if output[1].ID != "b" || output[1].FinalPrice != 22 {
		t.Fatalf("unexpected second order: %+v", output[1])
	}
}

func TestListOrdersUseCaseRepositoryError(t *testing.T) {
	repoErr := errors.New("db down")
	useCase := NewListOrdersUseCase(&fakeRepository{err: repoErr})

	_, err := useCase.Execute(context.Background())
	if !errors.Is(err, repoErr) {
		t.Fatalf("got %v, want %v", err, repoErr)
	}
}
