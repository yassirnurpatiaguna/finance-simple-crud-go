package repositories

import (
	"finance-api-go/models"

	"gorm.io/gorm"
)

type TransactionRepository struct {
	DB *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) *TransactionRepository {
	return &TransactionRepository{DB: db}
}

func (r *TransactionRepository) Create(tx *models.Transaction) error {
	return r.DB.Create(tx).Error
}

func (r *TransactionRepository) Find(filter map[string]interface{}, limit int, offset int) ([]models.Transaction, error) {

	var transactions []models.Transaction

	query := r.DB.Model(&models.Transaction{})

	for k, v := range filter {
		query = query.Where(k+" = ?", v)
	}

	err := query.
		Order("transaction_date DESC").
		Limit(limit).
		Offset(offset).
		Find(&transactions).Error

	return transactions, err
}

func (r *TransactionRepository) FindByID(id string) (*models.Transaction, error) {

	var tx models.Transaction

	err := r.DB.First(&tx, "id = ?", id).Error

	return &tx, err
}

func (r *TransactionRepository) Update(id string, data map[string]interface{}) error {

	return r.DB.Model(&models.Transaction{}).
		Where("id = ?", id).
		Updates(data).Error
}

func (r *TransactionRepository) Delete(id string) error {

	return r.DB.Delete(&models.Transaction{}, "id = ?", id).Error
}

func (r *TransactionRepository) Summary() (map[string]float64, error) {

	type Result struct {
		Type  string
		Total float64
	}

	var results []Result

	err := r.DB.
		Model(&models.Transaction{}).
		Select("type, SUM(amount) as total").
		Group("type").
		Scan(&results).Error

	summary := map[string]float64{
		"income":  0,
		"expense": 0,
	}

	for _, r := range results {
		summary[r.Type] = r.Total
	}

	return summary, err
}
