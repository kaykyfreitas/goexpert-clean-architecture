package web

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/entity"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/create_order"
	"github.com/kaykyfreitas/goexpert-clean-architecture/internal/usecase/list_orders"
)

type OrderHandler struct {
	create *createorder.CreateOrderUseCase
	list   *listorders.ListOrdersUseCase
}

func NewOrderHandler(create *createorder.CreateOrderUseCase, list *listorders.ListOrdersUseCase) *OrderHandler {
	return &OrderHandler{create: create, list: list}
}

func (h *OrderHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input createorder.Input
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	output, err := h.create.Execute(r.Context(), input)
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, output)
}

func (h *OrderHandler) List(w http.ResponseWriter, r *http.Request) {
	output, err := h.list.Execute(r.Context())
	if err != nil {
		writeUseCaseError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, output)
}

func writeUseCaseError(w http.ResponseWriter, err error) {
	if errors.Is(err, entity.ErrInvalidID) || errors.Is(err, entity.ErrInvalidPrice) || errors.Is(err, entity.ErrInvalidTax) {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	http.Error(w, "internal server error", http.StatusInternalServerError)
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
