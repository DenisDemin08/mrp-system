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

	// Установка даты заказа
	if order.OrderDate.IsZero() {
		order.OrderDate = time.Now()
	} else if order.OrderDate.After(time.Now()) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "дата заказа не может быть в будущем"})
		return
	}
	// Проверка требуемой даты
	if order.RequiredDate.IsZero() {
		c.JSON(http.StatusBadRequest, gin.H{"error": "требуемая дата обязательна"})
		return
	}

	err = h.orderRepo.Create(&order)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, order)
}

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

	now := time.Now()
	// Обработка даты создания
	if !order.OrderDate.IsZero() {
		if order.OrderDate.After(now) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "дата заказа не может быть в будущем"})
			return
		}
	} else {
		order.OrderDate = oldOrder.OrderDate
	}
	// Обработка требуемой даты
	if !order.RequiredDate.IsZero() {
		if order.RequiredDate.Before(now) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "требуемая дата не может быть в прошлом"})
			return
		}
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

// calculateRequirement рекурсивно рассчитывает необходимые материалы для покрытия потребности в компоненте code,
// а также возвращает, сколько единиц этого компонента можно произвести из имеющихся материалов.
// Возвращает: (map[код_материала] -> количество, needForComponent int) – сколько материалов нужно и сколько можно произвести компонента.
func (h *OrderHandler) calculateRequirementWithProd(code string, needed int) (map[string]int, int, error) {
	result := make(map[string]int)
	if needed <= 0 {
		return result, 0, nil
	}
	nomencl, err := h.nRepo.GetByCode(code)
	if err != nil || nomencl == nil {
		return nil, 0, fmt.Errorf("компонент %s не найден", code)
	}
	stock, err := h.getStockByCode(code)
	if err != nil {
		return nil, 0, err
	}
	if stock >= needed {
		// Хватает – ничего не нужно, компонент полностью обеспечен
		return result, needed, nil
	}
	deficit := needed - stock
	if nomencl.Type == "материал" {
		// Материал – его нужно добавить
		result[code] = deficit
		return result, 0, nil // произвести из материала нельзя
	}
	// Узел или деталь – разбираем на прямых потомков
	children, err := h.nRepo.GetChildren(code)
	if err != nil {
		return nil, 0, fmt.Errorf("не удалось получить состав для %s: %v", code, err)
	}
	if len(children) == 0 {
		// Конечная деталь без состава – но не материал, значит, её не хватает и произвести нельзя
		result[code] = deficit
		return result, 0, nil
	}
	// Собираем потребности потомков
	childReqs := make(map[string]int)
	// Минимальное возможное производство компонента из материалов = бесконечность, затем ограничим
	maxProducible := deficit
	for childCode, qtyPerUnit := range children {
		childNeeded := deficit * qtyPerUnit
		childMatReqs, childProd, err := h.calculateRequirementWithProd(childCode, childNeeded)
		if err != nil {
			return nil, 0, err
		}
		for mat, qty := range childMatReqs {
			childReqs[mat] += qty
		}
		// Сколько единиц компонента можно произвести из материалов, ограничено производственной возможностью каждого потомка
		possibleForChild := childProd / qtyPerUnit
		if possibleForChild < maxProducible {
			maxProducible = possibleForChild
		}
	}
	// Если maxProducible == 0, то произвести ничего нельзя, дефицит компонента = deficit
	// Иначе часть дефицита может быть покрыта производством
	producible := maxProducible
	remainingDeficit := deficit - producible
	if remainingDeficit > 0 {
		// Для оставшегося дефицита нужно добавить материалы или сам компонент
		if len(childReqs) > 0 {

		}
		// Если нет материалов в childReqs, то добавляем сам компонент как дефицит
		if len(childReqs) == 0 {
			result[code] = remainingDeficit
		}
	}
	// Возвращаем общую карту материалов (пока без коррекции)
	for mat, qty := range childReqs {
		result[mat] += qty
	}
	return result, producible + stock, nil
}

// GetTotalPlanningDetailed возвращает полную потребность по всем компонентам (узлы, детали, материалы)
// с корректным расчётом дефицита (учёт производства из материалов).
func (h *OrderHandler) GetTotalPlanningDetailed(c *gin.Context) {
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
	type ComponentInfo struct {
		TotalRequired   int
		TotalAvailable  int
		TotalProducible int
	}
	compMap := make(map[string]*ComponentInfo)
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
			required := d.Quantity * order.Quantity
			if _, ok := compMap[d.Code]; !ok {
				avail, _ := h.getStockByCode(d.Code)
				compMap[d.Code] = &ComponentInfo{
					TotalRequired:   0,
					TotalAvailable:  avail,
					TotalProducible: 0,
				}
			}
			compMap[d.Code].TotalRequired += required
		}
	}
	// Теперь для каждого компонента вычисляем производственную возможность
	for code, info := range compMap {
		if info.TotalRequired == 0 {
			continue
		}
		// Находим, сколько можно произвести из материалов (снизу вверх)
		_, producible, err := h.calculateRequirementWithProd(code, info.TotalRequired)
		if err == nil {
			info.TotalProducible = producible
		}
	}
	type ComponentDetail struct {
		Code       string `json:"code"`
		Type       string `json:"type"`
		Required   int    `json:"required"`
		Available  int    `json:"available"`
		Producible int    `json:"producible"`
		Deficit    int    `json:"deficit"`
	}
	result := make([]ComponentDetail, 0)
	for code, info := range compMap {
		nomencl, _ := h.nRepo.GetByCode(code)
		typ := "компонент"
		if nomencl != nil {
			typ = nomencl.Type
		}
		deficit := info.TotalRequired - info.TotalAvailable - info.TotalProducible
		if deficit < 0 {
			deficit = 0
		}
		result = append(result, ComponentDetail{
			Code:       code,
			Type:       typ,
			Required:   info.TotalRequired,
			Available:  info.TotalAvailable,
			Producible: info.TotalProducible,
			Deficit:    deficit,
		})
	}
	c.JSON(http.StatusOK, result)
}
