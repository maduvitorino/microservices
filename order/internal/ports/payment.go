package ports

import "github.com/maduvitorino/microservices/order/internal/application/core/domain"

type PaymentPort interface {
	Charge(order domain.Order) error
}


