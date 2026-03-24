package main

import (
	"log"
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

	repo := repositories.NewNomenclatureRepository(dbConn)
	handler := handlers.NewNomenclatureHandler(repo)

	router := gin.Default()

	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// Регистрируем маршруты API
	api := router.Group("/api")
	{
		api.GET("/nomenclature", handler.GetAll)
		api.GET("/nomenclature/:id", handler.GetOne)
		api.POST("/nomenclature", handler.Create)
		api.PUT("/nomenclature/:id", handler.Update)
		api.DELETE("/nomenclature/:id", handler.Delete)
	}

	router.GET("/favicon.ico", func(c *gin.Context) {
		c.String(200, "")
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
