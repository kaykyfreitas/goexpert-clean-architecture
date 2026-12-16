package ordergraphql

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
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
	handler := newTestHandler(t, &fakeRepository{})

	body := postQuery(t, handler, `{"query":"{ ListOrders { id price tax finalPrice } }"}`)
	var response struct {
		Data struct {
			ListOrders []map[string]any `json:"ListOrders"`
		} `json:"data"`
		Errors []any `json:"errors"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		t.Fatalf("decode: %v body=%s", err, body)
	}
	if len(response.Errors) != 0 {
		t.Fatalf("errors: %+v", response.Errors)
	}
	if response.Data.ListOrders == nil || len(response.Data.ListOrders) != 0 {
		t.Fatalf("ListOrders = %#v", response.Data.ListOrders)
	}
}

func TestCreateAndList(t *testing.T) {
	repo := &fakeRepository{}
	handler := newTestHandler(t, repo)

	createdBody := postQuery(t, handler, `{"query":"mutation { createOrder(price: 10.5, tax: 1.5) { id finalPrice } }"}`)
	var created struct {
		Data struct {
			CreateOrder struct {
				ID         string  `json:"id"`
				FinalPrice float64 `json:"finalPrice"`
			} `json:"createOrder"`
		} `json:"data"`
		Errors []any `json:"errors"`
	}
	if err := json.Unmarshal(createdBody, &created); err != nil {
		t.Fatalf("decode create: %v body=%s", err, createdBody)
	}
	if len(created.Errors) != 0 {
		t.Fatalf("create errors: %+v", created.Errors)
	}
	if created.Data.CreateOrder.ID == "" || created.Data.CreateOrder.FinalPrice != 12 {
		t.Fatalf("unexpected create: %+v", created.Data.CreateOrder)
	}

	listedBody := postQuery(t, handler, `{"query":"{ ListOrders { id finalPrice } }"}`)
	var listed struct {
		Data struct {
			ListOrders []struct {
				ID         string  `json:"id"`
				FinalPrice float64 `json:"finalPrice"`
			} `json:"ListOrders"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listedBody, &listed); err != nil {
		t.Fatalf("decode list: %v body=%s", err, listedBody)
	}
	if len(listed.Data.ListOrders) != 1 || listed.Data.ListOrders[0].ID != created.Data.CreateOrder.ID {
		t.Fatalf("unexpected list: %+v", listed.Data.ListOrders)
	}
}

func newTestHandler(t *testing.T, repo *fakeRepository) http.Handler {
	t.Helper()
	handler, err := NewHandler(createorder.NewCreateOrderUseCase(repo), listorders.NewListOrdersUseCase(repo))
	if err != nil {
		t.Fatalf("NewHandler: %v", err)
	}
	return handler
}

func postQuery(t *testing.T, handler http.Handler, body string) []byte {
	t.Helper()
	request := httptest.NewRequest(http.MethodPost, "/query", strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", recorder.Code, recorder.Body)
	}
	return recorder.Body.Bytes()
}
