package web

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

func TestGetOrderEmpty(t *testing.T) {
	router := newTestRouter(t, &fakeRepository{})

	response := do(router, http.MethodGet, "/order", "")
	if response.Code != http.StatusOK {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
	if strings.TrimSpace(response.Body.String()) != "[]" {
		t.Fatalf("body = %s, want []", response.Body)
	}
}

func TestCreateThenList(t *testing.T) {
	router := newTestRouter(t, &fakeRepository{})

	created := do(router, http.MethodPost, "/order", `{"price":10.5,"tax":1.5}`)
	if created.Code != http.StatusCreated {
		t.Fatalf("create status = %d, body = %s", created.Code, created.Body)
	}

	var order createorder.Output
	if err := json.Unmarshal(created.Body.Bytes(), &order); err != nil {
		t.Fatalf("decode create: %v", err)
	}
	if order.FinalPrice != 12 || order.ID == "" {
		t.Fatalf("unexpected order: %+v", order)
	}

	listed := do(router, http.MethodGet, "/order", "")
	var orders []listorders.Output
	if err := json.Unmarshal(listed.Body.Bytes(), &orders); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	if len(orders) != 1 || orders[0].ID != order.ID || orders[0].FinalPrice != 12 {
		t.Fatalf("unexpected list: %+v", orders)
	}
}

func TestCreateInvalidPrice(t *testing.T) {
	router := newTestRouter(t, &fakeRepository{})

	response := do(router, http.MethodPost, "/order", `{"price":0,"tax":1}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, body = %s", response.Code, response.Body)
	}
}

func newTestRouter(t *testing.T, repo *fakeRepository) http.Handler {
	t.Helper()
	handler := NewOrderHandler(createorder.NewCreateOrderUseCase(repo), listorders.NewListOrdersUseCase(repo))
	return NewRouter(handler)
}

func do(handler http.Handler, method, path, body string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	request.Header.Set("Content-Type", "application/json")
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, request)
	return recorder
}
