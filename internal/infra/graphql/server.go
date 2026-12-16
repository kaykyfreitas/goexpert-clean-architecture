package ordergraphql

import (
	"errors"
	"log"
	"net/http"

	"github.com/graphql-go/graphql"
	"github.com/graphql-go/handler"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/create_order"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/list_orders"
)

// NewHandler serves the schema in schema.graphqls.
// GraphiQL is available on GET / and queries are served on POST / and POST /query.
func NewHandler(createUC *createorder.CreateOrderUseCase, listUC *listorders.ListOrdersUseCase) (http.Handler, error) {
	orderType := graphql.NewObject(graphql.ObjectConfig{
		Name: "Order",
		Fields: graphql.Fields{
			"id":         &graphql.Field{Type: graphql.NewNonNull(graphql.String)},
			"price":      &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
			"tax":        &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
			"finalPrice": &graphql.Field{Type: graphql.NewNonNull(graphql.Float)},
		},
	})

	schema, err := graphql.NewSchema(graphql.SchemaConfig{
		Query: graphql.NewObject(graphql.ObjectConfig{
			Name: "Query",
			Fields: graphql.Fields{
				"ListOrders": &graphql.Field{
					Type: graphql.NewNonNull(graphql.NewList(graphql.NewNonNull(orderType))),
					Resolve: func(p graphql.ResolveParams) (any, error) {
						orders, err := listUC.Execute(p.Context)
						if err != nil {
							return nil, publicError(err)
						}
						result := make([]map[string]any, 0, len(orders))
						for _, order := range orders {
							result = append(result, orderPayload(order.ID, order.Price, order.Tax, order.FinalPrice))
						}
						return result, nil
					},
				},
			},
		}),
		Mutation: graphql.NewObject(graphql.ObjectConfig{
			Name: "Mutation",
			Fields: graphql.Fields{
				"createOrder": &graphql.Field{
					Type: graphql.NewNonNull(orderType),
					Args: graphql.FieldConfigArgument{
						"price": &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Float)},
						"tax":   &graphql.ArgumentConfig{Type: graphql.NewNonNull(graphql.Float)},
					},
					Resolve: func(p graphql.ResolveParams) (any, error) {
						price, priceOK := floatArg(p.Args["price"])
						tax, taxOK := floatArg(p.Args["tax"])
						if !priceOK || !taxOK {
							return nil, errors.New("price and tax are required")
						}
						output, err := createUC.Execute(p.Context, createorder.Input{Price: price, Tax: tax})
						if err != nil {
							return nil, publicError(err)
						}
						return orderPayload(output.ID, output.Price, output.Tax, output.FinalPrice), nil
					},
				},
			},
		}),
	})
	if err != nil {
		return nil, err
	}

	graphqlHandler := handler.New(&handler.Config{
		Schema:   &schema,
		Pretty:   true,
		GraphiQL: true,
	})

	mux := http.NewServeMux()
	mux.Handle("/query", graphqlHandler)
	mux.Handle("/", graphqlHandler)
	return mux, nil
}

func orderPayload(id string, price, tax, finalPrice float64) map[string]any {
	return map[string]any{
		"id":         id,
		"price":      price,
		"tax":        tax,
		"finalPrice": finalPrice,
	}
}

func floatArg(value any) (float64, bool) {
	switch typed := value.(type) {
	case float64:
		return typed, true
	case float32:
		return float64(typed), true
	case int:
		return float64(typed), true
	case int32:
		return float64(typed), true
	case int64:
		return float64(typed), true
	default:
		return 0, false
	}
}

func publicError(err error) error {
	if errors.Is(err, entity.ErrInvalidID) || errors.Is(err, entity.ErrInvalidPrice) || errors.Is(err, entity.ErrInvalidTax) {
		return err
	}
	log.Printf("graphql order: %v", err)
	return errors.New("internal error")
}
