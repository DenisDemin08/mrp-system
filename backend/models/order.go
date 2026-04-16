package models

import "time"

type Order struct {
    ID               int       `db:"id" json:"id"`
    NomenclatureCode string    `db:"nomenclature_code" json:"nomenclatureCode" binding:"required"`
    Quantity         int       `db:"quantity" json:"quantity" binding:"required,gt=0"`
    OrderDate        time.Time `db:"order_date" json:"orderDate"`
    RequiredDate     time.Time `db:"required_date" json:"requiredDate" binding:"required"`
    Status           string    `db:"status" json:"status" binding:"required,oneof=Открыт Закрыт"`
    CreatedAt        time.Time `db:"created_at" json:"createdAt"`
    UpdatedAt        time.Time `db:"updated_at" json:"updatedAt"`
}