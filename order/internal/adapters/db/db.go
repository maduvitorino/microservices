package db

import (
	"fmt"

	"github.com/maduvitorino/microservices/order/internal/application/core/domain"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

type Order struct {
	gorm.Model
	CustomerID int64
	Status     string
	OrderItems []OrderItem
}

type OrderItem struct {
	gorm.Model
	ProductCode string
	UnitPrice   float32
	Quantity    int32
	OrderID     uint
}

type Stock struct {
	gorm.Model
	ProductCode string `gorm:"size:191;uniqueIndex"`
	Name        string
}

type Adapter struct {
	db *gorm.DB
}

func NewAdapter(dataSourceURL string) (*Adapter, error) {
	db, openErr := gorm.Open(mysql.Open(dataSourceURL), &gorm.Config{})
	if openErr != nil {
		return nil, fmt.Errorf("db connection error: %v", openErr)
	}

	err := db.AutoMigrate(&Order{}, OrderItem{}, &Stock{})
	if err != nil {
		return nil, fmt.Errorf("db migration error: %v", err)
	}

	seedStock(db)

	return &Adapter{db: db}, nil
}

// seedStock cadastra alguns itens de estoque na primeira execucao,
// caso a tabela ainda esteja vazia.
func seedStock(db *gorm.DB) {
	var count int64
	db.Model(&Stock{}).Count(&count)
	if count > 0 {
		return
	}
	db.Create(&[]Stock{
		{ProductCode: "P1", Name: "Camiseta"},
		{ProductCode: "P2", Name: "Calca"},
		{ProductCode: "P3", Name: "Tenis"},
		{ProductCode: "P4", Name: "Bone"},
		{ProductCode: "P5", Name: "Meia"},
	})
}

func (a Adapter) Get(id string) (domain.Order, error) {
	var orderEntity Order
	res := a.db.First(&orderEntity, id)

	var orderItems []domain.OrderItem
	for _, orderItem := range orderEntity.OrderItems {
		orderItems = append(orderItems, domain.OrderItem{
			ProductCode: orderItem.ProductCode,
			UnitPrice:   orderItem.UnitPrice,
			Quantity:    orderItem.Quantity,
		})
	}

	order := domain.Order{
		ID:         int64(orderEntity.ID),
		CustomerID: orderEntity.CustomerID,
		Status:     orderEntity.Status,
		OrderItems: orderItems,
		CreatedAt:  orderEntity.CreatedAt.UnixNano(),
	}

	return order, res.Error
}

func (a Adapter) Save(order *domain.Order) error {
	var orderItems []OrderItem
	for _, orderItem := range order.OrderItems {
		orderItems = append(orderItems, OrderItem{
			ProductCode: orderItem.ProductCode,
			UnitPrice:   orderItem.UnitPrice,
			Quantity:    orderItem.Quantity,
		})
	}

	orderModel := Order{
		CustomerID: order.CustomerID,
		Status:     order.Status,
		OrderItems: orderItems,
	}

	res := a.db.Create(&orderModel)
	if res.Error == nil {
		order.ID = int64(orderModel.ID)
	}

	return res.Error
}

func (a Adapter) Update(order *domain.Order) error {
	res := a.db.Model(&Order{}).Where("id = ?", order.ID).Update("status", order.Status)
	return res.Error
}

// GetMissingStockItems recebe uma lista de codigos de produto e retorna
// quais deles NAO existem na tabela de estoque.
func (a Adapter) GetMissingStockItems(productCodes []string) ([]string, error) {
	var existing []string
	res := a.db.Model(&Stock{}).Where("product_code IN ?", productCodes).Pluck("product_code", &existing)
	if res.Error != nil {
		return nil, res.Error
	}

	existingSet := make(map[string]bool)
	for _, code := range existing {
		existingSet[code] = true
	}

	var missing []string
	for _, code := range productCodes {
		if !existingSet[code] {
			missing = append(missing, code)
		}
	}

	return missing, nil
}
