package api

import (
	"github.com/maduvitorino/microservices/order/internal/application/core/domain"
	"github.com/maduvitorino/microservices/order/internal/ports"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type Application struct {
	db       ports.DBPort
	payment  ports.PaymentPort
	shipping ports.ShippingPort
}

func NewApplication(db ports.DBPort, payment ports.PaymentPort, shipping ports.ShippingPort) *Application {
	return &Application{
		db:       db,
		payment:  payment,
		shipping: shipping,
	}
}

func (a Application) PlaceOrder(order domain.Order) (domain.Order, error) {
	// 1. Regra de negocio: no maximo 50 itens (somando quantidades).
	var totalItems int32
	productCodes := make([]string, 0, len(order.OrderItems))
	for _, item := range order.OrderItems {
		totalItems += item.Quantity
		productCodes = append(productCodes, item.ProductCode)
	}
	if totalItems > 50 {
		return domain.Order{}, status.Errorf(codes.InvalidArgument, "an order cannot have more than 50 items, got %d", totalItems)
	}

	// 2. Validacao de estoque: todos os itens precisam existir no estoque.
	missing, err := a.db.GetMissingStockItems(productCodes)
	if err != nil {
		return domain.Order{}, err
	}
	if len(missing) > 0 {
		return domain.Order{}, status.Errorf(codes.InvalidArgument, "the following items are not in stock: %v", missing)
	}

	// 3. Persiste o pedido (nasce como "Pending").
	if saveErr := a.db.Save(&order); saveErr != nil {
		return domain.Order{}, saveErr
	}

	// 4. Cobranca: se falhar, cancela o pedido.
	if paymentErr := a.payment.Charge(order); paymentErr != nil {
		order.Status = "Canceled"
		a.db.Update(&order)
		return domain.Order{}, paymentErr
	}

	// 5. Frete: so e chamado apos o pagamento dar certo.
	deliveryDays, shippingErr := a.shipping.CreateShipping(order)
	if shippingErr != nil {
		order.Status = "Canceled"
		a.db.Update(&order)
		return domain.Order{}, shippingErr
	}
	order.DeliveryDays = deliveryDays

	// 6. Tudo certo: marca como pago.
	order.Status = "Paid"
	if updateErr := a.db.Update(&order); updateErr != nil {
		return domain.Order{}, updateErr
	}

	return order, nil
}
