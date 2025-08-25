package handlers

import (
	"net/http"
	"todo-api/internal/database"
	"todo-api/internal/models"

	"github.com/gin-gonic/gin"
)

// CreateTodo godoc
// @Summary Create a new todo
// @Description Create a new todo item for authenticated user
// @Tags Todo
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param todo body dtos.TodoRequest true "Todo data"
// @Success 201 {object} dtos.TodoResponse "Todo created successfully"
// @Failure 400 {object} dtos.ErrorResponse "Bad request"
// @Failure 401 {object} dtos.ErrorResponse "Unauthorized"
// @Failure 500 {object} dtos.ErrorResponse "Internal server error"
// @Router /todos [post]
func CreateTodo(c *gin.Context) {
	userID, _ := c.Get("userID") // 从中间件设置的上下文中获取当前用户ID
	var todo models.Todo
	if err := c.ShouldBindJSON(&todo); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	todo.UserID = userID.(uint) // 设置 Todo 属于当前用户
	result := database.DB.Create(&todo)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusCreated, todo)
}

// GetTodos godoc
// @Summary Get all todos
// @Description Get all todos for authenticated user
// @Tags Todo
// @Produce json
// @Security BearerAuth
// @Success 200 {array} dtos.TodoResponse "List of todos"
// @Failure 401 {object} dtos.ErrorResponse "Unauthorized"
// @Failure 500 {object} dtos.ErrorResponse "Internal server error"
// @Router /todos [get]
func GetTodos(c *gin.Context) {
	userID, _ := c.Get("userID")
	var todos []models.Todo
	// 只查找当前用户的 Todos
	result := database.DB.Where("user_id = ?", userID).Find(&todos)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	c.JSON(http.StatusOK, todos)
}

// GetTodo godoc
// @Summary Get a todo by ID
// @Description Get a specific todo by ID for authenticated user
// @Tags Todo
// @Produce json
// @Security BearerAuth
// @Param id path int true "Todo ID"
// @Success 200 {object} dtos.TodoResponse "Todo details"
// @Failure 401 {object} dtos.ErrorResponse "Unauthorized"
// @Failure 404 {object} dtos.ErrorResponse "Todo not found"
// @Router /todos/{id} [get]
func GetTodo(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := c.Param("id")
	var todo models.Todo
	// 确保只能获取属于自己的 Todo
	result := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&todo)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}
	c.JSON(http.StatusOK, todo)
}

// UpdateTodo godoc
// @Summary Update a todo
// @Description Update a specific todo by ID for authenticated user
// @Tags Todo
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Todo ID"
// @Param todo body dtos.TodoRequest true "Updated todo data"
// @Success 200 {object} dtos.TodoResponse "Todo updated successfully"
// @Failure 400 {object} dtos.ErrorResponse "Bad request"
// @Failure 401 {object} dtos.ErrorResponse "Unauthorized"
// @Failure 404 {object} dtos.ErrorResponse "Todo not found"
// @Router /todos/{id} [put]
func UpdateTodo(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := c.Param("id")
	var todo models.Todo
	// 先确认此 Todo 存在且属于当前用户
	result := database.DB.Where("id = ? AND user_id = ?", id, userID).First(&todo)
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}
	// 绑定更新数据
	var updateData models.Todo
	if err := c.ShouldBindJSON(&updateData); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
	}
	// 更新字段
	database.DB.Model(&todo).Updates(updateData)
	c.JSON(http.StatusOK, todo)
}

// DeleteTodo godoc
// @Summary Delete a todo
// @Description Delete a specific todo by ID for authenticated user
// @Tags Todo
// @Security BearerAuth
// @Param id path int true "Todo ID"
// @Success 204 "Todo deleted successfully"
// @Failure 401 {object} dtos.ErrorResponse "Unauthorized"
// @Failure 404 {object} dtos.ErrorResponse "Todo not found"
// @Failure 500 {object} dtos.ErrorResponse "Internal server error"
// @Router /todos/{id} [delete]
func DeleteTodo(c *gin.Context) {
	userID, _ := c.Get("userID")
	id := c.Param("id")
	// 确保只能删除属于自己的 Todo
	result := database.DB.Where("id = ? AND user_id = ?", id, userID).Delete(&models.Todo{})
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}
	if result.RowsAffected == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Todo not found"})
		return
	}
	c.Status(http.StatusNoContent)
}
