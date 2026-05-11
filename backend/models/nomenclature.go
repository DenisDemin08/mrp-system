package models

import "time"

type Nomenclature struct {
    ID                int       `db:"id" json:"id"`
    Code              string    `db:"code" json:"code" binding:"required"`
    Name              string    `db:"name" json:"name"`
    ParentCode        *string   `db:"parentcode" json:"parentCode"`
    Type              string    `db:"type" json:"type" binding:"required"`
    Unit              string    `db:"unit" json:"unit" binding:"required"`
    Quantity          int       `db:"quantity" json:"quantity"`
    Price             float64   `db:"price" json:"price"`
    ManufacturingTime *float64  `db:"manufacturing_time" json:"manufacturingTime"`
    CreatedAt         time.Time `db:"created_at" json:"createdAt"`
    UpdatedAt         time.Time `db:"updated_at" json:"updatedAt"`
}