package dtos

// TodoRequest 创建或更新待办事项请求
type TodoRequest struct {
	Title       string `json:"title" binding:"required" example:"Buy groceries"`
	Description string `json:"description" example:"Need to buy milk, bread, and eggs"`
	Completed   bool   `json:"completed" example:"false"`
}

// TodoResponse 待办事项响应
type TodoResponse struct {
	ID          uint   `json:"id" example:"1"`
	Title       string `json:"title" example:"Buy groceries"`
	Description string `json:"description" example:"Need to buy milk, bread, and eggs"`
	Completed   bool   `json:"completed" example:"false"`
	UserID      uint   `json:"user_id" example:"1"`
	CreatedAt   string `json:"created_at" example:"2025-08-25T15:30:00Z"`
	UpdatedAt   string `json:"updated_at" example:"2025-08-25T15:30:00Z"`
}

// TodoListResponse 待办事项列表响应
type TodoListResponse []TodoResponse
