package handlers

import (
	"fmt"
	"net/http"
	"sort"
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

// Список кодов, на которые нельзя создавать заказы (покупные детали и материалы)
var forbiddenCodes = map[string]bool{
	"011": true, // Крышка (покупная)
	"012": true, // Кнопка (покупная)
	"003": true, // Плата управления (покупная)
	"004": true, // Кабель micro-USB (покупной)
	// при необходимости добавьте другие
}

func NewOrderHandler(orderRepo *repositories.OrderRepository, nRepo *repositories.NomenclatureRepository, warehouseRepo *repositories.WarehouseRepository) *OrderHandler {
	return &OrderHandler{
		orderRepo:     orderRepo,
		nRepo:         nRepo,
		warehouseRepo: warehouseRepo,
	}
}

// getStockByCode возвращает остаток по коду номенклатуры (через GetAllStocks)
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

// createExpense создаёт операцию расхода
func (h *OrderHandler) createExpense(code string, quantity int) error {
	if quantity <= 0 {
		return nil
	}
	op := models.WarehouseOperation{
		NomenclatureCode: code,
		OperationType:    "Расход",
		Quantity:         quantity,
		OperationTime:    time.Now(),
	}
	return h.warehouseRepo.Create(&op)
}

// coverRequirement рекурсивно покрывает потребность в компоненте code.
func (h *OrderHandler) coverRequirement(code string, needed int) error {
	if needed <= 0 {
		return nil
	}
	nomencl, err := h.nRepo.GetByCode(code)
	if err != nil || nomencl == nil {
		return fmt.Errorf("компонент %s не найден", code)
	}
	stock, err := h.getStockByCode(code)
	if err != nil {
		return err
	}
	if stock >= needed {
		return h.createExpense(code, needed)
	}
	if stock > 0 {
		if err := h.createExpense(code, stock); err != nil {
			return err
		}
	}
	deficit := needed - stock
	if nomencl.Type == "материал" {
		return h.createExpense(code, deficit)
	}
	children, err := h.nRepo.GetChildren(code)
	if err != nil {
		return fmt.Errorf("не удалось получить состав для %s: %v", code, err)
	}
	if len(children) == 0 {
		return fmt.Errorf("недостаточно детали %s: требуется %d шт., а на складе только %d", code, needed, stock)
	}
	for childCode, qtyPerUnit := range children {
		childNeeded := deficit * qtyPerUnit
		if err := h.coverRequirement(childCode, childNeeded); err != nil {
			return err
		}
	}
	return nil
}

// GetAll возвращает все заказы
func (h *OrderHandler) GetAll(c *gin.Context) {
	orders, err := h.orderRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

// GetOne возвращает заказ по ID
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
	nomencl, err := h.nRepo.GetByCode(order.NomenclatureCode)
	if err != nil || nomencl == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomenclature code does not exist"})
		return
	}
	if nomencl.Type == "материал" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot order materials"})
		return
	}
	// Запрет заказов на определённые детали (покупные)
	if forbiddenCodes[order.NomenclatureCode] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot order this item (purchased part)"})
		return
	}
	if order.OrderDate.IsZero() {
		order.OrderDate = time.Now()
	}
	if order.RequiredDate.IsZero() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуемая дата обязательна"})
		return
	}
	if order.RequiredDate.Before(order.OrderDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуемая дата не может быть раньше даты заказа"})
		return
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

	oldOrder, err := h.orderRepo.GetByID(id)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if oldOrder == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "order not found"})
		return
	}

	nomencl, err := h.nRepo.GetByCode(order.NomenclatureCode)
	if err != nil || nomencl == nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "nomenclature code does not exist"})
		return
	}
	if nomencl.Type == "материал" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot order materials"})
		return
	}
	if forbiddenCodes[order.NomenclatureCode] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "cannot order this item (purchased part)"})
		return
	}

	if !order.OrderDate.IsZero() {
		// разрешаем любую дату (проверка на будущее/прошлое убрана)
	} else {
		order.OrderDate = oldOrder.OrderDate
	}
	if !order.RequiredDate.IsZero() {
		if order.RequiredDate.Before(order.OrderDate) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "требуемая дата не может быть раньше даты заказа"})
			return
		}
	} else {
		order.RequiredDate = oldOrder.RequiredDate
	}

	if oldOrder.Status == "Открыт" && order.Status == "Закрыт" {
		if err := h.coverRequirement(order.NomenclatureCode, order.Quantity); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
	} else if oldOrder.Status == "Закрыт" && order.Status == "Открыт" {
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

// GetTotalPlanningDetailed
// GetTotalPlanningDetailed возвращает потребность только в закупаемых компонентах
func (h *OrderHandler) GetTotalPlanningDetailed(c *gin.Context) {
	// Получаем дату из query-параметра
	dateStr := c.Query("date")
	var targetDate time.Time
	var err error
	if dateStr == "" {
		targetDate = time.Now()
	} else {
		targetDate, err = time.Parse("2006-01-02", dateStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid date format, use YYYY-MM-DD"})
			return
		}
	}
	targetDate = targetDate.Truncate(24 * time.Hour)

	// Все открытые заказы
	orders, err := h.orderRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	openOrders := make([]models.Order, 0)
	for _, o := range orders {
		if o.Status == "Открыт" {
			openOrders = append(openOrders, o)
		}
	}
	if len(openOrders) == 0 {
		c.JSON(http.StatusOK, []interface{}{})
		return
	}

	// Остатки на целевую дату
	stocks, err := h.warehouseRepo.GetStocksOnDate(targetDate)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	stockMap := make(map[string]int)
	for _, s := range stocks {
		code, _ := s["code"].(string)
		qty, _ := s["quantity"].(int)
		stockMap[code] = qty
	}

	// Закупаемые компоненты (финальный уровень)
	purchaseCodes := []string{"003", "004", "011", "012", "021", "022"}
	isPurchase := make(map[string]bool)
	for _, code := range purchaseCodes {
		isPurchase[code] = true
	}

	// Потребность (брутто) – только для закупаемых
	gross := make(map[string]int)
	needed := make(map[string]bool)

	for _, order := range openOrders {
		descendants, err := h.nRepo.GetDescendants(order.NomenclatureCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		for _, d := range descendants {
			if d.Code == order.NomenclatureCode {
				continue
			}
			if isPurchase[d.Code] {
				gross[d.Code] += d.Quantity * order.Quantity
				needed[d.Code] = true
			}
		}
	}

	type ComponentDetail struct {
		Code       string `json:"code"`
		Name       string `json:"name"`
		Type       string `json:"type"`
		Required   int    `json:"required"`
		Available  int    `json:"available"`
		Producible int    `json:"producible"` // всегда 0 для закупаемых
		Deficit    int    `json:"deficit"`
	}
	result := make([]ComponentDetail, 0)
	for code := range needed {
		required := gross[code]
		available := stockMap[code]
		deficit := required - available
		if deficit < 0 {
			deficit = 0
		}
		nomencl, _ := h.nRepo.GetByCode(code)
		name := code
		typ := "компонент"
		if nomencl != nil {
			if nomencl.Name != "" {
				name = nomencl.Name
			}
			typ = nomencl.Type
		}
		result = append(result, ComponentDetail{
			Code:       code,
			Name:       name,
			Type:       typ,
			Required:   required,
			Available:  available,
			Producible: 0,
			Deficit:    deficit,
		})
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].Code < result[j].Code
	})
	c.JSON(http.StatusOK, result)
}
