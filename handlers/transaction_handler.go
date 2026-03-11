package handlers

import (
	"finance-api-go/models"
	"finance-api-go/services"
	"finance-api-go/utils"
	"finance-api-go/validators"

	"github.com/gofiber/fiber/v2"
)

type TransactionHandler struct {
	Service *services.TransactionService
}

func NewTransactionHandler(s *services.TransactionService) *TransactionHandler {
	return &TransactionHandler{Service: s}
}

func (h *TransactionHandler) Create(c *fiber.Ctx) error {

	tx := new(models.Transaction)

	if err := c.BodyParser(tx); err != nil {
		return utils.Error(c, "invalid request body")
	}

	if err := validators.ValidateTransaction(tx); err != nil {
		return utils.Error(c, err.Error())
	}

	if err := h.Service.Create(tx); err != nil {
		return utils.Error(c, "failed to create transaction")
	}

	return utils.Success(c, tx, "created")
}

func (h *TransactionHandler) List(c *fiber.Ctx) error {

	params := map[string]string{
		"type": c.Query("type"),
	}

	data, err := h.Service.List(params)

	if err != nil {
		return utils.Error(c, "failed to fetch transactions")
	}

	return utils.Success(c, data, "success")
}

func (h *TransactionHandler) Detail(c *fiber.Ctx) error {

	id := c.Params("id")

	data, err := h.Service.Detail(id)

	if err != nil {
		return utils.Error(c, "transaction not found")
	}

	return utils.Success(c, data, "success")
}

func (h *TransactionHandler) Update(c *fiber.Ctx) error {

	id := c.Params("id")

	data := map[string]interface{}{}

	if err := c.BodyParser(&data); err != nil {
		return utils.Error(c, "invalid request body")
	}

	if err := h.Service.Update(id, data); err != nil {
		return utils.Error(c, "failed to update transaction")
	}

	return utils.Success(c, nil, "updated")
}

func (h *TransactionHandler) Delete(c *fiber.Ctx) error {

	id := c.Params("id")

	if err := h.Service.Delete(id); err != nil {
		return utils.Error(c, "failed to delete transaction")
	}

	return utils.Success(c, nil, "deleted")
}

func (h *TransactionHandler) Summary(c *fiber.Ctx) error {

	data, err := h.Service.Summary()

	if err != nil {
		return utils.Error(c, "failed to fetch summary")
	}

	return utils.Success(c, data, "success")
}
