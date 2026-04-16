package repositories

import (
	"database/sql"
	"mrp-system/backend/models"

	"github.com/jmoiron/sqlx"
)

type OrderRepository struct {
	db *sqlx.DB
}

func NewOrderRepository(db *sqlx.DB) *OrderRepository {
	return &OrderRepository{db: db}
}

func (r *OrderRepository) GetAll() ([]models.Order, error) {
	var orders []models.Order
	query := `SELECT id, nomenclature_code, quantity, order_date, required_date, status, created_at, updated_at
              FROM Orders ORDER BY order_date DESC`
	err := r.db.Select(&orders, query)
	return orders, err
}

func (r *OrderRepository) GetByID(id int) (*models.Order, error) {
	var order models.Order
	query := `SELECT id, nomenclature_code, quantity, order_date, required_date, status, created_at, updated_at
              FROM Orders WHERE id = @p1`
	err := r.db.Get(&order, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &order, err
}

func (r *OrderRepository) Create(order *models.Order) error {
	query := `INSERT INTO Orders (nomenclature_code, quantity, order_date, required_date, status, created_at, updated_at)
              OUTPUT INSERTED.id
              VALUES (@p1, @p2, @p3, @p4, @p5, GETDATE(), GETDATE())`
	err := r.db.QueryRow(query, order.NomenclatureCode, order.Quantity, order.OrderDate, order.RequiredDate, order.Status).Scan(&order.ID)
	return err
}

func (r *OrderRepository) Update(order *models.Order) error {
	query := `UPDATE Orders
              SET nomenclature_code = @p1, quantity = @p2, order_date = @p3, required_date = @p4,
                  status = @p5, updated_at = GETDATE()
              WHERE id = @p6`
	_, err := r.db.Exec(query, order.NomenclatureCode, order.Quantity, order.OrderDate, order.RequiredDate, order.Status, order.ID)
	return err
}

func (r *OrderRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM Orders WHERE id = @p1", id)
	return err
}
