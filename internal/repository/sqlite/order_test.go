package sqlite

import (
	"database/sql"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/brianvoe/gofakeit"
)

func TestAddOrderSuccessfully(t *testing.T) {
	ID := gofakeit.Int64()

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT CustomerID FROM orders").WithArgs(ID).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO orders").WithArgs(ID).WillReturnResult(sqlmock.NewResult(1, 1))

	repo := OrderRepository{DB: db}
	err = repo.Add(ID)
	if err != nil {
		t.Errorf("Test Order OrderAdd return error: %v", err)
	}
}

func TestAddOrderError(t *testing.T) {
	var ID int64
	ID = 0

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatalf("an error '%s' was not expected when opening a stub database connection", err)
	}
	defer db.Close()

	mock.ExpectQuery("SELECT CustomerID FROM orders").WithArgs(ID).WillReturnError(sql.ErrNoRows)
	mock.ExpectExec("INSERT INTO orders").WithArgs(ID).WillReturnResult(sqlmock.NewResult(1, 1))

	repo := OrderRepository{DB: db}
	err = repo.Add(ID)
	if err == nil {
		t.Errorf("Test Order OrderAdd return nil")
	}
}
