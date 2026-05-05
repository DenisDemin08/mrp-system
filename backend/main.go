package main

import (
	"log"
	"net/http"
	"os"

	"mrp-system/backend/db"
	"mrp-system/backend/handlers"
	"mrp-system/backend/repositories"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system env")
	}

	server := os.Getenv("DB_SERVER")
	port := os.Getenv("DB_PORT")
	database := os.Getenv("DB_DATABASE")
	user := os.Getenv("DB_USER")
	password := os.Getenv("DB_PASSWORD")

	if server == "" || database == "" {
		log.Fatal("Database configuration missing: DB_SERVER and DB_DATABASE must be set")
	}

	dbConn, err := db.InitDB(server, port, database, user, password)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer dbConn.Close()

	// Репозитории
	nRepo := repositories.NewNomenclatureRepository(dbConn)
	wRepo := repositories.NewWarehouseRepository(dbConn)
	orderRepo := repositories.NewOrderRepository(dbConn)

	// Обработчики
	nHandler := handlers.NewNomenclatureHandler(nRepo)
	wHandler := handlers.NewWarehouseHandler(wRepo, nRepo)
	orderHandler := handlers.NewOrderHandler(orderRepo, nRepo, wRepo)

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	api := router.Group("/api")
	{
		// Номенклатура
		api.GET("/nomenclature", nHandler.GetAll)
		api.GET("/nomenclature/:id", nHandler.GetOne)
		api.POST("/nomenclature", nHandler.Create)
		api.PUT("/nomenclature/:id", nHandler.Update)
		api.DELETE("/nomenclature/:id", nHandler.Delete)

		// Склад
		api.GET("/warehouse/stocks", wHandler.GetAllStocks)
		api.GET("/warehouse/operations/:code", wHandler.GetOperationsByNomenclature)

		api.GET("/warehouse/:id", wHandler.GetOne)
		api.GET("/warehouse", wHandler.GetAll)
		api.POST("/warehouse", wHandler.Create)
		api.PUT("/warehouse/:id", wHandler.Update)
		api.DELETE("/warehouse/:id", wHandler.Delete)

		// Заказы
		api.GET("/orders", orderHandler.GetAll)
		api.GET("/orders/:id", orderHandler.GetOne)
		api.GET("/orders/total-planning", orderHandler.GetTotalPlanningDetailed)
		api.POST("/orders", orderHandler.Create)
		api.PUT("/orders/:id", orderHandler.Update)
		api.DELETE("/orders/:id", orderHandler.Delete)
	}

	router.GET("/favicon.ico", func(c *gin.Context) {
		c.Status(http.StatusNoContent)
	})
	router.GET("/ping", func(c *gin.Context) {
		c.String(200, "pong")
	})

	portAPI := os.Getenv("API_PORT")
	if portAPI == "" {
		portAPI = "8080"
	}
	log.Printf("Server is running on port %s", portAPI)
	router.Run(":" + portAPI)
}
