package routes

import (
	"github.com/gin-gonic/gin"

	"github.com/armin-meh82/todo-api/internal/auth"
	"github.com/armin-meh82/todo-api/internal/todo"
	"github.com/armin-meh82/todo-api/internal/user"
)

func SetupRouter(
	userHandler *user.Handler,
	todoHandler *todo.Handler,
) *gin.Engine {

	r := gin.Default()

	api := r.Group("/api")

	authRoutes := api.Group("/auth")

	authRoutes.POST(
		"/register",
		userHandler.Register,
	)

	authRoutes.POST(
		"/login",
		userHandler.Login,
	)

	todoRoutes := api.Group("/todos")

	todoRoutes.Use(auth.AuthMiddleware())

	todoRoutes.POST(
		"",
		todoHandler.Create,
	)

	todoRoutes.GET(
		"",
		todoHandler.GetAll,
	)

	todoRoutes.GET(
		"/:id",
		todoHandler.GetOne,
	)

	todoRoutes.PATCH(
		"/:id",
		todoHandler.Update,
	)

	todoRoutes.DELETE(
		"/:id",
		todoHandler.Delete,
	)

	return r
}
