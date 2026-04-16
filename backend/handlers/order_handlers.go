package handlers

import (
	"net/http"
	"strconv"
	"time"

	"mrp-system/backend/models"
	"mrp-system/backend/repositories"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderRepo     *repositories.OrderRepository
	nRepo         *repositories.NomenclatureRepository
	warehouseRepo *repositories.WarehouseRepository
}

func NewOrderHandler(orderRepo *repositories.OrderRepository, nRepo *repositories.NomenclatureRepository, warehouseRepo *repositories.WarehouseRepository) *OrderHandler {
	return &OrderHandler{
		orderRepo:     orderRepo,
		nRepo:         nRepo,
		warehouseRepo: warehouseRepo,
	}
}

// вспомогательная функция для получения остатка по коду из GetAllStocks
func (h *OrderHandler) getStockByCode(code string) (int, error) {
	stocks, err := h.warehouseRepo.GetAllStocks()
	if err != nil {
		return 0, err
	}
	for _, stock := range stocks {
		if stock["code"] == code {
			switch v := stock["quantity"].(type) {
			case int:
				return v, nil
			case int64:
				return int(v), nil
			case float64:
				return int(v), nil
			default:
				return 0, nil
			}
		}
	}
	return 0, nil
}

// GetAll обрабатывает GET /api/orders
func (h *OrderHandler) GetAll(c *gin.Context) {
	orders, err := h.orderRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

// GetOne обрабатывает GET /api/orders/:id
func (h *OrderHandler) GetOne(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	order, err := h.orderRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if order == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}
	c.JSON(http.StatusOK, order)
}

// Create обрабатывает POST /api/orders
func (h *OrderHandler) Create(c *gin.Context) {
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	// Проверяем существование и тип номенклатуры
	nomencl, err := h.nRepo.GetByCode(order.NomenclatureCode)
	if err != nil || nomencl == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomenclature code does not exist"})
		return
	}
	if nomencl.Type == "материал" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot order materials"})
		return
	}
	// Проверяем остаток на складе (только если заказ открыт)
	if order.Status == "Открыт" {
		stock, err := h.getStockByCode(order.NomenclatureCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if stock < order.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient stock on warehouse"})
			return
		}
	}
	if order.OrderDate.IsZero() {
		order.OrderDate = time.Now()
	}
	err = h.orderRepo.Create(&order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, order)
}

// Update обрабатывает PUT /api/orders/:id
func (h *OrderHandler) Update(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	var order models.Order
	if err := c.ShouldBindJSON(&order); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	order.ID = id

	// Получаем старый заказ для сравнения статуса
	oldOrder, err := h.orderRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if oldOrder == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	// Проверка номенклатуры
	nomencl, err := h.nRepo.GetByCode(order.NomenclatureCode)
	if err != nil || nomencl == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomenclature code does not exist"})
		return
	}
	if nomencl.Type == "материал" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot order materials"})
		return
	}

	// Если статус меняется с "Открыт" на "Закрыт" – списываем со склада
	if oldOrder.Status == "Открыт" && order.Status == "Закрыт" {
		stock, err := h.getStockByCode(order.NomenclatureCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		if stock < order.Quantity {
			c.JSON(http.StatusBadRequest, gin.H{"error": "insufficient stock for closing order"})
			return
		}
		// Создаём операцию расхода
		op := models.WarehouseOperation{
			NomenclatureCode: order.NomenclatureCode,
			OperationType:    "Расход",
			Quantity:         order.Quantity,
			OperationTime:    time.Now(),
		}
		if err := h.warehouseRepo.Create(&op); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
	} else if oldOrder.Status == "Закрыт" && order.Status == "Открыт" {
		// Если меняем обратно – запретим
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot reopen a closed order"})
		return
	}

	err = h.orderRepo.Update(&order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, order)
}

// Delete обрабатывает DELETE /api/orders/:id
func (h *OrderHandler) Delete(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid id"})
		return
	}
	err = h.orderRepo.Delete(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusNoContent, nil)
}
