package sqlite

import (
	"cms/internal/entity"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

type OrderRepository struct {
	DB *sql.DB
}

func NewOrderRepository() *OrderRepository {
	db, err := sql.Open("sqlite", "data/orders.db")
	if err != nil {
		log.Fatal(err)
		return nil
	}
	sqlOrders := `CREATE TABLE IF NOT EXISTS orders (
		CustomerID INTEGER,
		Products TEXT,
		PayType TEXT,
		Address TEXT,
		Delivery TEXT
	);`

	_, err = db.Exec(sqlOrders)
	if err != nil {
		log.Fatal(err)
		return nil
	}
	return &OrderRepository{DB: db}
}

func (repo *OrderRepository) Add(ID int64) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}

	var existingID int64
	checkQuery := `SELECT CustomerID FROM orders WHERE CustomerID = ?`
	err := repo.DB.QueryRow(checkQuery, ID).Scan(&existingID)

	if errors.Is(err, sql.ErrNoRows) {
		insertQuery := `
				INSERT INTO orders (CustomerID)
				VALUES (?)`
		_, err := repo.DB.Exec(insertQuery, ID)
		if err != nil {
			return fmt.Errorf("failed to insert ID %d: %w", ID, err)
		}
		return nil
	}
	return nil
}

func (repo *OrderRepository) SetProduct(ID int64, Product *entity.Product) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}
}

func (repo *OrderRepository) SetProductCount(ID int64, name string, weight, count int) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}
	if name == "" || weight == 0 {
		return fmt.Errorf("name or weight not set!")
	}
	if count == 0 {
		return fmt.Errorf("count not set!")
	}
}

func (repo *OrderRepository) GetProductCount(ID int64, name string, weight int) (int, error) {
	if ID == 0 {
		return 0, fmt.Errorf("ID not set!")
	}
	if name == "" || weight == 0 {
		return 0, fmt.Errorf("name or weight not set!")
	}
}

func (repo *OrderRepository) SetPayType(ID int64, PayType string) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}
	if PayType == "" {
		return fmt.Errorf("PayType not set!")
	}
}

func (repo *OrderRepository) GetPayType(ID int64) (string, error) {
	if ID == 0 {
		return "", fmt.Errorf("ID not set!")
	}
}

func (repo *OrderRepository) SetAddress(ID int64, Address string) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}
	if Address == "" {
		return fmt.Errorf("Address not set!")
	}
}

func (repo *OrderRepository) GetAddress(ID int64) (string, error) {
	if ID == 0 {
		return "", fmt.Errorf("ID not set!")
	}
}

func (repo *OrderRepository) SetDelivery(ID int64, Delivery string) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}
	if Delivery == "" {
		return fmt.Errorf("Delivery not set!")
	}
}

func (repo *OrderRepository) GetDelivery(ID int64) (string, error) {
	if ID == 0 {
		return "", fmt.Errorf("ID not set!")
	}
}

func (repo *OrderRepository) DeleteProduct(ID int64, name string, weight int) error {
	if ID == 0 {
		return fmt.Errorf("ID not set!")
	}
	if name == "" || weight == 0 {
		return fmt.Errorf("name or weight not set!")
	}
	query := `
		SELECT Products 
		FROM orders 
		WHERE CustomerID = ?`
	var jsonBytes []byte

	err := repo.DB.QueryRow(query, ID).Scan(&jsonBytes)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return fmt.Errorf("order for customer %d not found", ID)
		}
		return fmt.Errorf("failed to fetch order %d: %w", ID, err)
	}

	var products map[string]map[int]*entity.Product
	if len(jsonBytes) > 0 {
		if err := json.Unmarshal(jsonBytes, &products); err != nil {
			return fmt.Errorf("failed to unmarshal products for customer %d: %w", ID, err)
		}
	}

	weights, productExists := products[name]
	if !productExists {
		return fmt.Errorf("product category %q not found for customer %d", name, ID)
	}

	if _, weightExists := weights[weight]; !weightExists {
		return fmt.Errorf("weight %d not found under product %q", weight, name)
	}

	delete(weights, weight)

	if len(weights) == 0 {
		delete(products, name)
	}

	updatedJSON, err := json.Marshal(products)
	if err != nil {
		return fmt.Errorf("failed to marshal updated products: %w", err)
	}

	updateQuery := `
		UPDATE orders 
		SET Products = ? 
		WHERE CustomerID = ?`
	if _, err := repo.DB.Exec(updateQuery, string(updatedJSON), ID); err != nil {
		return fmt.Errorf("failed to update order %d after deletion: %w", ID, err)
	}

	return nil
}

func (repo *OrderRepository) Get(ID int64) (*entity.Order, error) {
	if ID == 0 {
		return nil, fmt.Errorf("ID not set!")
	}
	query := `
		SELECT CustomerID, Products, PayType, Address, Delivery 
		FROM orders 
		WHERE CustomerID = ?`

	var (
		order     entity.Order
		jsonBytes []byte
	)

	err := repo.DB.QueryRow(query, ID).Scan(
		&order.UserID,
		&jsonBytes,
		&order.PayType,
		&order.Address,
		&order.Delivery,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, fmt.Errorf("order %d not found", ID)
		}
		return nil, fmt.Errorf("failed to query order %d: %w", ID, err)
	}

	if len(jsonBytes) > 0 {
		var products map[string]map[int]*entity.Product
		if err := json.Unmarshal(jsonBytes, &products); err != nil {
			return nil, fmt.Errorf("failed to unmarshal product list for order %d: %w", ID, err)
		}
		order.Products = products
	}

	return &order, nil
}

func (repo *OrderRepository) List() (map[int64]*entity.Order, error) {
	query := `
		SELECT CustomerID, Products, PayType, Address, Delivery 
		FROM orders`

	rows, err := repo.DB.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to query orders: %w", err)
	}

	orders := make(map[int64]*entity.Order)

	for rows.Next() {
		var (
			order        entity.Order
			jsonProducts []byte
		)

		err := rows.Scan(
			&order.UserID,
			&jsonProducts,
			&order.PayType,
			&order.Address,
			&order.Delivery,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order row: %w", err)
		}

		if len(jsonProducts) > 0 {
			var products map[string]map[int]*entity.Product

			if err := json.Unmarshal(jsonProducts, &products); err != nil {
				return nil, fmt.Errorf("failed to unmarshal products for user %d: %w", order.UserID, err)
			}
			order.Products = products
		}

		orders[order.UserID] = &order
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating order rows: %w", err)
	}

	if len(orders) == 0 {
		return nil, fmt.Errorf("No Items in Database Orders")
	}

	return orders, nil
}
