package ordersgrpc

import (
	"fmt"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/grpc/pb"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/grpc/service"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/create_order"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/list_orders"
)

func NewServer(create *createorder.CreateOrderUseCase, list *listorders.ListOrdersUseCase) *grpc.Server {
	server := grpc.NewServer()
	pb.RegisterOrderServiceServer(server, service.NewOrderService(create, list))
	reflection.Register(server)
	return server
}

func Serve(port string, server *grpc.Server) error {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return fmt.Errorf("listen grpc: %w", err)
	}
	return server.Serve(listener)
}
