package repositories

import (
	"database/sql"
	"mrp-system/backend/models"

	"github.com/jmoiron/sqlx"
)

type WarehouseRepository struct {
	db *sqlx.DB
}

func NewWarehouseRepository(db *sqlx.DB) *WarehouseRepository {
	return &WarehouseRepository{db: db}
}

func (r *WarehouseRepository) GetAll() ([]models.WarehouseOperation, error) {
	var ops []models.WarehouseOperation
	query := `SELECT id, nomenclature_code, operation_type, quantity, operation_time, created_at
              FROM WarehouseOperations ORDER BY operation_time DESC`
	err := r.db.Select(&ops, query)
	return ops, err
}

func (r *WarehouseRepository) GetByID(id int) (*models.WarehouseOperation, error) {
	var op models.WarehouseOperation
	query := `SELECT id, nomenclature_code, operation_type, quantity, operation_time, created_at
              FROM WarehouseOperations WHERE id = @p1`
	err := r.db.Get(&op, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &op, err
}

func (r *WarehouseRepository) GetByNomenclatureCode(code string) ([]models.WarehouseOperation, error) {
	var ops []models.WarehouseOperation
	query := `SELECT id, nomenclature_code, operation_type, quantity, operation_time, created_at
              FROM WarehouseOperations WHERE nomenclature_code = @p1 ORDER BY operation_time DESC`
	err := r.db.Select(&ops, query, code)
	return ops, err
}

func (r *WarehouseRepository) GetCurrentStock(code string) (int, error) {
	var stock int
	query := `
        SELECT ISNULL(SUM(CASE WHEN operation_type = 'Поступление' THEN quantity 
                               WHEN operation_type = 'Расход' THEN -quantity 
                               ELSE 0 END), 0)
        FROM WarehouseOperations
        WHERE nomenclature_code = @p1
    `
	err := r.db.Get(&stock, query, code)
	return stock, err
}

func (r *WarehouseRepository) Create(op *models.WarehouseOperation) error {
	query := `INSERT INTO WarehouseOperations (nomenclature_code, operation_type, quantity, operation_time, created_at)
              OUTPUT INSERTED.id
              VALUES (@p1, @p2, @p3, @p4, GETDATE())`
	var insertedID int
	err := r.db.QueryRow(query, op.NomenclatureCode, op.OperationType, op.Quantity, op.OperationTime).Scan(&insertedID)
	if err != nil {
		return err
	}
	op.ID = insertedID
	return nil
}

func (r *WarehouseRepository) Update(op *models.WarehouseOperation) error {
	query := `UPDATE WarehouseOperations
              SET nomenclature_code = @p1, operation_type = @p2, quantity = @p3, operation_time = @p4
              WHERE id = @p5`
	_, err := r.db.Exec(query, op.NomenclatureCode, op.OperationType, op.Quantity, op.OperationTime, op.ID)
	return err
}

func (r *WarehouseRepository) Delete(id int) error {
	_, err := r.db.Exec("DELETE FROM WarehouseOperations WHERE id = @p1", id)
	return err
}
