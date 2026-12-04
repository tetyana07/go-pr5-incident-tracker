package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"

	_ "incident-tracker/docs"
	"incident-tracker/handler"
	"incident-tracker/middleware"
	"incident-tracker/models"
)

func main() {
	fmt.Println("=== Трекер технічних інцидентів (Incident Tracker API) ===")

	host := getEnv("DB_HOST", "localhost")
	port := getEnv("DB_PORT", "5432")
	user := getEnv("DB_USER", "postgres")
	password := getEnv("DB_PASSWORD", "0807")
	dbName := getEnv("DB_NAME", "postgres")
	jwtSecret := getEnv("JWT_SECRET", "dev-secret-change-me")

	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable",
		host, user, password, dbName, port)
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("не вдалося підключитися до PostgreSQL: ", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		log.Fatal(err)
	}
	if err := sqlDB.Ping(); err != nil {
		log.Fatal("PostgreSQL не відповідає: ", err)
	}
	fmt.Printf("[GORM] Connected to PostgreSQL successfully (host=%s:%s, db=%s)\n", host, port, dbName)

	// авто-міграція таблиць
	if err := db.AutoMigrate(&models.User{}, &models.Incident{}); err != nil {
		log.Fatal("помилка міграції: ", err)
	}
	fmt.Println("[GORM] Auto-migration completed: 'users', 'incidents' tables are up to date.")

	h := &handler.Handler{DB: db, JWTSecret: jwtSecret}

	r := gin.Default()
	_ = r.SetTrustedProxies(nil)

	v1 := r.Group("/api/v1")
	{

		v1.POST("/auth/register", h.RegisterHandler)
		v1.POST("/auth/login", h.LoginHandler)
		v1.GET("/incidents", h.ListIncidentsHandler)
		v1.GET("/incidents/:id", h.GetIncidentHandler)

		protected := v1.Group("/incidents")
		protected.Use(middleware.AuthMiddleware(jwtSecret))
		{
			protected.POST("", h.CreateIncidentHandler)
			protected.PATCH("/:id/status", h.UpdateStatusHandler)
			protected.DELETE("/:id", h.DeleteIncidentHandler)
		}
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	fmt.Println("[СЕРВЕР] Сервіс успішно запущено на http://localhost:8080")
	fmt.Println("[СЕРВЕР] Swagger UI доступний за адресою: http://localhost:8080/swagger/index.html")
	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
