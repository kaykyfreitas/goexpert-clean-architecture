package service

import (
	"context"
	"testing"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/grpc/pb"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/create_order"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/list_orders"
)

type fakeRepository struct {
	orders []entity.Order
}

func (f *fakeRepository) Save(_ context.Context, order *entity.Order) error {
	f.orders = append(f.orders, *order)
	return nil
}

func (f *fakeRepository) List(context.Context) ([]entity.Order, error) {
	return f.orders, nil
}

func TestListOrdersEmpty(t *testing.T) {
	service := newService(&fakeRepository{})

	response, err := service.ListOrders(context.Background(), &pb.ListOrdersRequest{})
	if err != nil {
		t.Fatalf("ListOrders: %v", err)
	}
	if response.Orders == nil || len(response.Orders) != 0 {
		t.Fatalf("orders = %#v, want empty slice", response.Orders)
	}
}

func TestCreateAndList(t *testing.T) {
	service := newService(&fakeRepository{})

	created, err := service.CreateOrder(context.Background(), &pb.CreateOrderRequest{Price: 10.5, Tax: 1.5})
	if err != nil {
		t.Fatalf("CreateOrder: %v", err)
	}
	if created.GetFinalPrice() != 12 || created.GetId() == "" {
		t.Fatalf("unexpected order: %+v", created)
	}

	listed, err := service.ListOrders(context.Background(), &pb.ListOrdersRequest{})
	if err != nil {
		t.Fatalf("ListOrders: %v", err)
	}
	if len(listed.Orders) != 1 || listed.Orders[0].GetId() != created.GetId() {
		t.Fatalf("unexpected list: %+v", listed.Orders)
	}
}

func TestCreateInvalidPrice(t *testing.T) {
	service := newService(&fakeRepository{})

	_, err := service.CreateOrder(context.Background(), &pb.CreateOrderRequest{Price: 0, Tax: 1})
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("code = %s, err = %v", status.Code(err), err)
	}
}

func newService(repo *fakeRepository) *OrderService {
	return NewOrderService(createorder.NewCreateOrderUseCase(repo), listorders.NewListOrdersUseCase(repo))
}
