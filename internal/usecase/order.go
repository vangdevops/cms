package usecase

import "cms/internal/entity"

type OrderRepository interface {
	Add(ID int64) error
	SetProduct(ID int64, Product *entity.Product) error

	SetProductCount(ID int64, name string, weight, count int) error
	GetProductCount(ID int64, name string, weight int) (int, error)

	SetPayType(ID int64, Paytype string) error
	GetPayType(ID int64) (string, error)

	SetAddress(ID int64, Address string) error
	GetAddress(ID int64) (string, error)

	SetDelivery(ID int64, Delivery string) error
	GetDelivery(ID int64) (string, error)

	DeleteProduct(ID int64, Name string, Weight int) error
	Get(ID int64) (*entity.Order, error)
	List() (map[int64]*entity.Order, error)
}
