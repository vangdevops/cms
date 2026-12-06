package memory

import (
	"cms/internal/entity"
	"fmt"
)

type OrderRepository struct {
	orders map[int64]*entity.Order
}

func NewOrderRepository() *OrderRepository {
	return &OrderRepository{
		orders: make(map[int64]*entity.Order, 0),
	}
}

func (repo *OrderRepository) Add(ID int64) error {
	if ID == 0 {
		return fmt.Errorf("ID Not Found!")
	}
	repo.orders[ID] = &entity.Order{UserID: ID}
	return nil
}

func (repo *OrderRepository) SetProduct(ID int64, Product *entity.Product) error {
	if ID == 0 || Product.Name == "" || Product.Weight == 0 {
		return fmt.Errorf("ID or Product Name or Product Weight not set!")
	}
	if repo.orders[ID].Products == nil {
		productmap := make(map[string]map[int]*entity.Product)
		repo.orders[ID].Products = productmap
	}
	_, ok := repo.orders[ID].Products[Product.Name]
	if !ok {
		repo.orders[ID].Products[Product.Name] = make(map[int]*entity.Product)
	}
	repo.orders[ID].Products[Product.Name][Product.Weight] = Product
	return nil
}

func (repo *OrderRepository) SetProductCount(ID int64, name string, weight, count int) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}
	if name == "" || weight == 0 {
		return fmt.Errorf("Product name or weight not set!")
	}
	if count == 0 {
		return fmt.Errorf("Product count not set!")
	}
	repo.orders[ID].Products[name][weight].Count = count
	return nil
}

func (repo *OrderRepository) GetProductCount(ID int64, name string, weight int) (int, error) {
	if ID == 0 {
		return 0, fmt.Errorf("ID not set!")
	}
	if name == "" || weight == 0 {
		return 0, fmt.Errorf("Product name or weight not set!")
	}
	_, exists := repo.orders[ID]
	if !exists {
		return 0, fmt.Errorf("OrderID: '%d' not found", ID)
	}
	_, exists = repo.orders[ID].Products[name][weight]
	if !exists {
		return 0, fmt.Errorf("Product: '%s' with weight '%d' not found!", name, weight)
	}
	count := repo.orders[ID].Products[name][weight].Count
	if count == 0 {
		return 0, fmt.Errorf("Product Count not found!")
	}
	return count, nil
}

func (repo *OrderRepository) SetPayType(ID int64, Paytype string) error {
	if ID == 0 {
		return fmt.Errorf("ID not set")
	}
	if Paytype == "" {
		return fmt.Errorf("PayType not set")
	}
	repo.orders[ID].PayType = Paytype
	return nil
}

func (repo *OrderRepository) GetPayType(ID int64) (string, error) {
	if ID == 0 {
		return "", fmt.Errorf("ID not set")
	}
	_, exists := repo.orders[ID]
	if !exists {
		return "", fmt.Errorf("Order ID: '%d' not found!", ID)
	}
	PayType := repo.orders[ID].PayType
	if PayType == "" {
		return "", fmt.Errorf("PayType not found")
	}
	return PayType, nil
}

func (repo *OrderRepository) SetAddress(ID int64, Address string) error {
	if ID == 0 {
		return fmt.Errorf("ID not set")
	}
	if Address == "" {
		return fmt.Errorf("Address not set")
	}
	_, exists := repo.orders[ID]
	if !exists {
		return fmt.Errorf("Order ID: '%d' not found!", ID)
	}
	repo.orders[ID].Address = Address
	return nil
}

func (repo *OrderRepository) GetAddress(ID int64) (string, error) {
	if ID == 0 {
		return "", fmt.Errorf("ID not set")
	}
	_, exists := repo.orders[ID]
	if !exists {
		return "", fmt.Errorf("Order ID: '%d' not found!", ID)
	}
	Address := repo.orders[ID].Address
	if Address == "" {
		return "", fmt.Errorf("Address not found")
	}
	return Address, nil
}

func (repo *OrderRepository) SetDelivery(ID int64, Delivery string) error {
	if ID == 0 {
		return fmt.Errorf("ID not set")
	}
	if Delivery == "" {
		return fmt.Errorf("Delivery not set")
	}
	_, exists := repo.orders[ID]
	if !exists {
		return fmt.Errorf("Order ID: '%d' not found!", ID)
	}
	repo.orders[ID].Delivery = Delivery
	return nil
}

func (repo *OrderRepository) GetDelivery(ID int64) (string, error) {
	if ID == 0 {
		return "", fmt.Errorf("ID not set")
	}
	_, exists := repo.orders[ID]
	if !exists {
		return "", fmt.Errorf("Order ID: '%d' not found!", ID)
	}
	Delivery := repo.orders[ID].Delivery
	if Delivery == "" {
		return "", fmt.Errorf("Delivery not found")
	}
	return Delivery, nil
}

func (repo *OrderRepository) DeleteProduct(ID int64, Name string, Weight int) error {
	if ID == 0 || Name == "" || Weight == 0 {
		return fmt.Errorf("ID or Name or Weight not set!")
	}
	order, ok := repo.orders[ID]
	if !ok {
		return fmt.Errorf("User %d Not Found!", ID)
	}
	if order.Products == nil {
		return fmt.Errorf("Map Not Found!")
	}
	weights, productExists := order.Products[Name]
	if !productExists {
		return fmt.Errorf("product category %q not found for customer %d", Name, ID)
	}

	if _, weightExists := weights[Weight]; !weightExists {
		return fmt.Errorf("weight %d not found under product %q", Weight, Name)
	}

	delete(weights, Weight)

	if len(weights) == 0 {
		delete(order.Products, Name)
	}
	return nil
}

func (repo *OrderRepository) Get(ID int64) (*entity.Order, error) {
	if ID == 0 {
		return nil, fmt.Errorf("ID not set!")
	}
	order, ok := repo.orders[ID]
	if !ok {
		return nil, fmt.Errorf("Order Not Found")
	}
	return order, nil
}

func (repo *OrderRepository) List() (map[int64]*entity.Order, error) {
	if len(repo.orders) == 0 {
		return nil, fmt.Errorf("No Items in Database Orders")
	}
	return repo.orders, nil
}
