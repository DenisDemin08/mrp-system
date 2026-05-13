package repositories

import (
	"database/sql"
	"fmt"
	"mrp-system/backend/models"

	"github.com/jmoiron/sqlx"
)

type NomenclatureRepository struct {
	db *sqlx.DB
}

func NewNomenclatureRepository(db *sqlx.DB) *NomenclatureRepository {
	return &NomenclatureRepository{db: db}
}

// GetAll возвращает все записи
func (r *NomenclatureRepository) GetAll() ([]models.Nomenclature, error) {
	var items []models.Nomenclature
	query := `SELECT id, code, name, parentcode, type, unit, quantity, price, manufacturing_time, created_at, updated_at
              FROM Nomenclature ORDER BY parentcode, code`
	err := r.db.Select(&items, query)
	return items, err
}

// GetByID возвращает запись по id
func (r *NomenclatureRepository) GetByID(id int) (*models.Nomenclature, error) {
	var item models.Nomenclature
	query := `SELECT id, code, name, parentcode, type, unit, quantity, price, manufacturing_time, created_at, updated_at
              FROM Nomenclature WHERE id = @p1`
	err := r.db.Get(&item, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &item, err
}

// GetByCode возвращает запись по уникальному коду
func (r *NomenclatureRepository) GetByCode(code string) (*models.Nomenclature, error) {
	var item models.Nomenclature
	query := `SELECT id, code, name, parentcode, type, unit, quantity, price, manufacturing_time, created_at, updated_at
              FROM Nomenclature WHERE code = @p1`
	err := r.db.Get(&item, query, code)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &item, err
}

// Create добавляет новую запись
func (r *NomenclatureRepository) Create(item *models.Nomenclature) error {
	query := `INSERT INTO Nomenclature (code, name, parentcode, type, unit, quantity, price, manufacturing_time, created_at, updated_at)
              OUTPUT INSERTED.id
              VALUES (@p1, @p2, @p3, @p4, @p5, @p6, @p7, @p8, GETDATE(), GETDATE())`
	err := r.db.QueryRow(query, item.Code, item.Name, item.ParentCode, item.Type, item.Unit, item.Quantity, item.Price, item.ManufacturingTime).Scan(&item.ID)
	return err
}

// Update обновляет запись
func (r *NomenclatureRepository) Update(item *models.Nomenclature) error {
	existing, err := r.GetByID(item.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return sql.ErrNoRows
	}
	if existing.Code != item.Code {
		return fmt.Errorf("cannot change code of existing item")
	}
	query := `UPDATE Nomenclature 
              SET name = @p1, parentcode = @p2, type = @p3, unit = @p4, quantity = @p5, price = @p6, 
                  manufacturing_time = @p7, updated_at = GETDATE()
              WHERE id = @p8`
	_, err = r.db.Exec(query, item.Name, item.ParentCode, item.Type, item.Unit, item.Quantity, item.Price, item.ManufacturingTime, item.ID)
	return err
}

// Delete удаляет запись и всех потомков
func (r *NomenclatureRepository) Delete(id int) error {
	tx, err := r.db.Beginx()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var code string
	err = tx.Get(&code, "SELECT code FROM Nomenclature WHERE id = @p1", id)
	if err != nil {
		return err
	}
	deleteQuery := `
        WITH descendants AS (
            SELECT id, code FROM Nomenclature WHERE code = @p1
            UNION ALL
            SELECT n.id, n.code FROM Nomenclature n
            INNER JOIN descendants d ON n.parentcode = d.code
        )
        DELETE FROM Nomenclature WHERE id IN (SELECT id FROM descendants)
    `
	_, err = tx.Exec(deleteQuery, code)
	if err != nil {
		return err
	}
	return tx.Commit()
}

// GetDescendants возвращает всех потомков
func (r *NomenclatureRepository) GetDescendants(code string) ([]models.Nomenclature, error) {
	var items []models.Nomenclature
	query := `
        WITH descendants AS (
            SELECT id, code, name, parentcode, type, unit, quantity, price, manufacturing_time, created_at, updated_at
            FROM Nomenclature WHERE code = @p1
            UNION ALL
            SELECT n.id, n.code, n.name, n.parentcode, n.type, n.unit, n.quantity, n.price, n.manufacturing_time, n.created_at, n.updated_at
            FROM Nomenclature n
            INNER JOIN descendants d ON n.parentcode = d.code
        )
        SELECT * FROM descendants
    `
	err := r.db.Select(&items, query, code)
	return items, err
}

// GetChildren возвращает map[код_ребенка] -> количество на единицу родителя
func (r *NomenclatureRepository) GetChildren(parentCode string) (map[string]int, error) {
	var children []struct {
		Code     string `db:"code"`
		Quantity int    `db:"quantity"`
	}
	query := `
        SELECT code, quantity
        FROM Nomenclature
        WHERE parentcode = @parentCode
    `
	err := r.db.Select(&children, query, sql.Named("parentCode", parentCode))
	if err != nil {
		return nil, err
	}
	result := make(map[string]int)
	for _, child := range children {
		result[child.Code] = child.Quantity
	}
	return result, nil
}
