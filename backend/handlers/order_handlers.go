package handlers

import (
	"fmt"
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
	op := models.WarehouseOperation{
		NomenclatureCode: code,
		OperationType:    "Расход",
		Quantity:         quantity,
		OperationTime:    time.Now(),
	}
	return h.warehouseRepo.Create(&op)
}

// coverRequirement рекурсивно покрывает потребность в компоненте code.
// Сначала проверяет остаток самого компонента. Если хватает – списывает.
// Если не хватает – списывает то, что есть, а недостающее покрывает прямыми потомками.
// Материалы считаются критичными – заказ невыполним.
func (h *OrderHandler) coverRequirement(code string, needed int) error {
	if needed <= 0 {
		return nil
	}
	// Информация о номенклатуре
	nomencl, err := h.nRepo.GetByCode(code)
	if err != nil || nomencl == nil {
		return fmt.Errorf("компонент %s не найден", code)
	}
	if nomencl.Type == "материал" {
		return fmt.Errorf("недостаточно материалов: %s требуется %d шт., материалы не подлежат списанию", code, needed)
	}
	stock, err := h.getStockByCode(code)
	if err != nil {
		return err
	}
	if stock >= needed {
		// достаточно – списываем сразу
		return h.createExpense(code, needed)
	}
	// Не хватает: списываем то, что есть
	if stock > 0 {
		if err := h.createExpense(code, stock); err != nil {
			return err
		}
	}
	deficit := needed - stock
	// Разбираем на прямых потомков
	children, err := h.nRepo.GetChildren(code)
	if err != nil {
		return fmt.Errorf("не удалось получить состав для %s: %v", code, err)
	}
	if len(children) == 0 {
		// У компонента нет детей – значит, это конечная деталь, но её не хватает
		return fmt.Errorf("недостаточно детали %s: требуется %d шт., а на складе только %d", code, needed, stock)
	}
	// Для каждого потомка покрываем потребность: количество потомка = дефицит * количество на единицу родителя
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

// GetPlanning возвращает список открытых заказов c расчетом всех необходимых компонентов
func (h *OrderHandler) GetPlanning(c *gin.Context) {
	orders, err := h.orderRepo.GetAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// Открытые заказы
	openOrders := make([]models.Order, 0)
	for _, o := range orders {
		if o.Status == "Открыт" {
			openOrders = append(openOrders, o)
		}
	}

	// Текущие остатки всех номенклатур
	stocks, err := h.warehouseRepo.GetAllStocks()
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

	type ComponentReq struct {
		Code      string `json:"code"`
		Type      string `json:"type"`
		Required  int    `json:"required"`
		Available int    `json:"available"`
		Deficit   int    `json:"deficit"`
	}
	type OrderPlan struct {
		OrderID    int            `json:"orderId"`
		OrderCode  string         `json:"orderCode"`
		OrderQty   int            `json:"orderQty"`
		Components []ComponentReq `json:"components"`
	}

	result := make([]OrderPlan, 0)
	for _, order := range openOrders {
		// Получаем всех потомков (включая само изделие)
		descendants, err := h.nRepo.GetDescendants(order.NomenclatureCode)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}

		// Собираем потребности (код -> общее количество)
		reqMap := make(map[string]int)
		typeMap := make(map[string]string)
		for _, d := range descendants {
			// Пропускаем само изделие
			if d.Code == order.NomenclatureCode {
				continue
			}
			reqMap[d.Code] += d.Quantity * order.Quantity
			typeMap[d.Code] = d.Type
		}

		// Формируем список компонентов
		compList := make([]ComponentReq, 0)
		for code, required := range reqMap {
			available := stockMap[code]
			deficit := required - available
			if deficit < 0 {
				deficit = 0
			}
			compList = append(compList, ComponentReq{
				Code:      code,
				Type:      typeMap[code],
				Required:  required,
				Available: available,
				Deficit:   deficit,
			})
		}

		result = append(result, OrderPlan{
			OrderID:    order.ID,
			OrderCode:  order.NomenclatureCode,
			OrderQty:   order.Quantity,
			Components: compList,
		})
	}
	c.JSON(http.StatusOK, result)
}
