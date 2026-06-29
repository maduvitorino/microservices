package api

import (
	"github.com/maduvitorino/microservices/shipping/internal/application/core/domain"
	"github.com/maduvitorino/microservices/shipping/internal/ports"
)

type Application struct {
	db ports.DBPort
}

func NewApplication(db ports.DBPort) *Application {
	return &Application{db: db}
}

func (a Application) Create(shipping domain.Shipping) (domain.Shipping, error) {
	shipping.EstimatedDays = shipping.EstimatedDeliveryDays()

	err := a.db.Save(&shipping)
	if err != nil {
		return domain.Shipping{}, err
	}

	return shipping, nil
}
