package domain

import "time"

type ShippingItem struct {
	ProductCode string
	Quantity    int32
}

type Shipping struct {
	ID            int64
	OrderID       int64
	Items         []ShippingItem
	EstimatedDays int32
	CreatedAt     int64
}

func NewShipping(orderID int64, items []ShippingItem) Shipping {
	return Shipping{
		OrderID:   orderID,
		Items:     items,
		CreatedAt: time.Now().Unix(),
	}
}

// EstimatedDeliveryDays calcula o prazo de entrega: minimo de 1 dia,
// somando 1 dia a cada 5 unidades (considerando a quantidade total de itens).
func (s Shipping) EstimatedDeliveryDays() int32 {
	var totalUnits int32
	for _, item := range s.Items {
		totalUnits += item.Quantity
	}
	return 1 + totalUnits/5
}
