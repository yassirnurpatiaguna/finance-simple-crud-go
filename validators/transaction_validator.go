package validators

import (
	"errors"
	"finance-api-go/models"
)

func ValidateTransaction(tx *models.Transaction) error {

	if tx.Type == "" {
		return errors.New("type is required")
	}

	if tx.Amount <= 0 {
		return errors.New("amount must be greater than zero")
	}

	if tx.TransactionDate.IsZero() {
		return errors.New("transaction_date is required")
	}

	return nil
}
