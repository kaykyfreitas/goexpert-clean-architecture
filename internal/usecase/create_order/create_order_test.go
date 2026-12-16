package createorder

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

func TestCreateOrderUseCase(t *testing.T) {
	repo := &fakeRepository{}
	useCase := NewCreateOrderUseCase(repo)

	output, err := useCase.Execute(context.Background(), Input{Price: 10.5, Tax: 1.5})
	if err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if output.ID == "" {
		t.Fatal("expected generated id")
	}
	if output.Price != 10.5 || output.Tax != 1.5 || output.FinalPrice != 12 {
		t.Fatalf("unexpected output: %+v", output)
	}
	if len(repo.orders) != 1 || repo.orders[0].ID != output.ID {
		t.Fatalf("order was not saved: %+v", repo.orders)
	}
}

func TestCreateOrderUseCaseValidation(t *testing.T) {
	repo := &fakeRepository{}
	useCase := NewCreateOrderUseCase(repo)

	_, err := useCase.Execute(context.Background(), Input{Price: 0, Tax: 1})
	if !errors.Is(err, entity.ErrInvalidPrice) {
		t.Fatalf("got %v, want invalid price", err)
	}
	if len(repo.orders) != 0 {
		t.Fatal("invalid order must not be saved")
	}
}

func TestCreateOrderUseCaseRepositoryError(t *testing.T) {
	repoErr := errors.New("db down")
	repo := &fakeRepository{err: repoErr}
	useCase := NewCreateOrderUseCase(repo)

	_, err := useCase.Execute(context.Background(), Input{Price: 10, Tax: 1})
	if !errors.Is(err, repoErr) {
		t.Fatalf("got %v, want %v", err, repoErr)
	}
}
