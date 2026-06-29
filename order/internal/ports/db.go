package ports

import "github.com/maduvitorino/microservices/order/internal/application/core/domain"

type DBPort interface {
	Get(id string) (domain.Order, error)
	Save(*domain.Order) error
	Update(*domain.Order) error
	GetMissingStockItems(productCodes []string) ([]string, error)
}
