package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/kaykyfreitas/goexpert-clean-architecture/configs"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/database"
	ordergraphql "github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/graphql"
	ordersgrpc "github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/grpc"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/infra/web"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/create_order"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/list_orders"
)

func main() {
	cfg := configs.Load()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := waitForPostgres(ctx, cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer pool.Close()

	if err := database.Migrate(cfg.DatabaseURL()); err != nil {
		log.Fatalf("migrate: %v", err)
	}

	repository := database.NewOrderRepository(pool)
	createOrder := createorder.NewCreateOrderUseCase(repository)
	listOrders := listorders.NewListOrdersUseCase(repository)

	graphqlHandler, err := ordergraphql.NewHandler(createOrder, listOrders)
	if err != nil {
		log.Fatalf("graphql: %v", err)
	}

	webServer := &http.Server{
		Addr:              ":" + cfg.WebPort,
		Handler:           web.NewRouter(web.NewOrderHandler(createOrder, listOrders)),
		ReadHeaderTimeout: 5 * time.Second,
	}
	graphqlServer := &http.Server{
		Addr:              ":" + cfg.GraphQLPort,
		Handler:           graphqlHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	grpcServer := ordersgrpc.NewServer(createOrder, listOrders)

	errCh := make(chan error, 3)
	go func() {
		log.Printf("REST listening on :%s", cfg.WebPort)
		errCh <- webServer.ListenAndServe()
	}()
	go func() {
		log.Printf("GraphQL listening on :%s", cfg.GraphQLPort)
		errCh <- graphqlServer.ListenAndServe()
	}()
	go func() {
		log.Printf("gRPC listening on :%s", cfg.GRPCPort)
		errCh <- ordersgrpc.Serve(cfg.GRPCPort, grpcServer)
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = webServer.Shutdown(shutdownCtx)
		_ = graphqlServer.Shutdown(shutdownCtx)
		grpcServer.GracefulStop()
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	}
}

func waitForPostgres(ctx context.Context, dsn string) (*pgxpool.Pool, error) {
	var lastErr error
	for attempt := 1; attempt <= 30; attempt++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		pool, err := pgxpool.New(ctx, dsn)
		if err == nil {
			pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
			err = pool.Ping(pingCtx)
			cancel()
			if err == nil {
				return pool, nil
			}
			pool.Close()
		}
		lastErr = err
		log.Printf("waiting for postgres (%d/30): %v", attempt, err)

		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(2 * time.Second):
		}
	}
	return nil, fmt.Errorf("postgres not ready: %w", lastErr)
}
