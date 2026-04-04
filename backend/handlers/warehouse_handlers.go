package handlers

import (
	"log"
	"net/http"
	"strconv"
	"time"

	"mrp-system/backend/models"
	"mrp-system/backend/repositories"

	"github.com/gin-gonic/gin"
)

type WarehouseHandler struct {
	repo  *repositories.WarehouseRepository
	nRepo *repositories.NomenclatureRepository
}

func NewWarehouseHandler(repo *repositories.WarehouseRepository, nRepo *repositories.NomenclatureRepository) *WarehouseHandler {
	return &WarehouseHandler{repo: repo, nRepo: nRepo}
}

// GetAll возвращает все операции
func (h *WarehouseHandler) GetAll(c *gin.Context) {
	ops, err := h.repo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ops)
}

// GetOne возвращает одну операцию
func (h *WarehouseHandler) GetOne(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	op, err := h.repo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if op == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "operation not found"})
		return
	}
	c.JSON(http.StatusOK, op)
}

// GetStock возвращает текущий остаток по коду номенклатуры
/*func (h *WarehouseHandler) GetStock(c *gin.Context) {
	code := c.Param("code")
	stock, err := h.repo.GetCurrentStock(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": code, "stock": stock})
}*/

func (h *WarehouseHandler) GetAllStocks(c *gin.Context) {
	stocks, err := h.repo.GetAllStocks()
	if err != nil {
		// Выводим ошибку в консоль сервера
		log.Printf("ERROR in GetAllStocks: %v", err)
		// Возвращаем клиенту понятный текст
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, stocks)
}

// GetOperationsByNomenclature возвращает операции для конкретной номенклатуры
func (h *WarehouseHandler) GetOperationsByNomenclature(c *gin.Context) {
	code := c.Param("code")
	ops, err := h.repo.GetByNomenclatureCode(code)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, ops)
}

// Create создаёт новую операцию
func (h *WarehouseHandler) Create(c *gin.Context) {
	var op models.WarehouseOperation
	if err := c.ShouldBindJSON(&op); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if op.OperationTime.IsZero() {
		op.OperationTime = time.Now()
	}
	if _, err := h.nRepo.GetByCode(op.NomenclatureCode); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomenclature code does not exist"})
		return
	}
	err := h.repo.Create(&op)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, op)
}

// Update обновляет операцию
func (h *WarehouseHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var op models.WarehouseOperation
	if err := c.ShouldBindJSON(&op); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	op.ID = id
	err = h.repo.Update(&op)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, op)
}

// Delete удаляет операцию
func (h *WarehouseHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	err = h.repo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
