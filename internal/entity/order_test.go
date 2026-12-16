package entity

import "testing"

func TestNewOrder(t *testing.T) {
	order, err := NewOrder("id-1", 10.5, 1.5)
	if err != nil {
		t.Fatalf("NewOrder: %v", err)
	}
	if order.ID != "id-1" || order.Price != 10.5 || order.Tax != 1.5 {
		t.Fatalf("unexpected order: %+v", order)
	}
	if order.FinalPrice != 0 {
		t.Fatalf("final price must be calculated explicitly, got %v", order.FinalPrice)
	}
}

func TestNewOrderValidation(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		price   float64
		tax     float64
		wantErr error
	}{
		{name: "empty id", id: "", price: 10, tax: 1, wantErr: ErrInvalidID},
		{name: "zero price", id: "id", price: 0, tax: 1, wantErr: ErrInvalidPrice},
		{name: "negative price", id: "id", price: -1, tax: 1, wantErr: ErrInvalidPrice},
		{name: "zero tax", id: "id", price: 10, tax: 0, wantErr: ErrInvalidTax},
		{name: "negative tax", id: "id", price: 10, tax: -1, wantErr: ErrInvalidTax},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewOrder(tt.id, tt.price, tt.tax)
			if err != tt.wantErr {
				t.Fatalf("got %v, want %v", err, tt.wantErr)
			}
		})
	}
}

func TestCalculateFinalPrice(t *testing.T) {
	order, err := NewOrder("id-1", 10.5, 1.5)
	if err != nil {
		t.Fatalf("NewOrder: %v", err)
	}
	if err := order.CalculateFinalPrice(); err != nil {
		t.Fatalf("CalculateFinalPrice: %v", err)
	}
	if order.FinalPrice != 12 {
		t.Fatalf("final price = %v, want 12", order.FinalPrice)
	}
}
