package models

import "time"

type WarehouseOperation struct {
	ID               int       `db:"id" json:"id"`
	NomenclatureCode string    `db:"nomenclature_code" json:"nomenclatureCode"`
	OperationType    string    `db:"operation_type" json:"operationType"`
	Quantity         int       `db:"quantity" json:"quantity"`
	OperationTime    time.Time `db:"operation_time" json:"operationTime"`
	CreatedAt        time.Time `db:"created_at" json:"createdAt"`
}
