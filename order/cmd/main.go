package main

import (
	"log"

	"github.com/maduvitorino/microservices/order/config"
	"github.com/maduvitorino/microservices/order/internal/adapters/db"
	payment_adapter "github.com/maduvitorino/microservices/order/internal/adapters/payment"

	// "github.com/maduvitorino/microservices/order/internal/adapters/rest"
	"github.com/maduvitorino/microservices/order/internal/adapters/grpc"
	"github.com/maduvitorino/microservices/order/internal/application/core/api"
)

func main() {
	dbAdapter, err := db.NewAdapter(config.GetDataSourceURL())
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}

	paymentAdapter, err := payment_adapter.NewAdapter(config.GetPaymentServiceUrl())
	if err != nil {
		log.Fatalf("failed to initialize payment stub: %v", err)
	}

	application := api.NewApplication(dbAdapter, paymentAdapter)
	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
	grpcAdapter.Run()
}
