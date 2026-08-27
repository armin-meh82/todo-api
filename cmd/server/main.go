package main

import (
	"log"

	"github.com/joho/godotenv"

	"github.com/armin-meh82/todo-api/internal/db"
	"github.com/armin-meh82/todo-api/internal/todo"
	"github.com/armin-meh82/todo-api/internal/user"
	"github.com/armin-meh82/todo-api/models"
	"github.com/armin-meh82/todo-api/routes"
)

func main() {

	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	db, err := database.Connect()

	if err != nil {
		log.Fatal("database connection failed:", err)
	}

	err = db.AutoMigrate(
		&models.User{},
		&models.Todo{},
	)

	if err != nil {
		log.Fatal("migration failed:", err)
	}

	userRepository := user.NewRepository(db)
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	todoRepository := todo.NewRepository(db)
	todoService := todo.NewService(todoRepository)
	todoHandler := todo.NewHandler(todoService)

	r := routes.SetupRouter(
		userHandler,
		todoHandler,
	)

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}