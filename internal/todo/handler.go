package todo

import (
	"net/http"
	"strconv"

	"github.com/armin-meh82/todo-api/internal/apperrors"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

// GetOne
// @Summary Get a todo
// @Description Returns a specific todo belonging to the authenticated user.
// @Tags Todos
// @Security BearerAuth
// @Produce json
// @Param id path int true "Todo ID"
// @Success 200 {object} TodoResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 401 {object} apperrors.ErrorResponse
// @Failure 403 {object} apperrors.ErrorResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Failure 500 {object} apperrors.ErrorResponse
// @Router /api/todos/{id} [get]
func getUserID(c *gin.Context) (uint, bool) {
	value, exists := c.Get("userID")

	if !exists {
		return 0, false
	}

	userID, ok := value.(uint)

	return userID, ok
}

// Create
// @Summary Create a todo
// @Description Creates a new todo for the authenticated user.
// @Tags Todos
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param request body CreateTodoRequest true "Create todo request"
// @Success 201 {object} TodoResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 401 {object} apperrors.ErrorResponse
// @Failure 500 {object} apperrors.ErrorResponse
// @Router /api/todos [post]
func (h *Handler) Create(c *gin.Context) {
	userID, ok := getUserID(c)

	if !ok {
		apperrors.Handle(c, apperrors.ErrUnauthorized)
		return
	}

	var req CreateTodoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Handle(c, apperrors.ErrInvalidInput)
		return
	}

	todo, err := h.service.CreateTodo(
		c.Request.Context(),
		userID,
		req,
	)

	if err != nil {
		apperrors.Handle(c, err)
		return
	}

	response := ToTodoResponse(todo)

	c.JSON(http.StatusCreated, response)
}

// GetAll
// @Summary Get all todos
// @Description Returns all todos belonging to the authenticated user.
// @Tags Todos
// @Security BearerAuth
// @Produce json
// @Success 200 {array} TodoResponse
// @Failure 401 {object} apperrors.ErrorResponse
// @Failure 500 {object} apperrors.ErrorResponse
// @Router /api/todos [get]
func (h *Handler) GetAll(c *gin.Context) {
	userID, ok := getUserID(c)

	if !ok {
		apperrors.Handle(c, apperrors.ErrUnauthorized)
		return
	}

	todos, err := h.service.GetTodos(
		c.Request.Context(),
		userID,
	)

	if err != nil {
		apperrors.Handle(c, err)
		return
	}

	response := make(
		[]TodoResponse,
		0,
		len(todos),
	)

	for _, todo := range todos {
		response = append(
			response,
			ToTodoResponse(&todo),
		)
	}

	c.JSON(http.StatusOK, response)
}

// GetOne
// @Summary Get a todo
// @Description Returns a specific todo belonging to the authenticated user.
// @Tags Todos
// @Security BearerAuth
// @Produce json
// @Param id path int true "Todo ID"
// @Success 200 {object} TodoResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 401 {object} apperrors.ErrorResponse
// @Failure 403 {object} apperrors.ErrorResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Failure 500 {object} apperrors.ErrorResponse
// @Router /api/todos/{id} [get]
func (h *Handler) GetOne(c *gin.Context) {
	userID, ok := getUserID(c)

	if !ok {
		apperrors.Handle(c, apperrors.ErrUnauthorized)
		return
	}

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {
		apperrors.Handle(c, apperrors.ErrInvalidInput)
		return
	}

	todo, err := h.service.GetTodo(
		c.Request.Context(),
		uint(id),
		userID,
	)

	if err != nil {
		apperrors.Handle(c, err)
		return
	}

	response := ToTodoResponse(todo)

	c.JSON(http.StatusOK, response)
}

// Update
// @Summary Update a todo
// @Description Updates a todo belonging to the authenticated user.
// @Tags Todos
// @Security BearerAuth
// @Accept json
// @Produce json
// @Param id path int true "Todo ID"
// @Param request body UpdateTodoRequest true "Update todo request"
// @Success 200 {object} TodoResponse
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 401 {object} apperrors.ErrorResponse
// @Failure 403 {object} apperrors.ErrorResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Failure 500 {object} apperrors.ErrorResponse
// @Router /api/todos/{id} [patch]
func (h *Handler) Update(c *gin.Context) {
	userID, ok := getUserID(c)

	if !ok {
		apperrors.Handle(c, apperrors.ErrUnauthorized)
		return
	}

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {
		apperrors.Handle(c, apperrors.ErrInvalidInput)
		return
	}

	var req UpdateTodoRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.Handle(c, apperrors.ErrInvalidInput)
		return
	}

	todo, err := h.service.UpdateTodo(
		c.Request.Context(),
		uint(id),
		userID,
		req,
	)

	if err != nil {
		apperrors.Handle(c, err)
		return
	}

	response := ToTodoResponse(todo)

	c.JSON(http.StatusOK, response)
}

// Delete
// @Summary Delete a todo
// @Description Deletes a todo belonging to the authenticated user.
// @Tags Todos
// @Security BearerAuth
// @Produce json
// @Param id path int true "Todo ID"
// @Success 204
// @Failure 400 {object} apperrors.ErrorResponse
// @Failure 401 {object} apperrors.ErrorResponse
// @Failure 403 {object} apperrors.ErrorResponse
// @Failure 404 {object} apperrors.ErrorResponse
// @Failure 500 {object} apperrors.ErrorResponse
// @Router /api/todos/{id} [delete]
func (h *Handler) Delete(c *gin.Context) {
	userID, ok := getUserID(c)

	if !ok {
		apperrors.Handle(c, apperrors.ErrUnauthorized)
		return
	}

	id, err := strconv.ParseUint(
		c.Param("id"),
		10,
		64,
	)

	if err != nil {
		apperrors.Handle(c, apperrors.ErrInvalidInput)
		return
	}

	err = h.service.DeleteTodo(
		c.Request.Context(),
		uint(id),
		userID,
	)

	if err != nil {
		apperrors.Handle(c, err)
		return
	}

	c.Status(http.StatusNoContent)
}
