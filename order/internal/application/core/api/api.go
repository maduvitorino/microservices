package api

import (
	"github.com/maduvitorino/microservices/order/internal/application/core/domain"
	"github.com/maduvitorino/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db      ports.DBPort
	payment ports.PaymentPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort) *Application {
	return &Application{
		db:      db,
		payment: payment,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	var totalItems int32
	for _, item := range order.OrderItems {
		totalItems += item.Quantity
	}
	if totalItems > 50 {
		return domain.Order{}, status.Errorf(codes.InvalidArgument, "an order cannot have more than 50 items, got %d", totalItems)
	}

	err := a.db.Save(&order)
	if err != nil {
		return domain.Order{}, err
	}

	paymentErr := a.payment.Charge(order)
	if paymentErr != nil {
		order.Status = "Canceled"
		a.db.Update(&order)
		return domain.Order{}, paymentErr
	}

	order.Status = "Paid"
	if updateErr := a.db.Update(&order); updateErr != nil {
		return domain.Order{}, updateErr
	}

	return order, nil
}
