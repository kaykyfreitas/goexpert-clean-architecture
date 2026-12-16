package service

import (
	"context"
	"errors"
	"log"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/grpc/pb"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/create_order"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/list_orders"
)

type OrderService struct {
	pb.UnimplementedOrderServiceServer
	create *createorder.CreateOrderUseCase
	list   *listorders.ListOrdersUseCase
}

func NewOrderService(create *createorder.CreateOrderUseCase, list *listorders.ListOrdersUseCase) *OrderService {
	return &OrderService{create: create, list: list}
}

func (s *OrderService) CreateOrder(ctx context.Context, request *pb.CreateOrderRequest) (*pb.Order, error) {
	output, err := s.create.Execute(ctx, createorder.Input{
		Price: request.GetPrice(),
		Tax:   request.GetTax(),
	})
	if err != nil {
		return nil, mapError(err)
	}
	return toPB(output.ID, output.Price, output.Tax, output.FinalPrice), nil
}

func (s *OrderService) ListOrders(ctx context.Context, _ *pb.ListOrdersRequest) (*pb.ListOrdersResponse, error) {
	output, err := s.list.Execute(ctx)
	if err != nil {
		return nil, mapError(err)
	}

	orders := make([]*pb.Order, 0, len(output))
	for _, order := range output {
		orders = append(orders, toPB(order.ID, order.Price, order.Tax, order.FinalPrice))
	}
	return &pb.ListOrdersResponse{Orders: orders}, nil
}

func toPB(id string, price, tax, finalPrice float64) *pb.Order {
	return &pb.Order{
		Id:         id,
		Price:      price,
		Tax:        tax,
		FinalPrice: finalPrice,
	}
}

func mapError(err error) error {
	if errors.Is(err, entity.ErrInvalidID) || errors.Is(err, entity.ErrInvalidPrice) || errors.Is(err, entity.ErrInvalidTax) {
		return status.Error(codes.InvalidArgument, err.Error())
	}
	log.Printf("grpc order service: %v", err)
	return status.Error(codes.Internal, "internal error")
}
