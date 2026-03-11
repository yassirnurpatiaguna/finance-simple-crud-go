package services

import (
	"finance-api-go/models"
	"finance-api-go/repositories"
)

type TransactionService struct {
	Repo *repositories.TransactionRepository
}

func NewTransactionService(repo *repositories.TransactionRepository) *TransactionService {
	return &TransactionService{Repo: repo}
}

func (s *TransactionService) Create(tx *models.Transaction) error {

	return s.Repo.Create(tx)
}

func (s *TransactionService) List(params map[string]string) ([]models.Transaction, error) {

	filter := map[string]interface{}{}

	if params["type"] != "" {
		filter["type"] = params["type"]
	}

	page := 1
	limit := 10

	offset := (page - 1) * limit

	return s.Repo.Find(filter, limit, offset)
}

func (s *TransactionService) Detail(id string) (*models.Transaction, error) {

	return s.Repo.FindByID(id)
}

func (s *TransactionService) Update(id string, data map[string]interface{}) error {

	return s.Repo.Update(id, data)
}

func (s *TransactionService) Delete(id string) error {

	return s.Repo.Delete(id)
}

func (s *TransactionService) Summary() (map[string]float64, error) {

	return s.Repo.Summary()
}