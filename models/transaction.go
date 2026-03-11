package models

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID              uuid.UUID `json:"id" gorm:"type:uuid;default:uuid_generate_v4();primaryKey"`
	Type            string    `json:"type" gorm:"type:varchar(20);not null"`
	Amount          float64   `json:"amount" gorm:"type:numeric(12,2);not null"`
	Description     string    `json:"description"`
	TransactionDate time.Time `json:"transaction_date" gorm:"type:date"`
	CreatedAt       time.Time `json:"created_at" gorm:"autoCreateTime"`
}

func (Transaction) TableName() string {
	return "transactions"
}