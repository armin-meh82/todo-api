package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/armin-meh82/todo-api/internal/config"
	"github.com/armin-meh82/todo-api/internal/db"
	"github.com/armin-meh82/todo-api/internal/todo"
	"github.com/armin-meh82/todo-api/internal/user"
	"github.com/armin-meh82/todo-api/models"
	"github.com/armin-meh82/todo-api/routes"
)

// @title Todo-API GO
// @version v2
// @description A Todo REST API built with Go, Gin, GORM and PostgreSQL.
// @description This API provides user authentication with JWT and CRUD operations for user-owned todos.
// @contact.name   ali.s
// @contact.email  meha44543@gmail.com

// @host localhost:8080
// @BasePath /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Enter your JWT token with the Bearer prefix. Example: Bearer eyJhbGciOiJIUzI1NiIs...
func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	cfg, err := config.Load()

	if err != nil {
		log.Fatal("config loading failed:", err)
	}

	database, err := db.Connect(cfg)

	if err != nil {
		log.Fatal("database connection failed:", err)
	}

	if err := database.AutoMigrate(
		&models.User{},
		&models.Todo{},
	); err != nil {
		log.Fatal("migration failed:", err)
	}

	userRepository := user.NewRepository(database)

	userService := user.NewService(
		userRepository,
		cfg.JWTSecret,
	)

	userHandler := user.NewHandler(
		userService,
	)

	todoRepository := todo.NewRepository(database)

	todoService := todo.NewService(
		todoRepository,
	)

	todoHandler := todo.NewHandler(
		todoService,
	)

	r := routes.SetupRouter(
		userHandler,
		todoHandler,
		cfg.JWTSecret,
	)

	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatal(err)
	}
}
