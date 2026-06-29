package grpc

import (
	"context"

	"github.com/maduvitorino/microservices-proto/golang/shipping"
	"github.com/maduvitorino/microservices/shipping/internal/application/core/domain"
)

func (a Adapter) Create(ctx context.Context, request *shipping.CreateShippingRequest) (*shipping.CreateShippingResponse, error) {
	var items []domain.ShippingItem
	for _, item := range request.Items {
		items = append(items, domain.ShippingItem{
			ProductCode: item.ProductCode,
			Quantity:    item.Quantity,
		})
	}

	newShipping := domain.NewShipping(request.OrderId, items)
	result, err := a.api.Create(newShipping)
	if err != nil {
		return nil, err
	}

	return &shipping.CreateShippingResponse{
		ShippingId:    result.ID,
		EstimatedDays: result.EstimatedDays,
	}, nil
}
